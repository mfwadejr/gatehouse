package app

import (
	"reflect"
	"sync"
	"testing"
	"time"

	"nopewarden/internal/fw"
)

// addNet makes a network on an interface: a zone, and the interface in it.
func addNet(t *testing.T, a *App, zone, iface, kind, parent string, vid int) {
	t.Helper()
	res, err := a.Config.Exec(`INSERT INTO zones(name,kind) VALUES(?,?)`, zone, "trusted")
	if err != nil {
		t.Fatal(err)
	}
	zid, _ := res.LastInsertId()
	if _, err := a.Config.Exec(`INSERT INTO interfaces(name,kind,parent,vlan_id,zone_id,ipv4_cidr) VALUES(?,?,?,?,?,?)`, iface, kind, parent, vid, zid, "10.9.9.1/24"); err != nil {
		t.Fatal(err)
	}
}

// A port with no network of its own, only carrying VLANs: it is in no zone.
func addBarePort(t *testing.T, a *App, iface string) {
	t.Helper()
	if _, err := a.Config.Exec(`INSERT INTO interfaces(name,kind,ipv4_cidr) VALUES(?,?,?)`, iface, "phys", ""); err != nil {
		t.Fatal(err)
	}
}

func speeds(a *App) map[string][2]float64 { return a.netTraffic.latest() }

// step moves the fake counters on by one second and takes a reading.
func step(a *App, ff *fakeFW, t0 time.Time, n int, add map[string]fw.NetCount) time.Time {
	ff.mu.Lock()
	if ff.netCounts == nil {
		ff.netCounts = map[string]fw.NetCount{}
	}
	for k, v := range add {
		c := ff.netCounts[k]
		c.Rx += v.Rx
		c.Tx += v.Tx
		ff.netCounts[k] = c
	}
	ff.mu.Unlock()
	t := t0.Add(time.Duration(n) * time.Second)
	a.refreshNetCounts(t)
	a.sampleNetworks(t)
	return t
}

// The whole point: Home streams at 80 Mbit/s and the port that carries it also carries Default's own
// small traffic. Each network reads only its own, however the layout is made.
func TestNetworkSpeedsAreEachNetworksOwn(t *testing.T) {
	c, _, ff := siteBox(t, "192.168.1.1/24")
	a := c.app
	// The kernel's counters, as they are now: the port counts every VLAN riding on it plus overhead.
	oldRaw, oldKids := readCounterRaw, vlanChildren
	t.Cleanup(func() { readCounterRaw, vlanChildren = oldRaw, oldKids })
	vlanChildren = func() map[string][]string { return map[string][]string{"eth1": {"eth1.2"}} }
	var raw = map[string]uint64{}
	readCounterRaw = func(dev, name string) (uint64, bool) { v, ok := raw[dev+"|"+name]; return v, ok }
	addNet(t, a, "Streaming", "eth1.2", "vlan", "eth1", 2)

	t0 := time.Now()
	// Counters start; the first reading has nothing to compare with.
	ff.netCounts = map[string]fw.NetCount{"eth1": {}, "eth1.2": {}}
	a.refreshNetCounts(t0)
	a.sampleNetworks(t0)
	// One second later: Home carried 10 MB to its device, Default 400 KB. The port's own kernel counter
	// shows Default plus Home plus 4 % overhead on Home's bytes.
	raw["eth1.2|tx_bytes"], raw["eth1.2|rx_bytes"] = 10_000_000, 100_000
	raw["eth1|tx_bytes"], raw["eth1|rx_bytes"] = 400_000+10_400_000, 20_000+104_000
	step(a, ff, t0, 1, map[string]fw.NetCount{"eth1": {Rx: 20_000, Tx: 400_000}, "eth1.2": {Rx: 100_000, Tx: 10_000_000}})
	got := speeds(a)
	// "down" is what the devices received, which is what the interface sent.
	if g := got["Streaming"]; g[1] != 10_000_000*8 || g[0] != 100_000*8 {
		t.Fatalf("Streaming read %v", g)
	}
	// The port's own network (Home here) reads only its own traffic, not Streaming's, and not the
	// overhead of Streaming's bytes the port counted on the wire.
	if g := got["Home"]; g[1] != 400_000*8 || g[0] != 20_000*8 {
		t.Fatalf("Home read %v, want only its own 400 KB down and 20 KB up", g)
	}
}

