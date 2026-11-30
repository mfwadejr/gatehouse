package app

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"nopewarden/internal/api"
)

// Import devices: a CSV or Excel file of devices is read, shown back as a plan (Check changes nothing),
// and then written in one go. Devices are matched by hardware address; the same file layout the export
// makes with the "Same as Import" preset comes back in without change. What was written can be undone
// for 30 minutes.

const (
	importMaxRows = 5000
	importUndoFor = 30 * time.Minute
)

var importFields = []devCol{
	{"mac", "Hardware address", "required"}, {"name", "Name", ""}, {"network", "Network", ""},
	{"profile", "Profile", ""}, {"groups", "Device groups", ""}, {"reserved", "Reserved address", ""}, {"notes", "Notes", ""},
}

var importSynonyms = map[string][]string{
	"mac":      {"mac", "macaddress", "hardwareaddress", "hwaddr", "hwaddress", "ethernetaddress"},
	"name":     {"name", "alias", "devicename", "label"},
	"network":  {"overridenetwork", "network", "override", "placeonnetwork", "vlan"},
	"profile":  {"profile"},
	"groups":   {"devicegroups", "devicegroup", "groups", "group"},
	"reserved": {"reservedaddress", "reservedip", "reserved", "fixedaddress", "fixedip", "staticip"},
	"notes":    {"notes", "note", "comment", "comments", "description"},
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]`)

// importGuess says which field a file column probably is, and how sure that is.
func importGuess(header string) (field, sure string) {
	h := nonAlnum.ReplaceAllString(strings.ToLower(header), "")
	for f, syns := range importSynonyms {
		for _, s := range syns {
			if h == s {
				return f, "matched"
			}
		}
	}
	for f, syns := range importSynonyms {
		for _, s := range syns {
			if len(h) >= 4 && (strings.Contains(h, s) || strings.Contains(s, h)) && h != "" {
				return f, "guessed"
			}
		}
	}
	return "", "none"
}

// normMAC accepts aa:bb:cc:dd:ee:ff, aa-bb-cc-dd-ee-ff, aabb.ccdd.eeff and aabbccddeeff.
func normMAC(s string) (string, bool) {
	h := strings.ToLower(strings.NewReplacer(":", "", "-", "", ".", "", " ", "").Replace(strings.TrimSpace(s)))
	if len(h) != 12 {
		return "", false
	}
	if _, err := hex.DecodeString(h); err != nil {
		return "", false
	}
	var b strings.Builder
	for i := 0; i < 12; i += 2 {
		if i > 0 {
			b.WriteByte(':')
		}
		b.WriteString(h[i : i+2])
	}
	return b.String(), true
}

// ---------- reading the file ----------

type importFile struct {
	Columns []string          `json:"columns"`
	Rows    [][]string        `json:"rows"`
	Count   int               `json:"count"`
	Guess   map[string]string `json:"guess"` // column heading -> field
	Sure    map[string]string `json:"sure"`
}

func readCSVFile(b []byte) ([][]string, error) {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	r := csv.NewReader(bytes.NewReader(b))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	if i := bytes.IndexByte(b, '\n'); i > 0 && bytes.Count(b[:i], []byte(";")) > bytes.Count(b[:i], []byte(",")) {
		r.Comma = ';'
	}
	return r.ReadAll()
}

func xlsxColIndex(ref string) int {
	n := 0
	for _, c := range ref {
		if c >= 'A' && c <= 'Z' {
			n = n*26 + int(c-'A') + 1
		} else {
			break
		}
	}
	return n - 1
}

// readXLSXFile reads the first sheet of a workbook, with the standard library only.
func readXLSXFile(b []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, fmt.Errorf("that is not a readable Excel file")
	}
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	read := func(name string) []byte {
		f := files[name]
		if f == nil {
			return nil
		}
		rc, err := f.Open()
		if err != nil {
			return nil
		}
		defer rc.Close()
		out, _ := io.ReadAll(io.LimitReader(rc, 64<<20))
		return out
	}
	var shared []string
	if raw := read("xl/sharedStrings.xml"); raw != nil {
		var sst struct {
			SI []struct {
				T []string `xml:"t"`
				R []struct {
					T string `xml:"t"`
				} `xml:"r"`
			} `xml:"si"`
		}
		if xml.Unmarshal(raw, &sst) == nil {
			for _, si := range sst.SI {
				s := strings.Join(si.T, "")
				for _, r := range si.R {
					s += r.T
				}
				shared = append(shared, s)
			}
		}
	}
	sheet := "xl/worksheets/sheet1.xml"
	if wb := read("xl/workbook.xml"); wb != nil {
		var w struct {
			Sheets []struct {
				RID string `xml:"id,attr"`
			} `xml:"sheets>sheet"`
		}
		var rels struct {
			R []struct {
				ID     string `xml:"Id,attr"`
				Target string `xml:"Target,attr"`
			} `xml:"Relationship"`
		}
		if xml.Unmarshal(wb, &w) == nil && len(w.Sheets) > 0 && xml.Unmarshal(read("xl/_rels/workbook.xml.rels"), &rels) == nil {
			for _, r := range rels.R {
				if r.ID == w.Sheets[0].RID {
					t := strings.TrimPrefix(r.Target, "/")
					if !strings.HasPrefix(t, "xl/") {
						t = path.Join("xl", t)
					}
					sheet = t
				}
			}
		}
	}
	raw := read(sheet)
	if raw == nil {
		return nil, fmt.Errorf("the workbook has no sheet to read")
	}
	var sh struct {
		Rows []struct {
			Cells []struct {
				R  string `xml:"r,attr"`
				T  string `xml:"t,attr"`
				V  string `xml:"v"`
				IS struct {
					T []string `xml:"t"`
				} `xml:"is"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := xml.Unmarshal(raw, &sh); err != nil {
		return nil, fmt.Errorf("the sheet could not be read")
	}
	var out [][]string
	for _, r := range sh.Rows {
		var row []string
		for i, c := range r.Cells {
			idx := i
			if c.R != "" {
				idx = xlsxColIndex(c.R)
			}
			for len(row) <= idx {
				row = append(row, "")
			}
			v := c.V
			switch c.T {
			case "s":
				if n, err := strconv.Atoi(v); err == nil && n >= 0 && n < len(shared) {
					v = shared[n]
				}
			case "inlineStr":
				v = strings.Join(c.IS.T, "")
			}
			row[idx] = strings.TrimSpace(v)
		}
		out = append(out, row)
	}
	return out, nil
}

