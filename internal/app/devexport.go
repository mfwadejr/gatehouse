package app

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"nopewarden/internal/api"
)

// Export devices: every network at once, some networks, or just the devices the person ticked, with the
// columns they choose, as Excel (one sheet per network plus one with everything), CSV, PDF or JSON.

type devCol struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Group string `json:"group"`
}

var devCols = []devCol{
	{"name", "Name", "Who"}, {"hostname", "Host name", "Who"}, {"mac", "Hardware address", "Who"},
	{"make", "Make", "Who"}, {"notes", "Notes", "Who"},
	{"ip", "Address", "Where"}, {"network", "Network now", "Where"}, {"vlan", "VLAN", "Where"},
	{"override", "Override network", "Where"}, {"conn", "Connection", "Where"}, {"port", "Port", "Where"},
	{"reserved", "Reserved address", "Where"}, {"via", "Sent through", "Where"},
	{"profile", "Profile", "Rules"}, {"groups", "Device groups", "Rules"},
	{"paused", "Paused until", "Rules"}, {"approval", "Approval", "Rules"},
	{"online", "Online", "Activity"}, {"first", "First seen", "Activity"}, {"last", "Last seen", "Activity"},
	{"down", "Downloaded today", "Activity"}, {"up", "Uploaded today", "Activity"},
}

var devPresets = map[string][]string{
	"everything": nil,
	"inventory":  {"name", "hostname", "mac", "make", "ip", "network", "override", "last"},
	"import":     {"mac", "name", "override", "profile", "groups", "reserved", "notes"},
	"address":    {"name", "mac", "ip", "network"},
}

type devExportReq struct {
	Format   string   `json:"format"` // xlsx, csv, pdf, json
	Scope    string   `json:"scope"`  // all, networks, ids
	Networks []string `json:"networks"`
	IDs      []int64  `json:"ids"`
	Columns  []string `json:"columns"`
	Preset   string   `json:"preset"`
}

func devTime(t int64) string {
	if t <= 0 {
		return ""
	}
	return time.Unix(t, 0).In(time.Local).Format("2006-01-02 15:04")
}