// When the table cannot be read, the kernel's counters are used as before, and a switch from one
// source to the other never shows as a jump.
func TestNetworkSpeedsFallBackWithoutAJump(t *testing.T) {
	c, _, ff := siteBox(t, "192.168.1.1/24")
	a := c.app
	oldRaw := readCounterRaw
	t.Cleanup(func() { readCounterRaw = oldRaw })
	kernel := uint64(5_000_000_000) // a big number already, as a real port's counter is
	readCounterRaw = func(dev, name string) (uint64, bool) { return kernel, true }

	t0 := time.Now()
	// No table: the kernel's counters. Two readings, 1 MB apart.
	a.refreshNetCounts(t0)
	a.sampleNetworks(t0)
	kernel += 1_000_000
	a.refreshNetCounts(t0.Add(time.Second))
	a.sampleNetworks(t0.Add(time.Second))
	if g := speeds(a)["Home"]; g[1] != 1_000_000*8 {
		t.Fatalf("kernel reading: %v", g)
	}
	// The table appears with small numbers: that must not read as a negative or a spike.
	ff.netCounts = map[string]fw.NetCount{"eth1": {Rx: 10, Tx: 20}}
	a.refreshNetCounts(t0.Add(2 * time.Second))
	a.sampleNetworks(t0.Add(2 * time.Second))
	if g := speeds(a)["Home"]; g[0] != 0 || g[1] != 0 {
		t.Fatalf("switching source must read as one empty second, got %v", g)
	}
	// Then it counts normally from the table (one more second to get a starting point).
	step(a, ff, t0, 3, map[string]fw.NetCount{"eth1": {Rx: 500, Tx: 2_000}})
	step(a, ff, t0, 4, map[string]fw.NetCount{"eth1": {Rx: 500, Tx: 2_000}})
	if g := speeds(a)["Home"]; g[1] != 2_000*8 || g[0] != 500*8 {
		t.Fatalf("table reading: %v", g)
	}
	// The table goes away again: back to the kernel without a jump.
	ff.mu.Lock()
	ff.netCounts = nil
	ff.mu.Unlock()
	kernel += 3_000_000
	a.refreshNetCounts(t0.Add(5 * time.Second))
	a.sampleNetworks(t0.Add(5 * time.Second))
	if g := speeds(a)["Home"]; g[0] != 0 || g[1] != 0 {
		t.Fatalf("switching back must read as one empty second, got %v", g)
	}
}

// The layouts a person can make. The table is loaded for every network's interface and for nothing
// else; a bare port that only carries VLANs is not in it, nor is an internet connection.
func TestNetCountTableFollowsEveryLayout(t *testing.T) {
	c, _, ff := siteBox(t, "192.168.1.1/24")
	a := c.app
	list := func() []string {
		ff.mu.Lock()
		defer ff.mu.Unlock()
		return append([]string(nil), ff.netIfaces...)
	}
	now := time.Now()
	a.refreshNetCounts(now)
	if !reflect.DeepEqual(list(), []string{"eth1"}) {
		t.Fatalf("one port alone: %v", list())
	}
	// A port plus several VLANs on another port.
	addNet(t, a, "Cameras", "eth2.10", "vlan", "eth2", 10)
	addNet(t, a, "Streaming", "eth2.11", "vlan", "eth2", 11)
	addBarePort(t, a, "eth2") // carries only VLANs, has no network of its own
	// The same VLAN number on a second port is a different network.
	addNet(t, a, "Guests", "eth3.10", "vlan", "eth3", 10)
	addBarePort(t, a, "eth3")
	// A bridge and a bond are networks by their own names.
	addNet(t, a, "Lab", "br0", "bridge", "", 0)
	addNet(t, a, "Servers", "bond0", "bond", "", 0)
	a.refreshNetCounts(now.Add(time.Second))
	want := []string{"bond0", "br0", "eth1", "eth2.10", "eth2.11", "eth3.10"}
	if !reflect.DeepEqual(list(), want) {
		t.Fatalf("all layouts: got %v want %v", list(), want)
	}
	// A VLAN removed loses its counter; renaming a network changes nothing about the interfaces.
	a.Config.Exec(`DELETE FROM interfaces WHERE name='eth2.11'`)
	a.Config.Exec(`UPDATE zones SET name='Cameras 2' WHERE name='Cameras'`)
	a.refreshNetCounts(now.Add(2 * time.Second))
	want = []string{"bond0", "br0", "eth1", "eth2.10", "eth3.10"}
	if !reflect.DeepEqual(list(), want) {
		t.Fatalf("after remove and rename: got %v want %v", list(), want)
	}
}