func parseImportFile(b []byte) (*importFile, error) {
	var recs [][]string
	var err error
	if bytes.HasPrefix(b, []byte("PK")) {
		recs, err = readXLSXFile(b)
	} else {
		recs, err = readCSVFile(b)
	}
	if err != nil {
		return nil, err
	}
	for len(recs) > 0 && strings.TrimSpace(strings.Join(recs[0], "")) == "" {
		recs = recs[1:]
	}
	if len(recs) == 0 {
		return nil, fmt.Errorf("the file is empty")
	}
	f := &importFile{Guess: map[string]string{}, Sure: map[string]string{}}
	width := 0
	for _, r := range recs {
		if len(r) > width {
			width = len(r)
		}
	}
	for i := 0; i < width; i++ {
		h := ""
		if i < len(recs[0]) {
			h = strings.TrimSpace(recs[0][i])
		}
		if h == "" {
			h = "Column " + strconv.Itoa(i+1)
		}
		f.Columns = append(f.Columns, h)
	}
	// Each field takes the column whose heading is its best-ranked name, so "Override network" wins
	// over "Network" for the network field, and one column is never used twice.
	taken := map[string]bool{}
	for _, fld := range []string{"mac", "name", "network", "profile", "groups", "reserved", "notes"} {
		done := false
		for _, syn := range importSynonyms[fld] {
			for _, h := range f.Columns {
				if !done && !taken[h] && nonAlnum.ReplaceAllString(strings.ToLower(h), "") == syn {
					f.Guess[h], f.Sure[h], taken[h], done = fld, "matched", true, true
				}
			}
		}
	}
	for _, h := range f.Columns {
		if taken[h] {
			continue
		}
		if fld, sure := importGuess(h); fld != "" && sure == "guessed" {
			dup := false
			for _, g := range f.Guess {
				if g == fld {
					dup = true
				}
			}
			if !dup {
				f.Guess[h], f.Sure[h] = fld, sure
			}
		}
	}
	for _, r := range recs[1:] {
		if strings.TrimSpace(strings.Join(r, "")) == "" {
			continue
		}
		row := make([]string, width)
		copy(row, r)
		f.Rows = append(f.Rows, row)
	}
	f.Count = len(f.Rows)
	if f.Count > importMaxRows {
		return nil, fmt.Errorf("the file has %d devices; the limit is %d at a time", f.Count, importMaxRows)
	}
	if f.Count == 0 {
		return nil, fmt.Errorf("the file has a heading row but no devices")
	}
	return f, nil
}

