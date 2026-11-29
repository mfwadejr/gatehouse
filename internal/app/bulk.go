package app

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"nopewarden/internal/api"
)

// Bulk actions on devices: move many to a network at once, take their override off, and decide many
// waiting devices at once. Every one of them works the same way. The request says which devices and
// what to do; the server works out the plan itself (never trusting a plan from the page), the Check
// call shows that plan without changing anything, and Apply saves every change in one go, puts the
// rules in place once, and rolls everything back if that fails. What was changed is kept for half an
// hour so it can be undone, and each change is written to the Logs.
//
// A move is the same Virtual Network Override a single device gets (override.go): the device's
// hardware address is placed on the VLAN network at NopeWarden's own port.

const bulkUndoFor = 30 * time.Minute

type bulkReq struct {
	IDs      []int64 `json:"ids"`
	Action   string  `json:"action"`   // move, clear, allow, block, place
	Network  string  `json:"network"`  // the VLAN network (its port name) for move and place
	Existing string  `json:"existing"` // for move: skip (leave devices that have an override) or replace
}

type bulkRow struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	MAC      string `json:"mac"`
	Now      string `json:"now"`    // where it is now, as words
	After    string `json:"after"`  // where it will be
	Status   string `json:"status"` // change, skip, same, problem
	Note     string `json:"note"`
	Reserved string `json:"reserved,omitempty"` // a reserved address that stays on another network
	Online   bool   `json:"online"`
}

type bulkPlan struct {
	Rows     []bulkRow `json:"rows"`
	Change   int       `json:"change"`
	Skip     int       `json:"skip"`
	Same     int       `json:"same"`
	Problem  int       `json:"problem"`
	Reserved int       `json:"reserved"`
	Overrid  int       `json:"overridden"`  // devices that already had an override on another network
	Existing []string  `json:"override_on"` // where those overrides are, as "Cameras 5"
	Target   string    `json:"target"`
	ops      []bulkOp
}

// bulkOp is one device's wanted state after the change.
type bulkOp struct {
	ID       int64
	MAC      string
	Approval string // "" leaves the approval state as it is
	Iface    string
	Home     string
}

// bulkPrev is a device's state before the change, kept for the undo.
type bulkPrev struct {
	ID       int64  `json:"id"`
	MAC      string `json:"mac"`
	Approval string `json:"approval"`
	Iface    string `json:"iface"`
	Home     string `json:"home"`
	SetIface string `json:"set_iface"`
	SetAppr  string `json:"set_approval"`
}

type bulkUndo struct {
	ID    string     `json:"id"`
	User  string     `json:"user"`
	At    int64      `json:"at"`
	Label string     `json:"label"`
	Rows  []bulkPrev `json:"rows"`
}

type bulkState struct {
	mu   sync.Mutex
	last *bulkUndo
}

// ovHome is the port a device keeps as its own when it is placed on a VLAN: where it was seen, unless
// that is a VLAN or the VLAN's own port. The same rule as placing one device.
func ovHome(curHome, mac string, t ovTarget, ts []ovTarget, leaseIface map[string]string) string {
	home := curHome
	if home == "" {
		if h := leaseIface[mac]; h != "" {
			if _, isVLAN := ovFind(ts, h); !isVLAN {
				home = h
			}
		}
	}
	if home == t.Parent {
		home = ""
	}
	return home
}

// leaseIfaces maps each device's hardware address to the port of the scope it holds a lease in.
func (a *App) leaseIfaces() map[string]string {
	out := map[string]string{}
	ls, err := a.DHCP.Leases()
	if err != nil {
		return out
	}
	scopeIface := map[string]string{}
	if rows, err := a.Config.Query(`SELECT name,iface FROM dhcp_scopes`); err == nil {
		for rows.Next() {
			var n, i string
			rows.Scan(&n, &i)
			scopeIface[n] = i
		}
		rows.Close()
	}
	for _, l := range ls {
		if i := scopeIface[l.Scope]; i != "" {
			out[strings.ToLower(l.MAC)] = i
		}
	}
	return out
}