// Two ports of one network add up; two networks never mix.
func TestNetworkOfTwoPortsAddsUp(t *testing.T) {
	c, _, ff := siteBox(t, "192.168.1.1/24")
	a := c.app
	var zid int64
	a.Config.QueryRow(`SELECT id FROM zones WHERE name='Home'`).Scan(&zid)
	a.Config.Exec(`INSERT INTO interfaces(name,kind,zone_id,ipv4_cidr) VALUES('eth5','phys',?,'')`, zid)
	addNet(t, a, "Other", "eth6", "phys", "", 0)
	t0 := time.Now()
	ff.netCounts = map[string]fw.NetCount{"eth1": {}, "eth5": {}, "eth6": {}}
	a.refreshNetCounts(t0)
	a.sampleNetworks(t0)
	step(a, ff, t0, 1, map[string]fw.NetCount{"eth1": {Tx: 1000}, "eth5": {Tx: 2000}, "eth6": {Tx: 77}})
	got := speeds(a)
	if got["Home"][1] != 3000*8 || got["Other"][1] != 77*8 {
		t.Fatalf("Home %v Other %v", got["Home"], got["Other"])
	}
}

// The Diagnostics check puts the firewall's count beside the port's own counter over the same seconds.
func TestNetCounterCheckShowsBothSideBySide(t *testing.T) {
	c, _, ff := siteBox(t, "192.168.1.1/24")
	a := c.app
	oldRaw := readCounterRaw
	t.Cleanup(func() { readCounterRaw = oldRaw })
	var mu sync.Mutex
	raw := map[string]uint64{"eth1|tx_bytes": 1_000, "eth1|rx_bytes": 1_000}
	readCounterRaw = func(dev, name string) (uint64, bool) { mu.Lock(); defer mu.Unlock(); return raw[dev+"|"+name], true }
	ff.mu.Lock()
	ff.netCounts = map[string]fw.NetCount{"eth1": {Rx: 10, Tx: 10}}
	ff.mu.Unlock()
	go func() {
		time.Sleep(300 * time.Millisecond)
		ff.mu.Lock()
		ff.netCounts["eth1"] = fw.NetCount{Rx: 10 + 125_000, Tx: 10 + 250_000}
		ff.mu.Unlock()
		mu.Lock()
		raw["eth1|tx_bytes"], raw["eth1|rx_bytes"] = 1_000+260_000, 1_000+130_000 // a few percent more on the wire
		mu.Unlock()
	}()
	rows, err := a.netCountCompare(1)
	if err != nil || len(rows) != 1 {
		t.Fatalf("%v %v", err, rows)
	}
	r := rows[0]
	if !r.Counted || r.DownTable <= 0 || r.DownPort <= r.DownTable || r.Network != "Home" {
		t.Fatalf("row: %+v", r)
	}
	ff.mu.Lock()
	ff.netCounts = nil
	ff.mu.Unlock()
	if _, err := a.netCountCompare(1); err == nil {
		t.Fatal("without the table the check says so instead of showing zeros")
	}
}
