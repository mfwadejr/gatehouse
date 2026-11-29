package app

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/netip"
	"strings"

	"nopewarden/internal/api"
)

// sqlq is what both the database and a transaction can do; the removal helpers use either.
type sqlq interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type removalScope struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Subnet string `json:"subnet"`
	Range  string `json:"range"`
	Iface  string `json:"iface"`
}

// removalImpact says what taking a network away also takes with it, so the person is told before
// confirming and nothing is left behind afterwards.
type removalImpact struct {
	Name       string         `json:"name"`
	Iface      string         `json:"iface,omitempty"`
	Zone       string         `json:"zone,omitempty"`
	ZoneID     int64          `json:"zone_id,omitempty"`
	RemoveZone bool           `json:"remove_zone"`
	Management bool           `json:"management"`
	Rules      int            `json:"rules"`
	Scopes     []removalScope `json:"scopes"`
	OtherPorts []string       `json:"other_ports,omitempty"`
	Kept       string         `json:"kept,omitempty"`   // why the firewall network stays, in plain words
	Refuse     string         `json:"refuse,omitempty"` // why this cannot be removed yet, in plain words (nothing is changed)
	Blocks     []string       `json:"blocks,omitempty"` // blocks that apply to this network and will lose it
	Devices    int            `json:"devices"`          // known devices whose address is in the network
	DevicesOn  int            `json:"devices_online"`   // of those, the ones online now
}

// countDevices fills in how many devices are on the network being removed.
func (a *App) countDevices(imp *removalImpact) {
	if a.Devices == nil {
		return
	}
	var nets []netip.Prefix
	for _, s := range imp.Scopes {
		if p, err := netip.ParsePrefix(s.Subnet); err == nil {
			nets = append(nets, p)
		}
	}
	if len(nets) == 0 {
		return
	}
	list, err := a.Devices.List()
	if err != nil {
		return
	}
	for _, d := range list {
		ip, err := netip.ParseAddr(d.IP)
		if err != nil {
			continue
		}
		for _, p := range nets {
			if p.Contains(ip) {
				imp.Devices++
				if d.Online {
					imp.DevicesOn++
				}
				break
			}
		}
	}
}