// reservedElsewhere maps a hardware address to its reserved address when that reservation belongs to a
// scope on a different port than the one given.
func (a *App) reservedElsewhere(iface string) map[string]string {
	out := map[string]string{}
	rows, err := a.Config.Query(`SELECT lower(r.mac),r.ip,s.iface FROM dhcp_reservations r JOIN dhcp_scopes s ON s.id=r.scope_id`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var m, ip, i string
		if rows.Scan(&m, &ip, &i) == nil && i != iface {
			out[m] = ip
		}
	}
	return out
}

// bulkPlanFor works out, from a request alone, what would happen to each device.
func (a *App) bulkPlanFor(in bulkReq) (*bulkPlan, error) {
	switch in.Action {
	case "move", "clear", "allow", "block", "place":
	default:
		return nil, fmt.Errorf("choose what to do with the devices")
	}
	if len(in.IDs) == 0 {
		return nil, fmt.Errorf("no devices are selected")
	}
	ts := a.ovTargets()
	var target ovTarget
	needTarget := in.Action == "move" || in.Action == "place"
	if needTarget {
		t, ok := ovFind(ts, in.Network)
		if !ok {
			return nil, fmt.Errorf("choose one of your VLAN networks (a network with a VLAN number)")
		}
		target = t
	}
	holding := ""
	if in.Action == "block" || in.Action == "allow" {
		holding = a.Config.Setting(approvalHolding, "")
		if in.Action == "block" {
			if _, ok := ovFind(ts, holding); !ok {
				return nil, fmt.Errorf("there is no holding network. Choose one under New device approval first")
			}
		}
	}
	names := map[string]string{}
	for _, t := range ts {
		names[t.Iface] = t.Network
	}
	rowsNow := map[int64]deviceRow{}
	if rs, err := a.deviceRows(); err == nil {
		for _, r := range rs {
			rowsNow[r.ID] = r
		}
	}
	lease := a.leaseIfaces()
	resv := a.reservedElsewhere(target.Iface)
	p := &bulkPlan{Rows: []bulkRow{}, Existing: []string{}, Target: target.Network}
	byNet := map[string]int{}
	seen := map[int64]bool{}
	for _, id := range in.IDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		var mac, name, ovIface, ovHomeNow, appr string
		if a.Config.QueryRow(`SELECT lower(mac),COALESCE(name,''),COALESCE(override_iface,''),COALESCE(override_home,''),COALESCE(approval,'') FROM devices WHERE id=?`, id).Scan(&mac, &name, &ovIface, &ovHomeNow, &appr) != nil {
			p.Rows = append(p.Rows, bulkRow{ID: id, Status: "problem", Note: "That device is no longer in the list."})
			p.Problem++
			continue
		}
		cur := rowsNow[id]
		show := name
		if show == "" {
			show = cur.Hostname
		}
		if show == "" {
			show = mac
		}
		now := "No network seen"
		switch {
		case ovIface != "":
			now = names[ovIface] + " (override)"
			if names[ovIface] == "" {
				now = ovIface + " (override)"
			}
		case cur.Network != "":
			now = cur.Network
		}
		row := bulkRow{ID: id, Name: show, MAC: mac, Now: now, After: now, Online: cur.Online}
		op := bulkOp{ID: id, MAC: mac, Iface: ovIface, Home: ovHomeNow}
		switch in.Action {
		case "move", "place":
			switch {
			case ovIface == target.Iface && (in.Action == "move" || appr == "ok"):
				row.Status, row.Note = "same", "Already placed on "+target.Network+"."
			case in.Action == "move" && ovIface == "" && cur.Network != "" && cur.Network == target.Network:
				row.Status, row.Note = "same", "Already on "+target.Network+", nothing to do."
			case in.Action == "move" && ovIface != "" && in.Existing != "replace":
				row.Status = "skip"
				row.Note = "Left where you put it (override on " + names[ovIface] + ")."
				p.Overrid++
				byNet[names[ovIface]]++
			default:
				if in.Action == "move" && ovIface != "" {
					p.Overrid++
					byNet[names[ovIface]]++
				}
				row.Status, row.After = "change", target.Network
				op.Iface = target.Iface
				op.Home = ovHome(ovHomeNow, mac, target, ts, lease)
				if in.Action == "place" {
					op.Approval = "ok"
				}
				if ip, ok := resv[mac]; ok {
					row.Reserved = ip
					row.Note = "The reserved address " + ip + " stays on its old network."
					p.Reserved++
				}
			}
		case "clear":
			if ovIface == "" {
				row.Status, row.Note = "same", "It has no override."
			} else {
				row.Status, row.After = "change", "Its own network"
				op.Iface, op.Home = "", ""
			}
		case "allow":
			row.Status, op.Approval = "change", "ok"
			row.After = "Allowed"
			if ovIface == holding {
				op.Iface, op.Home = "", ""
				row.After = "Its own network"
			}
		case "block":
			row.Status, op.Approval = "change", "blocked"
			hold, _ := ovFind(ts, holding)
			op.Iface = hold.Iface
			op.Home = homeOf(ts, lease[mac], hold)
			row.After = "Blocked, on " + hold.Network
		}
		if row.Status == "change" {
			p.Change++
			p.ops = append(p.ops, op)
		} else if row.Status == "skip" {
			p.Skip++
		} else if row.Status == "same" {
			p.Same++
		}
		p.Rows = append(p.Rows, row)
	}
	for n, c := range byNet {
		p.Existing = append(p.Existing, fmt.Sprintf("%s %d", n, c))
	}
	sort.Strings(p.Existing)
	return p, nil
}

