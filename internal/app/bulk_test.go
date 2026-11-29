package app

import (
	"errors"
	"strings"
	"testing"
)

func bulkBox(t *testing.T) (*client, *fakeNet, map[string]int64) {
	t.Helper()
	c, fn, _ := siteBox(t, "192.168.1.1/24")
	a := c.app
	addVLAN(t, a, "eth1.20", "Cameras", 20, "eth1", true)
	addVLAN(t, a, "eth1.30", "Streaming", 30, "eth1", true)
	addVLAN(t, a, "eth1.40", "Waiting", 40, "eth1", true)
	ids := map[string]int64{}
	for _, d := range []struct{ k, mac string }{
		{"a", "aa:bb:cc:00:00:0a"}, {"b", "aa:bb:cc:00:00:0b"}, {"c", "aa:bb:cc:00:00:0c"}, {"d", "aa:bb:cc:00:00:0d"},
	} {
		id, err := a.Devices.Create(d.mac, "dev-"+d.k)
		if err != nil {
			t.Fatal(err)
		}
		ids[d.k] = id
	}
	// a is forced onto Cameras by hand, d is already on Streaming by override.
	a.Config.Exec(`UPDATE devices SET override_iface='eth1.20' WHERE id=?`, ids["a"])
	a.Config.Exec(`UPDATE devices SET override_iface='eth1.30' WHERE id=?`, ids["d"])
	return c, fn, ids
}

func ovOf(a *App, id int64) string {
	var o string
	a.Config.QueryRow(`SELECT override_iface FROM devices WHERE id=?`, id).Scan(&o)
	return o
}

func TestBulkMoveChecksThenAppliesInOneGo(t *testing.T) {
	c, fn, ids := bulkBox(t)
	a := c.app
	all := []int64{ids["a"], ids["b"], ids["c"], ids["d"]}

	rc, m, raw := c.call("POST", "/api/devices/bulk/check", map[string]any{"ids": all, "action": "move", "network": "eth1.30", "existing": "skip"})
	if rc != 200 {
		t.Fatalf("check: %d %s", rc, raw)
	}
	if m["change"].(float64) != 2 || m["skip"].(float64) != 1 || m["same"].(float64) != 1 {
		t.Fatalf("skip mode: %v", m)
	}
	if len(m["override_on"].([]any)) != 1 || m["override_on"].([]any)[0] != "Cameras 1" {
		t.Fatalf("where the overrides are: %v", m["override_on"])
	}
	// Checking changed nothing.
	if ovOf(a, ids["b"]) != "" || ovOf(a, ids["a"]) != "eth1.20" {
		t.Fatal("check must not change anything")
	}

	before := len(fn.ovPlans)
	rc, m, raw = c.call("POST", "/api/devices/bulk/apply", map[string]any{"ids": all, "action": "move", "network": "eth1.30", "existing": "skip"})
	if rc != 200 || m["done"].(float64) != 2 {
		t.Fatalf("apply: %d %s", rc, raw)
	}
	if ovOf(a, ids["b"]) != "eth1.30" || ovOf(a, ids["c"]) != "eth1.30" || ovOf(a, ids["a"]) != "eth1.20" {
		t.Fatal("b and c move, a is left where it was put")
	}
	fn.mu.Lock()
	applied := len(fn.ovPlans) - before
	last := fn.ovPlans[len(fn.ovPlans)-1]
	fn.mu.Unlock()
	if applied != 1 {
		t.Fatalf("the whole batch is put in place once, got %d applies", applied)
	}
	if len(last.Rules) != 4 {
		t.Fatalf("rules for a, b, c and d: %+v", last)
	}

	// Replace mode moves the hand-placed one too.
	rc, m, _ = c.call("POST", "/api/devices/bulk/apply", map[string]any{"ids": []int64{ids["a"]}, "action": "move", "network": "eth1.30", "existing": "replace"})
	if rc != 200 || m["done"].(float64) != 1 || ovOf(a, ids["a"]) != "eth1.30" {
		t.Fatalf("replace: %d %v", rc, m)
	}
}

func TestBulkFailedApplyRollsEverythingBack(t *testing.T) {
	c, fn, ids := bulkBox(t)
	a := c.app
	fn.mu.Lock()
	fn.ovErr = errors.New("kernel cannot tag")
	fn.mu.Unlock()
	rc, _, raw := c.call("POST", "/api/devices/bulk/apply", map[string]any{"ids": []int64{ids["b"], ids["c"]}, "action": "move", "network": "eth1.30"})
	if rc != 409 || !strings.Contains(string(raw), "kernel") {
		t.Fatalf("a failure must be plain: %d %s", rc, raw)
	}
	if ovOf(a, ids["b"]) != "" || ovOf(a, ids["c"]) != "" {
		t.Fatal("a failed batch must not be saved")
	}
	if a.bulkUndoNow() != nil {
		t.Fatal("a failed batch leaves nothing to undo")
	}
}