// ---------- the plan ----------

type importRowIn struct {
	N     int               `json:"n"` // the row's number in the file
	Cells map[string]string `json:"cells"`
}

type importReq struct {
	Rows []importRowIn `json:"rows"`
	Mode string        `json:"mode"` // update (default), clear, skip
}

type importFix struct {
	Field string `json:"field"`
	Value string `json:"value"`
	Label string `json:"label"`
}

type importRow struct {
	N        int        `json:"n"`
	MAC      string     `json:"mac"`
	Name     string     `json:"name"`
	Network  string     `json:"network"`
	Reserved string     `json:"reserved"`
	Status   string     `json:"status"` // add, update, same, skip, problem
	Note     string     `json:"note"`
	Fix      *importFix `json:"fix,omitempty"`
}

type importPlan struct {
	Rows     []importRow `json:"rows"`
	Add      int         `json:"add"`
	Update   int         `json:"update"`
	Same     int         `json:"same"`
	Skip     int         `json:"skip"`
	Problem  int         `json:"problem"`
	Reserves int         `json:"reservations"`
	Places   int         `json:"placements"`
	ops      []importOp
}

type importOp struct {
	N         int
	MAC       string
	Exists    bool
	ID        int64
	Name      *string
	Notes     *string
	GroupID   *int64 // nil leaves it, 0 clears it
	Groups    *[]int64
	Iface     *string // override network; "" clears
	Home      string
	ResvScope int64
	ResvIP    string // "" with ResvDel removes
	ResvDel   bool
}

type scopeInfo struct {
	ID     int64
	Name   string
	Iface  string
	Prefix netip.Prefix
}

func (a *App) importScopes() []scopeInfo {
	var out []scopeInfo
	rs, err := a.Config.Query(`SELECT id,name,iface,subnet FROM dhcp_scopes`)
	if err != nil {
		return out
	}
	defer rs.Close()
	for rs.Next() {
		var s scopeInfo
		var sub string
		if rs.Scan(&s.ID, &s.Name, &s.Iface, &sub) == nil {
			if p, e := netip.ParsePrefix(sub); e == nil {
				s.Prefix = p
				out = append(out, s)
			}
		}
	}
	return out
}

func suggestName(want string, names []string) string {
	w := strings.ToLower(strings.TrimSpace(want))
	best, bd := "", 99
	for _, n := range names {
		d := editDistance(w, strings.ToLower(n))
		if d < bd {
			best, bd = n, d
		}
	}
	if bd <= 2 || bd <= len(w)/3 {
		return best
	}
	return ""
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			cur[j] = minInt(minInt(cur[j-1]+1, prev[j]+1), prev[j-1]+c)
		}
		prev = cur
	}
	return prev[len(rb)]
}