// bulkWrite saves the planned states in one transaction and puts the rules in place once. On failure
// every device goes back to how it was, in the database and in the rules.
func (a *App) bulkWrite(ops []bulkOp) ([]bulkPrev, error) {
	prevs := make([]bulkPrev, 0, len(ops))
	for _, op := range ops {
		var pv bulkPrev
		pv.ID, pv.MAC = op.ID, op.MAC
		if a.Config.QueryRow(`SELECT COALESCE(approval,''),COALESCE(override_iface,''),COALESCE(override_home,'') FROM devices WHERE id=?`, op.ID).Scan(&pv.Approval, &pv.Iface, &pv.Home) != nil {
			continue
		}
		pv.SetIface, pv.SetAppr = op.Iface, op.Approval
		if pv.SetAppr == "" {
			pv.SetAppr = pv.Approval
		}
		prevs = append(prevs, pv)
	}
	apply := func(f func(p bulkPrev) (string, string, string)) error {
		tx, err := a.Config.Begin()
		if err != nil {
			return err
		}
		for _, p := range prevs {
			appr, iface, home := f(p)
			if _, err := tx.Exec(`UPDATE devices SET approval=?,override_iface=?,override_home=? WHERE id=?`, appr, iface, home, p.ID); err != nil {
				tx.Rollback()
				return err
			}
		}
		return tx.Commit()
	}
	homes := map[int64]string{}
	for _, op := range ops {
		homes[op.ID] = op.Home
	}
	if err := apply(func(p bulkPrev) (string, string, string) { return p.SetAppr, p.SetIface, homes[p.ID] }); err != nil {
		return nil, err
	}
	if err := a.overrideSync(true); err != nil {
		apply(func(p bulkPrev) (string, string, string) { return p.Approval, p.Iface, p.Home })
		a.overrideSync(true)
		return nil, err
	}
	for _, p := range prevs {
		a.DHCP.ForgetMAC(p.MAC)
	}
	a.Devices.Rebuild()
	a.Bus.Publish("devices", map[string]int64{"at": time.Now().Unix()})
	return prevs, nil
}