func TestBulkUndoPutsBackAndLeavesLaterChangesAlone(t *testing.T) {
	c, _, ids := bulkBox(t)
	a := c.app
	rc, m, raw := c.call("POST", "/api/devices/bulk/apply", map[string]any{"ids": []int64{ids["b"], ids["c"]}, "action": "move", "network": "eth1.30"})
	if rc != 200 {
		t.Fatalf("%d %s", rc, raw)
	}
	id := m["undo"].(string)
	if _, g, _ := c.call("GET", "/api/devices/bulk/undo", nil); g["available"] != true || g["count"].(float64) != 2 {
		t.Fatalf("undo is offered: %v", g)
	}
	// Someone moves c to Cameras by hand afterwards.
	if err := a.setOverride(ids["c"], "eth1.20"); err != nil {
		t.Fatal(err)
	}
	rc, m, raw = c.call("POST", "/api/devices/bulk/undo", map[string]any{"id": id})
	if rc != 200 || m["restored"].(float64) != 1 || m["changed"].(float64) != 1 {
		t.Fatalf("undo: %d %s", rc, raw)
	}
	if ovOf(a, ids["b"]) != "" {
		t.Fatal("b goes back")
	}
	if ovOf(a, ids["c"]) != "eth1.20" {
		t.Fatal("c was changed again by hand and must be left alone")
	}
	if rc, _, _ := c.call("POST", "/api/devices/bulk/undo", map[string]any{"id": id}); rc != 409 {
		t.Fatal("an undo can be used once")
	}
}

func TestBulkClearAndReservationWarning(t *testing.T) {
	c, _, ids := bulkBox(t)
	a := c.app
	// b has an address reserved on the Cameras network; moving it to Streaming leaves that behind.
	var sid int64
	a.Config.QueryRow(`SELECT id FROM dhcp_scopes WHERE iface='eth1.20'`).Scan(&sid)
	a.Config.Exec(`INSERT INTO dhcp_reservations(scope_id,mac,ip,hostname) VALUES(?,?,?,?)`, sid, "aa:bb:cc:00:00:0b", "192.168.20.50", "b")
	_, m, _ := c.call("POST", "/api/devices/bulk/check", map[string]any{"ids": []int64{ids["b"], ids["c"]}, "action": "move", "network": "eth1.30"})
	if m["reserved"].(float64) != 1 {
		t.Fatalf("reservation warning: %v", m)
	}
	rows := m["rows"].([]any)
	if r := rows[0].(map[string]any); r["reserved"] != "192.168.20.50" || !strings.Contains(r["note"].(string), "stays on its old network") {
		t.Fatalf("row: %v", r)
	}
	// Clearing removes only the overrides that exist.
	rc, m, raw := c.call("POST", "/api/devices/bulk/apply", map[string]any{"ids": []int64{ids["a"], ids["b"], ids["d"]}, "action": "clear"})
	if rc != 200 || m["done"].(float64) != 2 || ovOf(a, ids["a"]) != "" || ovOf(a, ids["d"]) != "" {
		t.Fatalf("clear: %d %s", rc, raw)
	}
	// Unknown network and empty selection are refused in words.
	if rc, _, raw := c.call("POST", "/api/devices/bulk/check", map[string]any{"ids": []int64{ids["b"]}, "action": "move", "network": "nope"}); rc != 409 || !strings.Contains(string(raw), "VLAN") {
		t.Fatalf("unknown network: %d %s", rc, raw)
	}
	if rc, _, raw := c.call("POST", "/api/devices/bulk/check", map[string]any{"ids": []int64{}, "action": "move", "network": "eth1.30"}); rc != 409 || !strings.Contains(string(raw), "selected") {
		t.Fatalf("empty: %d %s", rc, raw)
	}
}

func TestBulkApprovalDecisions(t *testing.T) {
	c, _, ids := bulkBox(t)
	a := c.app
	if rc, _, raw := c.call("PUT", "/api/approval", map[string]any{"enabled": true, "holding": "eth1.40"}); rc != 200 {
		t.Fatalf("enable: %d %s", rc, raw)
	}
	p1, _ := a.Devices.Create("aa:bb:cc:00:01:01", "new-1")
	p2, _ := a.Devices.Create("aa:bb:cc:00:01:02", "new-2")
	p3, _ := a.Devices.Create("aa:bb:cc:00:01:03", "new-3")
	for _, id := range []int64{p1, p2, p3} {
		a.Config.Exec(`UPDATE devices SET approval='pending',override_iface='eth1.40' WHERE id=?`, id)
	}
	// Place two on Streaming at once.
	rc, m, raw := c.call("POST", "/api/devices/bulk/apply", map[string]any{"ids": []int64{p1, p2}, "action": "place", "network": "eth1.30"})
	if rc != 200 || m["done"].(float64) != 2 || ovOf(a, p1) != "eth1.30" {
		t.Fatalf("place: %d %s", rc, raw)
	}
	var ap string
	a.Config.QueryRow(`SELECT approval FROM devices WHERE id=?`, p1).Scan(&ap)
	if ap != "ok" {
		t.Fatalf("placed devices are allowed: %q", ap)
	}
	// Block the third: it stays on the holding network and is marked blocked.
	rc, _, _ = c.call("POST", "/api/devices/bulk/apply", map[string]any{"ids": []int64{p3}, "action": "block"})
	a.Config.QueryRow(`SELECT approval FROM devices WHERE id=?`, p3).Scan(&ap)
	if rc != 200 || ap != "blocked" || ovOf(a, p3) != "eth1.40" {
		t.Fatalf("block: %d %q %q", rc, ap, ovOf(a, p3))
	}
	// Allow it: it comes off the holding network.
	rc, _, _ = c.call("POST", "/api/devices/bulk/apply", map[string]any{"ids": []int64{p3}, "action": "allow"})
	a.Config.QueryRow(`SELECT approval FROM devices WHERE id=?`, p3).Scan(&ap)
	if rc != 200 || ap != "ok" || ovOf(a, p3) != "" {
		t.Fatalf("allow: %d %q %q", rc, ap, ovOf(a, p3))
	}
	_ = ids
}