func devBytes(n int64) string {
	switch {
	case n <= 0:
		return "0"
	case n < 1<<20:
		return fmt.Sprintf("%.0f KB", float64(n)/1024)
	case n < 1<<30:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%.2f GB", float64(n)/(1<<30))
}

// devExportTable builds the columns and rows, plus the network each row belongs to.
func (a *App) devExportTable(in devExportReq) (cols []devCol, rows [][]string, nets []string, err error) {
	keys := in.Columns
	if p, ok := devPresets[in.Preset]; ok && len(keys) == 0 {
		keys = p
	}
	have := map[string]devCol{}
	for _, c := range devCols {
		have[c.Key] = c
	}
	if len(keys) == 0 {
		for _, c := range devCols {
			keys = append(keys, c.Key)
		}
	}
	for _, k := range keys {
		if c, ok := have[k]; ok {
			cols = append(cols, c)
		}
	}
	if len(cols) == 0 {
		return nil, nil, nil, fmt.Errorf("choose at least one column")
	}
	list, err := a.deviceRows()
	if err != nil {
		return nil, nil, nil, err
	}
	type extra struct {
		first, paused int64
		policy        string
	}
	_ = 0
	ex := map[int64]extra{}
	if rs, e := a.Config.Query(`SELECT id,first_seen,COALESCE(paused_until,0),policy FROM devices`); e == nil {
		for rs.Next() {
			var id int64
			var x extra
			if rs.Scan(&id, &x.first, &x.paused, &x.policy) == nil {
				ex[id] = x
			}
		}
		rs.Close()
	}
	resv := map[string]string{}
	if rs, e := a.Config.Query(`SELECT lower(mac),ip FROM dhcp_reservations`); e == nil {
		for rs.Next() {
			var m, ip string
			if rs.Scan(&m, &ip) == nil {
				resv[m] = ip
			}
		}
		rs.Close()
	}
	vid := map[string]string{}
	for _, t := range a.ovTargets() {
		vid[t.Iface] = fmt.Sprint(t.VID)
	}
	want := map[int64]bool{}
	for _, id := range in.IDs {
		want[id] = true
	}
	nset := map[string]bool{}
	for _, n := range in.Networks {
		nset[strings.ToLower(n)] = true
	}
	now := time.Now().Unix()
	for _, d := range list {
		if d.Source == "vpn" {
			continue
		}
		net := d.Network
		if net == "" {
			net = "Not on a network"
		}
		switch in.Scope {
		case "ids":
			if !want[d.ID] {
				continue
			}
		case "networks":
			if !nset[strings.ToLower(net)] {
				continue
			}
		}
		x := ex[d.ID]
		row := make([]string, len(cols))
		for i, c := range cols {
			v := ""
			switch c.Key {
			case "name":
				v = d.Name
			case "hostname":
				v = d.Hostname
			case "mac":
				v = d.MAC
			case "make":
				v = d.Vendor
			case "notes":
				v = d.Notes
			case "ip":
				v = d.IP
			case "network":
				v = d.Network
			case "vlan":
				if d.Override != "" {
					v = vid[d.Override]
				}
			case "override":
				v = d.OverNet
			case "conn":
				v = d.Conn
			case "port":
				v = d.Port
			case "reserved":
				v = resv[strings.ToLower(d.MAC)]
			case "via":
				v = d.Via
			case "profile":
				v = d.Group
			case "groups":
				v = strings.Join(d.Groups, ", ")
			case "paused":
				if x.paused > now {
					v = devTime(x.paused)
				}
			case "approval":
				v = d.Approval
			case "online":
				v = "No"
				if d.Online {
					v = "Yes"
				}
			case "first":
				v = devTime(x.first)
			case "last":
				v = devTime(d.LastSeen)
			case "down":
				v = devBytes(d.TodayDown)
			case "up":
				v = devBytes(d.TodayUp)
			}
			row[i] = v
		}
		rows = append(rows, row)
		nets = append(nets, net)
	}
	return cols, rows, nets, nil
}

func xlsxSheetName(s string, used map[string]bool) string {
	s = strings.NewReplacer("[", "(", "]", ")", ":", "-", "*", "", "?", "", "/", "-", "\\", "-").Replace(strings.TrimSpace(s))
	if s == "" {
		s = "Sheet"
	}
	if len(s) > 31 {
		s = s[:31]
	}
	base, n := s, 1
	for used[strings.ToLower(s)] {
		n++
		suf := fmt.Sprintf(" %d", n)
		s = base
		if len(s)+len(suf) > 31 {
			s = s[:31-len(suf)]
		}
		s += suf
	}
	used[strings.ToLower(s)] = true
	return s
}

// devicesXLSX writes a workbook: All devices first, then one sheet per network.
func devicesXLSX(cols []devCol, rows [][]string, nets []string) []byte {
	head := make([]string, len(cols))
	for i, c := range cols {
		head[i] = c.Label
	}
	order := []string{}
	by := map[string][][]string{}
	for i, r := range rows {
		if _, ok := by[nets[i]]; !ok {
			order = append(order, nets[i])
		}
		by[nets[i]] = append(by[nets[i]], r)
	}
	sort.Strings(order)
	used := map[string]bool{}
	names := []string{xlsxSheetName("All devices", used)}
	sheets := [][][]string{append([][]string{head}, rows...)}
	for _, n := range order {
		names = append(names, xlsxSheetName(n, used))
		sheets = append(sheets, append([][]string{head}, by[n]...))
	}
	return workbookXLSX(names, sheets)
}

// workbookXLSX writes sheets (the first row of each is its heading) under the given names.
func workbookXLSX(names []string, sheets [][][]string) []byte {
	const hdr = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	add := func(name, body string) {
		f, _ := z.Create(name)
		f.Write([]byte(body))
	}
	var ct, wb, rel strings.Builder
	for i, n := range names {
		ct.WriteString(fmt.Sprintf(`<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i+1))
		var esc bytes.Buffer
		xmlEscape(&esc, n)
		wb.WriteString(fmt.Sprintf(`<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, esc.String(), i+1, i+1))
		rel.WriteString(fmt.Sprintf(`<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1))
		add(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), xlsxSheet(sheets[i]))
	}
	add("[Content_Types].xml", hdr+`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>`+ct.String()+`</Types>`)
	add("_rels/.rels", hdr+`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`)
	add("xl/workbook.xml", hdr+`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`+wb.String()+`</sheets></workbook>`)
	add("xl/_rels/workbook.xml.rels", hdr+`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+rel.String()+`</Relationships>`)
	z.Close()
	return out.Bytes()
}

func xmlEscape(b *bytes.Buffer, s string) {
	b.WriteString(strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s))
}

const devPDFMaxCols = 8

func devicesPDF(cols []devCol, rows [][]string, box, scope string) []byte {
	ink := [3]float64{0.1, 0.1, 0.12}
	mute := [3]float64{0.4, 0.4, 0.45}
	d := &pdfDoc{}
	d.header = func(d *pdfDoc) {
		d.text(pdfMargin, d.y-8, 8, false, mute, "NopeWarden: Devices")
		d.y -= 18
	}
	d.newPage()
	d.shield(pdfMargin, d.y, 34)
	d.text(pdfMargin+44, d.y-18, 20, true, ink, "NopeWarden")
	d.text(pdfMargin+44, d.y-32, 9, false, mute, "Hard on threats. Easy on humans.")
	d.y -= 52
	d.line(pdfMargin, d.y, pdfW-pdfMargin, d.y, 0.8, [3]float64{0.8, 0.8, 0.84})
	d.y -= 28
	d.text(pdfMargin, d.y, 16, true, ink, "Devices")
	d.y -= 4
	d.para(9, false, mute, fmt.Sprintf("%d devices. %s.", len(rows), scope))
	use := cols
	if len(use) > devPDFMaxCols {
		use = cols[:devPDFMaxCols]
		d.para(9, false, mute, fmt.Sprintf("A page fits %d columns, so the first %d are shown. Use Excel or CSV to get them all.", devPDFMaxCols, devPDFMaxCols))
	}
	d.y -= 6
	head := make([]string, len(use))
	for i, c := range use {
		head[i] = c.Label
	}
	trim := make([][]string, len(rows))
	for i, r := range rows {
		trim[i] = r[:len(use)]
	}
	d.table(head, trim)
	return d.finish("Devices", time.Now().In(time.Local).Format("Jan 2, 2006 15:04"))
}

func devScopeWords(in devExportReq) string {
	switch in.Scope {
	case "networks":
		return "Networks: " + strings.Join(in.Networks, ", ")
	case "ids":
		return "Only the devices that were selected"
	}
	return "All networks"
}

func (a *App) registerDevExportRoutes() {
	a.API.Handle("GET /api/devices/export/columns", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		api.JSON(w, 200, map[string]any{"columns": devCols, "presets": devPresets})
	})
	a.API.Handle("POST /api/devices/export", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		var in devExportReq
		if !api.Decode(w, r, &in) {
			return
		}
		cols, rows, nets, err := a.devExportTable(in)
		if err != nil {
			api.Error(w, 400, err.Error())
			return
		}
		var body []byte
		var ctype, ext string
		switch in.Format {
		case "xlsx":
			body, ctype, ext = devicesXLSX(cols, rows, nets), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "xlsx"
		case "csv":
			var b bytes.Buffer
			cw := csv.NewWriter(&b)
			head := []string{"Network"}
			for _, c := range cols {
				head = append(head, c.Label)
			}
			cw.Write(head)
			for i, r := range rows {
				cw.Write(append([]string{nets[i]}, r...))
			}
			cw.Flush()
			body, ctype, ext = b.Bytes(), "text/csv; charset=utf-8", "csv"
		case "json":
			out := make([]map[string]string, len(rows))
			for i, r := range rows {
				m := map[string]string{"network": nets[i]}
				for j, c := range cols {
					m[c.Key] = r[j]
				}
				out[i] = m
			}
			body, _ = json.MarshalIndent(map[string]any{"devices": out}, "", "  ")
			ctype, ext = "application/json", "json"
		case "pdf":
			body, ctype, ext = devicesPDF(cols, rows, a.boxName(), devScopeWords(in)), "application/pdf", "pdf"
		default:
			api.Error(w, 400, "unknown format")
			return
		}
		a.event(c.User.Username, "info", fmt.Sprintf("Exported %d devices as %s", len(rows), strings.ToUpper(ext)), devScopeWords(in)+".")
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Content-Disposition", `attachment; filename="devices-`+time.Now().Format("2006-01-02")+`.`+ext+`"`)
		w.Header().Set("Cache-Control", "no-store")
		w.Write(body)
	})
}