type bulkReport struct {
	Done     int       `json:"done"`
	Renewed  int       `json:"renewed"`  // online now, so they take the new network at once
	Waiting  int       `json:"waiting"`  // not connected now, so they move when they next connect
	Reserved int       `json:"reserved"` // keep a reservation on their old network
	Skipped  int       `json:"skipped"`  // left alone on purpose
	Problems int       `json:"problems"`
	Rows     []bulkRow `json:"rows"`
	Undo     string    `json:"undo"`
	Label    string    `json:"label"`
	Expires  int64     `json:"expires"`
}

func bulkLabel(in bulkReq, p *bulkPlan, n int) string {
	switch in.Action {
	case "move":
		return fmt.Sprintf("Moved %d device%s to %s", n, plural(n), p.Target)
	case "place":
		return fmt.Sprintf("Allowed and placed %d device%s on %s", n, plural(n), p.Target)
	case "clear":
		return fmt.Sprintf("Removed the override from %d device%s", n, plural(n))
	case "allow":
		return fmt.Sprintf("Allowed %d waiting device%s", n, plural(n))
	}
	return fmt.Sprintf("Blocked %d waiting device%s", n, plural(n))
}

func (a *App) bulkApply(in bulkReq, user string) (*bulkReport, error) {
	p, err := a.bulkPlanFor(in)
	if err != nil {
		return nil, err
	}
	rep := &bulkReport{Skipped: p.Skip, Rows: p.Rows, Reserved: p.Reserved}
	for _, r := range p.Rows {
		if r.Status == "problem" {
			rep.Problems++
		}
	}
	if len(p.ops) == 0 {
		return rep, nil
	}
	prevs, err := a.bulkWrite(p.ops)
	if err != nil {
		return nil, err
	}
	rep.Done = len(prevs)
	done := map[int64]bool{}
	for _, pv := range prevs {
		done[pv.ID] = true
	}
	for _, r := range p.Rows {
		if r.Status == "change" && done[r.ID] {
			if r.Online {
				rep.Renewed++
			} else {
				rep.Waiting++
			}
		}
	}
	rep.Label = bulkLabel(in, p, rep.Done)
	u := &bulkUndo{ID: newBulkID(), User: user, At: time.Now().Unix(), Label: rep.Label, Rows: prevs}
	a.bulk.mu.Lock()
	a.bulk.last = u
	a.bulk.mu.Unlock()
	if b, err := json.Marshal(u); err == nil {
		a.Config.SetSetting("bulk.undo", string(b))
	}
	rep.Undo, rep.Expires = u.ID, u.At+int64(bulkUndoFor/time.Second)
	a.event(user, "info", rep.Label, fmt.Sprintf("%d changed, %d left alone, %d need a look.", rep.Done, rep.Skipped, rep.Problems))
	return rep, nil
}

func newBulkID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// bulkUndoNow returns the undo that can still be used, or nil.
func (a *App) bulkUndoNow() *bulkUndo {
	a.bulk.mu.Lock()
	defer a.bulk.mu.Unlock()
	if a.bulk.last == nil {
		if s := a.Config.Setting("bulk.undo", ""); s != "" {
			var u bulkUndo
			if json.Unmarshal([]byte(s), &u) == nil {
				a.bulk.last = &u
			}
		}
	}
	if a.bulk.last == nil || time.Since(time.Unix(a.bulk.last.At, 0)) > bulkUndoFor {
		return nil
	}
	return a.bulk.last
}

type bulkUndoReport struct {
	Restored int `json:"restored"`
	Changed  int `json:"changed"` // changed again since, so left alone
}