func importList(s string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == ',' || r == '|' }) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (a *App) importPlanFor(in importReq) (*importPlan, error) {
	if len(in.Rows) == 0 {
		return nil, fmt.Errorf("the file has no devices")
	}
	if len(in.Rows) > importMaxRows {
		return nil, fmt.Errorf("the limit is %d devices at a time", importMaxRows)
	}
	mode := in.Mode
	if mode != "clear" && mode != "skip" {
		mode = "update"
	}
	ts := a.ovTargets()
	scopes := a.importScopes()
	lease := a.leaseIfaces()
	netNames := []string{}
	for _, t := range ts {
		netNames = append(netNames, t.Network)
	}
	profiles := map[string]int64{}
	var profNames []string
	if rs, err := a.Config.Query(`SELECT id,name FROM groups`); err == nil {
		for rs.Next() {
			var id int64
			var n string
			if rs.Scan(&id, &n) == nil {
				profiles[strings.ToLower(n)] = id
				profNames = append(profNames, n)
			}
		}
		rs.Close()
	}
	dgroups := map[string]int64{}
	var dgNames []string
	if rs, err := a.Config.Query(`SELECT id,name FROM device_groups`); err == nil {
		for rs.Next() {
			var id int64
			var n string
			if rs.Scan(&id, &n) == nil {
				dgroups[strings.ToLower(n)] = id
				dgNames = append(dgNames, n)
			}
		}
		rs.Close()
	}
	type cur struct {
		id      int64
		name    string
		notes   string
		group   int64
		ovIface string
		ovHome  string
	}
	have := map[string]cur{}
	if rs, err := a.Config.Query(`SELECT id,lower(mac),COALESCE(name,''),COALESCE(notes,''),COALESCE(group_id,0),COALESCE(override_iface,''),COALESCE(override_home,'') FROM devices`); err == nil {
		for rs.Next() {
			var c cur
			var mac string
			if rs.Scan(&c.id, &mac, &c.name, &c.notes, &c.group, &c.ovIface, &c.ovHome) == nil {
				have[mac] = c
			}
		}
		rs.Close()
	}
	memberOf := map[string][]int64{}
	if rs, err := a.Config.Query(`SELECT lower(mac),group_id FROM device_group_members`); err == nil {
		for rs.Next() {
			var m string
			var g int64
			if rs.Scan(&m, &g) == nil {
				memberOf[m] = append(memberOf[m], g)
			}
		}
		rs.Close()
	}
	type rv struct {
		scope int64
		ip    string
	}
	resvOf := map[string][]rv{}
	ipTaken := map[string]string{} // scope|ip -> mac
	if rs, err := a.Config.Query(`SELECT lower(mac),scope_id,ip FROM dhcp_reservations`); err == nil {
		for rs.Next() {
			var m, ip string
			var sc int64
			if rs.Scan(&m, &sc, &ip) == nil {
				resvOf[m] = append(resvOf[m], rv{sc, ip})
				ipTaken[fmt.Sprintf("%d|%s", sc, ip)] = m
			}
		}
		rs.Close()
	}
	ifaceName := map[string]string{}
	for _, t := range ts {
		ifaceName[t.Iface] = t.Network
	}

	p := &importPlan{Rows: []importRow{}}
	seen := map[string]bool{}
	fileIPs := map[string]string{}
	for _, r := range in.Rows {
		c := r.Cells
		get := func(k string) (string, bool) { v, ok := c[k]; return strings.TrimSpace(v), ok }
		macRaw, _ := get("mac")
		row := importRow{N: r.N, MAC: macRaw}
		problem := func(note string, fix *importFix) {
			row.Status, row.Note, row.Fix = "problem", note, fix
			p.Problem++
			p.Rows = append(p.Rows, row)
		}
		mac, ok := normMAC(macRaw)
		if !ok {
			if macRaw == "" {
				problem("The hardware address is empty.", nil)
			} else {
				problem(fmt.Sprintf("%q is not a hardware address. It looks like aa:bb:cc:dd:ee:ff.", macRaw), nil)
			}
			continue
		}
		row.MAC = mac
		if seen[mac] {
			problem("This hardware address is in the file more than once. The first one is used.", nil)
			continue
		}
		seen[mac] = true
		old, exists := have[mac]
		name, hasName := get("name")
		row.Name = name
		if exists && row.Name == "" {
			row.Name = old.name
		}
		op := importOp{N: r.N, MAC: mac, Exists: exists, ID: old.id}
		changed := false
		if exists && mode == "skip" {
			row.Status, row.Note = "skip", "Already in the list, so it is left alone."
			p.Skip++
			p.Rows = append(p.Rows, row)
			continue
		}
		write := func(v string, has bool) bool { // should this field be written?
			if !has {
				return false
			}
			if v == "" {
				return exists && mode == "clear"
			}
			return true
		}
		if write(name, hasName) && (!exists || name != old.name) {
			op.Name = &name
			changed = true
		}
		if notes, has := get("notes"); write(notes, has) && (!exists || notes != old.notes) {
			op.Notes = &notes
			changed = true
		}
		// Network (the override).
		var target ovTarget
		if nv, has := get("network"); has {
			row.Network = nv
			if write(nv, true) {
				if nv == "" {
					if old.ovIface != "" {
						e := ""
						op.Iface = &e
						changed = true
					}
				} else {
					var found bool
					for _, t := range ts {
						if strings.EqualFold(t.Network, nv) || strings.EqualFold(t.Iface, nv) {
							target, found = t, true
						}
					}
					if !found {
						var fx *importFix
						if s := suggestName(nv, netNames); s != "" {
							fx = &importFix{"network", s, "Use " + s}
						}
						note := fmt.Sprintf("There is no VLAN network called %q.", nv)
						if s := suggestName(nv, netNames); s != "" {
							note = fmt.Sprintf("There is no network called %q. Did you mean %s?", nv, s)
						}
						problem(note, fx)
						continue
					}
					row.Network = target.Network
					if !exists || old.ovIface != target.Iface {
						iface := target.Iface
						op.Iface = &iface
						op.Home = ovHome(old.ovHome, mac, target, ts, lease)
						changed = true
						p.Places++
					}
				}
			}
		}
		if row.Network == "" && exists && old.ovIface != "" {
			row.Network = ifaceName[old.ovIface]
		}
		// Profile.
		if pv, has := get("profile"); has && write(pv, true) {
			var id int64
			if pv != "" && !strings.EqualFold(pv, "default") {
				pid, ok := profiles[strings.ToLower(pv)]
				if !ok {
					var fx *importFix
					note := fmt.Sprintf("There is no profile called %q.", pv)
					if s := suggestName(pv, profNames); s != "" {
						fx = &importFix{"profile", s, "Use " + s}
						note = fmt.Sprintf("There is no profile called %q. Did you mean %s?", pv, s)
					}
					problem(note, fx)
					continue
				}
				id = pid
			}
			if !exists || id != old.group {
				op.GroupID = &id
				changed = true
			}
		}
		// Device groups.
		if gv, has := get("groups"); has && write(gv, true) {
			var ids []int64
			bad := ""
			for _, g := range importList(gv) {
				id, ok := dgroups[strings.ToLower(g)]
				if !ok {
					bad = g
					break
				}
				ids = append(ids, id)
			}
			if bad != "" {
				problem(fmt.Sprintf("There is no device group called %q.", bad), nil)
				continue
			}
			sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
			cur := append([]int64(nil), memberOf[mac]...)
			sort.Slice(cur, func(i, j int) bool { return cur[i] < cur[j] })
			if fmt.Sprint(ids) != fmt.Sprint(cur) {
				op.Groups = &ids
				changed = true
			}
		}
		// Reserved address.
		if rvs, has := get("reserved"); has && write(rvs, true) {
			if rvs == "" {
				if len(resvOf[mac]) > 0 {
					op.ResvDel = true
					changed = true
				}
			} else {
				ip, err := netip.ParseAddr(rvs)
				if err != nil || !ip.Is4() {
					problem(fmt.Sprintf("%q is not an IPv4 address.", rvs), nil)
					continue
				}
				row.Reserved = ip.String()
				var sc *scopeInfo
				for i := range scopes {
					if scopes[i].Prefix.Contains(ip) && (target.Iface == "" || scopes[i].Iface == target.Iface) {
						sc = &scopes[i]
					}
				}
				if sc == nil {
					note := fmt.Sprintf("%s is not inside any address pool.", ip)
					if target.Iface != "" {
						note = fmt.Sprintf("%s is not inside the address pool of %s.", ip, target.Network)
					}
					problem(note, nil)
					continue
				}
				if who, taken := ipTaken[fmt.Sprintf("%d|%s", sc.ID, ip)]; taken && who != mac {
					problem(fmt.Sprintf("%s is already reserved for another device (%s).", ip, who), nil)
					continue
				}
				if other, dup := fileIPs[fmt.Sprintf("%d|%s", sc.ID, ip)]; dup && other != mac {
					problem(fmt.Sprintf("%s is given to another device earlier in this file.", ip), nil)
					continue
				}
				fileIPs[fmt.Sprintf("%d|%s", sc.ID, ip)] = mac
				already := false
				for _, x := range resvOf[mac] {
					if x.scope == sc.ID && x.ip == ip.String() {
						already = true
					}
				}
				if !already {
					op.ResvScope, op.ResvIP = sc.ID, ip.String()
					changed = true
					p.Reserves++
				}
			}
		} else if exists && len(resvOf[mac]) > 0 && row.Reserved == "" {
			row.Reserved = resvOf[mac][0].ip
		}
		switch {
		case !exists:
			row.Status = "add"
			p.Add++
		case changed:
			row.Status = "update"
			p.Update++
		default:
			row.Status, row.Note = "same", "Already matches the file."
			p.Same++
		}
		if row.Status != "same" {
			p.ops = append(p.ops, op)
		}
		p.Rows = append(p.Rows, row)
	}
	return p, nil
}