func scopesWhere(q sqlq, where string, args ...any) []removalScope {
	rows, err := q.Query(`SELECT id,name,iface,subnet,range_start,range_end FROM dhcp_scopes WHERE `+where, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []removalScope
	for rows.Next() {
		var s removalScope
		var a, b string
		rows.Scan(&s.ID, &s.Name, &s.Iface, &s.Subnet, &a, &b)
		if a != "" {
			s.Range = a + " to " + b
		}
		out = append(out, s)
	}
	return out
}

func zoneRules(q sqlq, name string) int {
	var n int
	q.QueryRow(`SELECT count(*) FROM fw_rules WHERE from_zone=? OR to_zone=?`, name, name).Scan(&n)
	return n
}

// ifaceImpact is what removing one port's network (its address, DHCP range and, when it was the
// last port, its firewall network) takes with it.
func ifaceImpact(q sqlq, id int64) (*removalImpact, error) {
	var name string
	var zid sql.NullInt64
	if err := q.QueryRow(`SELECT name,zone_id FROM interfaces WHERE id=?`, id).Scan(&name, &zid); err != nil {
		return nil, fmt.Errorf("that network was not found")
	}
	imp := &removalImpact{Name: name, Iface: name, Scopes: scopesWhere(q, `iface=?`, name)}
	if !zid.Valid {
		return imp, nil
	}
	var zname, kind string
	var mgmt int
	if err := q.QueryRow(`SELECT name,kind,management FROM zones WHERE id=?`, zid.Int64).Scan(&zname, &kind, &mgmt); err != nil {
		return imp, nil
	}
	imp.Zone, imp.ZoneID, imp.Management = zname, zid.Int64, mgmt == 1
	imp.Name = zname
	rows, err := q.Query(`SELECT name FROM interfaces WHERE zone_id=? AND id<>?`, zid.Int64, id)
	if err == nil {
		for rows.Next() {
			var n string
			rows.Scan(&n)
			imp.OtherPorts = append(imp.OtherPorts, n)
		}
		rows.Close()
	}
	switch {
	case len(imp.OtherPorts) > 0:
		imp.Kept = fmt.Sprintf("%s stays, because %s is still part of it.", zname, strings.Join(imp.OtherPorts, ", "))
	case mgmt == 1 && !otherManager(q, zid.Int64):
		// The only way back into the console. Nothing is removed and nothing is left half-done.
		imp.Refuse = fmt.Sprintf("%s is the only network that can manage NopeWarden. Make another network able to manage it first (Firewall, Networks, Edit, Can manage NopeWarden), then remove this one.", zname)
	default:
		imp.RemoveZone = true
		imp.Rules = zoneRules(q, zname)
	}
	return imp, nil
}

// otherManager says whether some other firewall network that can manage NopeWarden still has a
// port, so taking this one away cannot lock the person out.
func otherManager(q sqlq, zoneID int64) bool {
	var n int
	q.QueryRow(`SELECT count(*) FROM zones z WHERE z.id<>? AND z.management=1 AND z.kind NOT IN ('wan')
		AND EXISTS (SELECT 1 FROM interfaces i WHERE i.zone_id=z.id AND i.enabled=1)`, zoneID).Scan(&n)
	return n > 0
}

// zoneImpact is what removing a firewall network takes with it. The ports stay (with their
// addresses) and show as not attached to anything, except that their DHCP ranges go.
func zoneImpact(q sqlq, id int64) (*removalImpact, error) {
	var name string
	var mgmt int
	if err := q.QueryRow(`SELECT name,management FROM zones WHERE id=?`, id).Scan(&name, &mgmt); err != nil {
		return nil, fmt.Errorf("that network was not found")
	}
	imp := &removalImpact{Name: name, Zone: name, ZoneID: id, RemoveZone: true, Management: mgmt == 1, Rules: zoneRules(q, name)}
	rows, err := q.Query(`SELECT name FROM interfaces WHERE zone_id=? ORDER BY id`, id)
	if err == nil {
		for rows.Next() {
			var n string
			rows.Scan(&n)
			imp.OtherPorts = append(imp.OtherPorts, n)
		}
		rows.Close()
	}
	if mgmt == 1 {
		// Its DHCP range keeps handing out addresses so a laptop on it is not cut off.
		return imp, nil
	}
	for _, p := range imp.OtherPorts {
		imp.Scopes = append(imp.Scopes, scopesWhere(q, `iface=?`, p)...)
	}
	// A range left behind by an earlier removal: same name, port gone.
	imp.Scopes = append(imp.Scopes, scopesWhere(q, `name=? AND iface NOT IN (SELECT name FROM interfaces)`, name)...)
	return imp, nil
}

func (a *App) networkCleanupRoutes(s *api.Server) {
	s.Handle("GET /api/net/interfaces/{id}/removal", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		id, good := pathID(r)
		if !good {
			fail(w, errBadID)
			return
		}
		imp, err := ifaceImpact(a.Config, id)
		if err != nil {
			fail(w, err)
			return
		}
		if imp.RemoveZone {
			imp.Blocks = a.blocksUsing("network", imp.Zone)
		}
		a.countDevices(imp)
		api.JSON(w, 200, imp)
	})
	s.Handle("GET /api/fw/zones/{id}/removal", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		id, good := pathID(r)
		if !good {
			fail(w, errBadID)
			return
		}
		imp, err := zoneImpact(a.Config, id)
		if err != nil {
			fail(w, err)
			return
		}
		imp.Blocks = a.blocksUsing("network", imp.Zone)
		a.countDevices(imp)
		api.JSON(w, 200, imp)
	})
}

func deleteScopes(tx *sql.Tx, scopes []removalScope) {
	for _, s := range scopes {
		tx.Exec(`DELETE FROM dhcp_scopes WHERE id=?`, s.ID)
	}
}