func (a *App) bulkUndoApply(id, user string) (*bulkUndoReport, error) {
	u := a.bulkUndoNow()
	if u == nil || u.ID != id {
		return nil, fmt.Errorf("there is nothing to undo. The undo lasts 30 minutes")
	}
	rep := &bulkUndoReport{}
	var back []bulkPrev
	for _, r := range u.Rows {
		var appr, iface string
		if a.Config.QueryRow(`SELECT COALESCE(approval,''),COALESCE(override_iface,'') FROM devices WHERE id=?`, r.ID).Scan(&appr, &iface) != nil {
			continue
		}
		if iface != r.SetIface || appr != r.SetAppr {
			rep.Changed++ // someone changed this device since; leave it
			continue
		}
		back = append(back, r)
	}
	if len(back) > 0 {
		now := make([]bulkPrev, 0, len(back))
		for _, r := range back {
			var c bulkPrev
			c.ID, c.MAC = r.ID, r.MAC
			a.Config.QueryRow(`SELECT COALESCE(approval,''),COALESCE(override_iface,''),COALESCE(override_home,'') FROM devices WHERE id=?`, r.ID).Scan(&c.Approval, &c.Iface, &c.Home)
			now = append(now, c)
		}
		tx, err := a.Config.Begin()
		if err != nil {
			return nil, err
		}
		for _, r := range back {
			if _, err := tx.Exec(`UPDATE devices SET approval=?,override_iface=?,override_home=? WHERE id=?`, r.Approval, r.Iface, r.Home, r.ID); err != nil {
				tx.Rollback()
				return nil, err
			}
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		if err := a.overrideSync(true); err != nil {
			tx2, e2 := a.Config.Begin()
			if e2 == nil {
				for _, c := range now {
					tx2.Exec(`UPDATE devices SET approval=?,override_iface=?,override_home=? WHERE id=?`, c.Approval, c.Iface, c.Home, c.ID)
				}
				tx2.Commit()
			}
			a.overrideSync(true)
			return nil, err
		}
		for _, r := range back {
			a.DHCP.ForgetMAC(r.MAC)
		}
		rep.Restored = len(back)
		a.Devices.Rebuild()
		a.Bus.Publish("devices", map[string]int64{"at": time.Now().Unix()})
	}
	a.bulk.mu.Lock()
	a.bulk.last = nil
	a.bulk.mu.Unlock()
	a.Config.SetSetting("bulk.undo", "")
	a.event(user, "info", "Undid: "+u.Label, fmt.Sprintf("%d put back, %d changed again since and left alone.", rep.Restored, rep.Changed))
	return rep, nil
}

var _ = sql.ErrNoRows

func (a *App) registerBulkRoutes() {
	s := a.API
	s.HandleAdmin("POST /api/devices/bulk/check", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		var in bulkReq
		if !api.Decode(w, r, &in) {
			return
		}
		p, err := a.bulkPlanFor(in)
		if err != nil {
			api.Error(w, 409, err.Error())
			return
		}
		api.JSON(w, 200, p)
	})
	s.HandleAdmin("POST /api/devices/bulk/apply", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		var in bulkReq
		if !api.Decode(w, r, &in) {
			return
		}
		rep, err := a.bulkApply(in, c.User.Username)
		if err != nil {
			api.Error(w, 409, err.Error())
			return
		}
		api.JSON(w, 200, rep)
	})
	s.HandleAdmin("GET /api/devices/bulk/undo", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		u := a.bulkUndoNow()
		if u == nil {
			api.JSON(w, 200, map[string]any{"available": false})
			return
		}
		api.JSON(w, 200, map[string]any{"available": true, "id": u.ID, "label": u.Label, "count": len(u.Rows), "by": u.User, "at": u.At, "expires": u.At + int64(bulkUndoFor/time.Second)})
	})
	s.HandleAdmin("POST /api/devices/bulk/undo", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		var in struct {
			ID string `json:"id"`
		}
		if !api.Decode(w, r, &in) {
			return
		}
		rep, err := a.bulkUndoApply(in.ID, c.User.Username)
		if err != nil {
			api.Error(w, 409, err.Error())
			return
		}
		api.JSON(w, 200, rep)
	})
}