// ---------- writing, undo ----------

type importPrev struct {
	MAC       string   `json:"mac"`
	Existed   bool     `json:"existed"`
	Name      string   `json:"name"`
	Notes     string   `json:"notes"`
	Group     int64    `json:"group"`
	Groups    []int64  `json:"groups"`
	Iface     string   `json:"iface"`
	Home      string   `json:"home"`
	ResvScope int64    `json:"resv_scope"`
	HadResv   bool     `json:"had_resv"`
	ResvIP    string   `json:"resv_ip"`
	DelResv   []string `json:"del_resv"` // scope|ip rows removed by a blank cell
	// what it was set to, to tell if it changed again since
	AfterName  string `json:"after_name"`
	AfterIface string `json:"after_iface"`
}

type importUndo struct {
	ID    string       `json:"id"`
	User  string       `json:"user"`
	At    int64        `json:"at"`
	Label string       `json:"label"`
	Rows  []importPrev `json:"rows"`
}

type importState struct {
	mu   sync.Mutex
	last *importUndo
}

type importReport struct {
	Added    int         `json:"added"`
	Updated  int         `json:"updated"`
	Reserved int         `json:"reservations"`
	Skipped  int         `json:"skipped"`
	Same     int         `json:"same"`
	Problems int         `json:"problems"`
	Rows     []importRow `json:"rows"`
	Undo     string      `json:"undo"`
	Label    string      `json:"label"`
	Expires  int64       `json:"expires"`
}

func (a *App) importWrite(ops []importOp) ([]importPrev, error) {
	tx, err := a.Config.Begin()
	if err != nil {
		return nil, err
	}
	fail := func(e error) ([]importPrev, error) { tx.Rollback(); return nil, e }
	var prevs []importPrev
	now := time.Now().Unix()
	for _, op := range ops {
		pv := importPrev{MAC: op.MAC, Existed: op.Exists}
		id := op.ID
		if op.Exists {
			tx.QueryRow(`SELECT COALESCE(name,''),COALESCE(notes,''),COALESCE(group_id,0),COALESCE(override_iface,''),COALESCE(override_home,'') FROM devices WHERE id=?`, id).Scan(&pv.Name, &pv.Notes, &pv.Group, &pv.Iface, &pv.Home)
		} else {
			res, err := tx.Exec(`INSERT INTO devices(mac,name,first_seen,last_seen) VALUES(?,?,?,0)`, op.MAC, "", now)
			if err != nil {
				return fail(err)
			}
			id, _ = res.LastInsertId()
		}
		if rs, err := tx.Query(`SELECT group_id FROM device_group_members WHERE lower(mac)=?`, op.MAC); err == nil {
			for rs.Next() {
				var g int64
				rs.Scan(&g)
				pv.Groups = append(pv.Groups, g)
			}
			rs.Close()
		}
		if op.Name != nil {
			if _, err := tx.Exec(`UPDATE devices SET name=? WHERE id=?`, *op.Name, id); err != nil {
				return fail(err)
			}
		}
		if op.Notes != nil {
			if _, err := tx.Exec(`UPDATE devices SET notes=? WHERE id=?`, *op.Notes, id); err != nil {
				return fail(err)
			}
		}
		if op.GroupID != nil {
			var v any = *op.GroupID
			if *op.GroupID == 0 {
				v = nil
			}
			if _, err := tx.Exec(`UPDATE devices SET group_id=? WHERE id=?`, v, id); err != nil {
				return fail(err)
			}
		}
		if op.Iface != nil {
			home := op.Home
			if *op.Iface == "" {
				home = ""
			}
			if _, err := tx.Exec(`UPDATE devices SET override_iface=?,override_home=? WHERE id=?`, *op.Iface, home, id); err != nil {
				return fail(err)
			}
		}
		if op.Groups != nil {
			if _, err := tx.Exec(`DELETE FROM device_group_members WHERE lower(mac)=?`, op.MAC); err != nil {
				return fail(err)
			}
			for _, g := range *op.Groups {
				if _, err := tx.Exec(`INSERT INTO device_group_members(group_id,mac) VALUES(?,?)`, g, op.MAC); err != nil {
					return fail(err)
				}
			}
		}
		if op.ResvDel {
			if rs, err := tx.Query(`SELECT scope_id,ip FROM dhcp_reservations WHERE lower(mac)=?`, op.MAC); err == nil {
				for rs.Next() {
					var sc int64
					var ip string
					rs.Scan(&sc, &ip)
					pv.DelResv = append(pv.DelResv, fmt.Sprintf("%d|%s", sc, ip))
				}
				rs.Close()
			}
			if _, err := tx.Exec(`DELETE FROM dhcp_reservations WHERE lower(mac)=?`, op.MAC); err != nil {
				return fail(err)
			}
		}
		if op.ResvIP != "" {
			pv.ResvScope = op.ResvScope
			var old string
			if tx.QueryRow(`SELECT ip FROM dhcp_reservations WHERE scope_id=? AND lower(mac)=?`, op.ResvScope, op.MAC).Scan(&old) == nil {
				pv.HadResv, pv.ResvIP = true, old
				_, err = tx.Exec(`UPDATE dhcp_reservations SET ip=? WHERE scope_id=? AND lower(mac)=?`, op.ResvIP, op.ResvScope, op.MAC)
			} else {
				_, err = tx.Exec(`INSERT INTO dhcp_reservations(scope_id,mac,ip,hostname) VALUES(?,?,?,'')`, op.ResvScope, op.MAC, op.ResvIP)
			}
			if err != nil {
				return fail(err)
			}
		}
		tx.QueryRow(`SELECT COALESCE(name,''),COALESCE(override_iface,'') FROM devices WHERE id=?`, id).Scan(&pv.AfterName, &pv.AfterIface)
		prevs = append(prevs, pv)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return prevs, nil
}

// importRestore puts rows back the way importPrev says. Added devices are removed.
func (a *App) importRestore(rows []importPrev) error {
	tx, err := a.Config.Begin()
	if err != nil {
		return err
	}
	for _, r := range rows {
		if !r.Existed {
			tx.Exec(`DELETE FROM device_group_members WHERE lower(mac)=?`, r.MAC)
			tx.Exec(`DELETE FROM dhcp_reservations WHERE lower(mac)=?`, r.MAC)
			if _, err := tx.Exec(`DELETE FROM devices WHERE lower(mac)=?`, r.MAC); err != nil {
				tx.Rollback()
				return err
			}
			continue
		}
		var g any = r.Group
		if r.Group == 0 {
			g = nil
		}
		if _, err := tx.Exec(`UPDATE devices SET name=?,notes=?,group_id=?,override_iface=?,override_home=? WHERE lower(mac)=?`, r.Name, r.Notes, g, r.Iface, r.Home, r.MAC); err != nil {
			tx.Rollback()
			return err
		}
		tx.Exec(`DELETE FROM device_group_members WHERE lower(mac)=?`, r.MAC)
		for _, gid := range r.Groups {
			tx.Exec(`INSERT INTO device_group_members(group_id,mac) VALUES(?,?)`, gid, r.MAC)
		}
		if r.ResvScope != 0 {
			if r.HadResv {
				tx.Exec(`UPDATE dhcp_reservations SET ip=? WHERE scope_id=? AND lower(mac)=?`, r.ResvIP, r.ResvScope, r.MAC)
			} else {
				tx.Exec(`DELETE FROM dhcp_reservations WHERE scope_id=? AND lower(mac)=?`, r.ResvScope, r.MAC)
			}
		}
		for _, d := range r.DelResv {
			var sc int64
			var ip string
			if i := strings.IndexByte(d, '|'); i > 0 {
				sc, _ = strconv.ParseInt(d[:i], 10, 64)
				ip = d[i+1:]
				tx.Exec(`INSERT OR IGNORE INTO dhcp_reservations(scope_id,mac,ip,hostname) VALUES(?,?,?,'')`, sc, r.MAC, ip)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return a.overrideSync(true)
}

func (a *App) importApply(in importReq, user string) (*importReport, error) {
	p, err := a.importPlanFor(in)
	if err != nil {
		return nil, err
	}
	rep := &importReport{Skipped: p.Skip, Same: p.Same, Problems: p.Problem, Rows: p.Rows}
	if len(p.ops) == 0 {
		return rep, nil
	}
	prevs, err := a.importWrite(p.ops)
	if err != nil {
		return nil, err
	}
	if err := a.overrideSync(true); err != nil {
		a.importRestore(prevs)
		return nil, err
	}
	for _, pv := range prevs {
		a.DHCP.ForgetMAC(pv.MAC)
	}
	a.Devices.Rebuild()
	a.Bus.Publish("devices", map[string]int64{"at": time.Now().Unix()})
	rep.Added, rep.Updated, rep.Reserved = p.Add, p.Update, p.Reserves
	rep.Label = fmt.Sprintf("Imported devices: %d added, %d updated", p.Add, p.Update)
	b := make([]byte, 6)
	rand.Read(b)
	u := &importUndo{ID: hex.EncodeToString(b), User: user, At: time.Now().Unix(), Label: rep.Label, Rows: prevs}
	a.imp.mu.Lock()
	a.imp.last = u
	a.imp.mu.Unlock()
	if j, err := json.Marshal(u); err == nil {
		a.Config.SetSetting("import.undo", string(j))
	}
	rep.Undo, rep.Expires = u.ID, u.At+int64(importUndoFor/time.Second)
	a.event(user, "info", rep.Label, fmt.Sprintf("%d reservations made, %d left alone, %d skipped for problems.", p.Reserves, p.Same+p.Skip, p.Problem))
	return rep, nil
}

func (a *App) importUndoNow() *importUndo {
	a.imp.mu.Lock()
	defer a.imp.mu.Unlock()
	if a.imp.last == nil {
		if s := a.Config.Setting("import.undo", ""); s != "" {
			var u importUndo
			if json.Unmarshal([]byte(s), &u) == nil {
				a.imp.last = &u
			}
		}
	}
	if a.imp.last == nil || time.Since(time.Unix(a.imp.last.At, 0)) > importUndoFor {
		return nil
	}
	return a.imp.last
}

func (a *App) importUndoApply(id, user string) (map[string]int, error) {
	u := a.importUndoNow()
	if u == nil || u.ID != id {
		return nil, fmt.Errorf("there is nothing to undo. The undo lasts 30 minutes")
	}
	var back []importPrev
	changed := 0
	for _, r := range u.Rows {
		var name, iface string
		err := a.Config.QueryRow(`SELECT COALESCE(name,''),COALESCE(override_iface,'') FROM devices WHERE lower(mac)=?`, r.MAC).Scan(&name, &iface)
		if err != nil {
			continue // already gone
		}
		if name != r.AfterName || iface != r.AfterIface {
			changed++
			continue
		}
		back = append(back, r)
	}
	if len(back) > 0 {
		if err := a.importRestore(back); err != nil {
			return nil, err
		}
		for _, r := range back {
			a.DHCP.ForgetMAC(r.MAC)
		}
		a.Devices.Rebuild()
		a.Bus.Publish("devices", map[string]int64{"at": time.Now().Unix()})
	}
	a.imp.mu.Lock()
	a.imp.last = nil
	a.imp.mu.Unlock()
	a.Config.SetSetting("import.undo", "")
	a.event(user, "info", "Undid: "+u.Label, fmt.Sprintf("%d put back, %d changed again since and left alone.", len(back), changed))
	return map[string]int{"restored": len(back), "changed": changed}, nil
}

func importTemplateRows() [][]string {
	h := make([]string, len(importFields))
	for i, f := range importFields {
		h[i] = f.Label
	}
	return [][]string{h, {"aa:bb:cc:00:11:22", "Living room TV", "Streaming", "Default", "Media", "", "Samsung, ceiling mount"}}
}

func (a *App) registerImportRoutes() {
	s := a.API
	s.HandleAdmin("POST /api/devices/import/parse", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
		if err != nil {
			api.Error(w, 413, "the file is too big")
			return
		}
		f, err := parseImportFile(b)
		if err != nil {
			api.Error(w, 400, err.Error())
			return
		}
		api.JSON(w, 200, map[string]any{"file": f, "fields": importFields})
	})
	s.HandleAdmin("POST /api/devices/import/check", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		var in importReq
		if !api.Decode(w, r, &in) {
			return
		}
		p, err := a.importPlanFor(in)
		if err != nil {
			api.Error(w, 409, err.Error())
			return
		}
		api.JSON(w, 200, p)
	})
	s.HandleAdmin("POST /api/devices/import/apply", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		var in importReq
		if !api.Decode(w, r, &in) {
			return
		}
		rep, err := a.importApply(in, c.User.Username)
		if err != nil {
			api.Error(w, 409, err.Error())
			return
		}
		api.JSON(w, 200, rep)
	})
	s.HandleAdmin("POST /api/devices/import/undo", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		var in struct {
			ID string `json:"id"`
		}
		if !api.Decode(w, r, &in) {
			return
		}
		rep, err := a.importUndoApply(in.ID, c.User.Username)
		if err != nil {
			api.Error(w, 409, err.Error())
			return
		}
		api.JSON(w, 200, rep)
	})
	s.Handle("GET /api/devices/import/template", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		rows := importTemplateRows()
		var body []byte
		ctype, ext := "text/csv; charset=utf-8", "csv"
		if r.URL.Query().Get("format") == "xlsx" {
			body, ctype, ext = workbookXLSX([]string{"Devices"}, [][][]string{rows}), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "xlsx"
		} else {
			var b bytes.Buffer
			cw := csv.NewWriter(&b)
			cw.WriteAll(rows)
			body = b.Bytes()
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Content-Disposition", `attachment; filename="devices-template.`+ext+`"`)
		w.Write(body)
	})
}
