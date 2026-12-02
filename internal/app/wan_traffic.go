package app

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"nopewarden/internal/api"
	"nopewarden/internal/netcfg"
)

// Throughput of each internet connection, sampled from the kernel's interface counters.

const (
	trafficEvery   = time.Second
	trafficSamples = 900 // fifteen minutes
)

type trafficSeries struct {
	Dev    string    `json:"dev"`
	Rx     []float64 `json:"rx"` // bits per second, oldest first
	Tx     []float64 `json:"tx"`
	lastRx uint64
	lastTx uint64
	lastAt time.Time
}

type wanTraffic struct {
	mu     sync.Mutex
	series map[string]*trafficSeries
	seq    uint64 // samples taken so far; lets a caller ask for only what is new
}

// readCounter reads one kernel interface counter. A variable so a test can supply the numbers.
var readCounter = readCounterOwn

// vlanChildren lists the VLAN sub-interfaces that ride on each port, from the kernel's VLAN table.
// A variable so a test can supply it.
var vlanChildren = vlanChildrenReal

// readCounterRaw is the plain kernel counter; a variable so a test can supply the numbers.
var readCounterRaw = readCounterReal

func vlanChildrenReal() map[string][]string {
	// The kernel's own table (/proc/net/vlan/config) can be read by root only, and NopeWarden's
	// console does not run as root, so the list is built from /sys/class/net, which anyone may read:
	// a VLAN sub-interface says DEVTYPE=vlan in its uevent and has a lower_<port> link to its port.
	if out := vlanChildrenSys("/sys/class/net"); len(out) > 0 {
		return out
	}
	b, err := os.ReadFile("/proc/net/vlan/config")
	if err != nil {
		return nil
	}
	return parseVlanConfig(string(b))
}

// vlanChildrenSys lists each port's VLAN sub-interfaces from a sysfs net directory.
func vlanChildrenSys(root string) map[string][]string {
	ents, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	out := map[string][]string{}
	for _, e := range ents {
		dir := filepath.Join(root, e.Name())
		ue, err := os.ReadFile(filepath.Join(dir, "uevent"))
		if err != nil || !strings.Contains(string(ue), "DEVTYPE=vlan") {
			continue
		}
		subs, _ := os.ReadDir(dir)
		for _, f := range subs {
			if parent, ok := strings.CutPrefix(f.Name(), "lower_"); ok && parent != "" {
				out[parent] = append(out[parent], e.Name())
			}
		}
	}
	return out
}

// parseVlanConfig reads lines like "enp2s0.3 | 3 | enp2s0" into parent -> sub-interfaces.
func parseVlanConfig(text string) map[string][]string {
	out := map[string][]string{}
	for _, ln := range strings.Split(text, "\n") {
		f := strings.Split(ln, "|")
		if len(f) != 3 {
			continue
		}
		child, parent := strings.TrimSpace(f[0]), strings.TrimSpace(f[2])
		if child == "" || parent == "" || child == "Name-Type" || strings.HasPrefix(child, "VLAN Dev") {
			continue
		}
		out[parent] = append(out[parent], child)
	}
	return out
}

// readCounterOwn is a port's own counter: the kernel's count for a physical port includes every
// tagged frame of the VLANs riding on it, so those are taken off, leaving only what the port's own
// (untagged) network carried. A VLAN network's sub-interface already counts only itself.
func readCounterOwn(dev, name string) (uint64, bool) {
	n, ok := readCounterRaw(dev, name)
	if !ok {
		return 0, false
	}
	for _, c := range vlanChildren()[dev] {
		if m, good := readCounterRaw(c, name); good {
			if m >= n {
				return 0, true
			}
			n -= m
		}
	}
	return n, true
}

func readCounterReal(dev, name string) (uint64, bool) {
	b, err := os.ReadFile(filepath.Join("/sys/class/net", dev, "statistics", name))
	if err != nil {
		return 0, false
	}
	n, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
	return n, err == nil
}

func push(s []float64, v float64) []float64 {
	if len(s) >= trafficSamples {
		s = s[1:]
	}
	return append(s, v)
}

// sample records one reading for every connection. A counter that went backwards (the device
// was recreated) records a gap of zero instead of a spike.
func (t *wanTraffic) sample(devs map[string]string, now time.Time, read func(dev, name string) (uint64, bool)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.seq++
	if t.series == nil {
		t.series = map[string]*trafficSeries{}
	}
	for name := range t.series {
		if _, ok := devs[name]; !ok {
			delete(t.series, name)
		}
	}
	for name, dev := range devs {
		s := t.series[name]
		if s == nil || s.Dev != dev {
			s = &trafficSeries{Dev: dev}
			t.series[name] = s
		}
		rx, ok1 := read(dev, "rx_bytes")
		tx, ok2 := read(dev, "tx_bytes")
		if !ok1 || !ok2 {
			s.Rx, s.Tx, s.lastAt = push(s.Rx, 0), push(s.Tx, 0), time.Time{}
			continue
		}
		var r, x float64
		if !s.lastAt.IsZero() && rx >= s.lastRx && tx >= s.lastTx {
			if dt := now.Sub(s.lastAt).Seconds(); dt > 0 {
				r, x = float64(rx-s.lastRx)*8/dt, float64(tx-s.lastTx)*8/dt
			}
		}
		s.Rx, s.Tx = push(s.Rx, r), push(s.Tx, x)
		s.lastRx, s.lastTx, s.lastAt = rx, tx, now
	}
}

func (t *wanTraffic) snapshot() map[string]trafficSeries { l, _ := t.tail(0); return l }

// tail returns the newest n samples of each connection (all of them when n is 0) and the running
// sample count, so a console that already holds the older ones asks for only a few.
func (t *wanTraffic) tail(n int) (map[string]trafficSeries, uint64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	cut := func(v []float64) []float64 {
		if n > 0 && len(v) > n {
			v = v[len(v)-n:]
		}
		return append([]float64{}, v...)
	}
	out := map[string]trafficSeries{}
	for name, s := range t.series {
		out[name] = trafficSeries{Dev: s.Dev, Rx: cut(s.Rx), Tx: cut(s.Tx)}
	}
	return out, t.seq
}

func (a *App) wanDevices() map[string]string {
	wans, err := a.listWans(a.Config)
	if err != nil {
		return nil
	}
	out := map[string]string{}
	for _, w := range wans {
		if !w.Enabled {
			continue
		}
		out[w.Name] = netcfg.WanDevice(netcfg.WAN{Name: w.Name, Iface: w.Iface, Type: w.Type, VLAN: w.VLAN})
	}
	return out
}

func (a *App) collectTraffic(ctx context.Context) {
	t := time.NewTicker(trafficEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			a.traffic.sample(a.wanDevices(), now, readCounter)
			a.refreshNetCounts(now)
			a.sampleNetworks(now)
			if c := a.mgmtCfg(); c.Iface != "" {
				a.mgmtTraffic.sample(map[string]string{"mgmt": c.Iface}, now, readCounter)
			}
			a.vpnTraffic.sample(a.vpnDevices(), now, readCounter)
		}
	}
}

// sampleNetworks records the speed of each network (all its ports added together), once a second.
func (a *App) sampleNetworks(now time.Time) {
	ports := map[string][]string{}
	for iface, zone := range a.zoneByIface() {
		ports[zone] = append(ports[zone], iface)
	}
	devs := map[string]string{}
	for zone := range ports {
		devs[zone] = zone
	}
	a.netTraffic.sample(devs, now, func(zone, name string) (uint64, bool) {
		var sum uint64
		ok, table, kernel := false, 0, 0
		for _, p := range ports[zone] {
			if n, good, fromTable := a.netCounter(p, name); good {
				sum, ok = sum+n, true
				if fromTable {
					table++
				} else {
					kernel++
				}
			}
		}
		// The table's counts and the kernel's start from different numbers. When a network switches
		// from one to the other, take one empty reading instead of a jump.
		src := "kernel"
		if table > 0 && kernel == 0 {
			src = "table"
		}
		st := &a.ncount
		st.mu.Lock()
		if st.src == nil {
			st.src = map[string]string{}
		}
		prev := st.src[zone+"|"+name]
		st.src[zone+"|"+name] = src
		st.mu.Unlock()
		if prev != "" && prev != src {
			return 0, false
		}
		return sum, ok
	})
}

// latest is the newest reading of each series: bits per second received and sent on the ports.
func (t *wanTraffic) latest() map[string][2]float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := map[string][2]float64{}
	for name, s := range t.series {
		if n := len(s.Rx); n > 0 {
			out[name] = [2]float64{s.Rx[n-1], s.Tx[n-1]}
		}
	}
	return out
}

// vpnDevices maps each VPN's id (as text) to its network device, for the tunnels that are switched on.
func (a *App) vpnDevices() map[string]string {
	out := map[string]string{}
	for _, v := range a.vpnSnapshot().Views {
		if v.Enabled && v.Dev != "" {
			out[strconv.FormatInt(v.ID, 10)] = v.Dev
		}
	}
	return out
}

func (a *App) registerTrafficRoutes() {
	// A few seconds of each network's speed counted two ways, side by side, for the Diagnostics check.
	a.API.Handle("GET /api/diag/netcounters", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		secs, _ := strconv.Atoi(r.URL.Query().Get("seconds"))
		if secs < 2 {
			secs = 5
		}
		if secs > 15 {
			secs = 15
		}
		rows, err := a.netCountCompare(secs)
		if err != nil {
			api.Error(w, 409, err.Error())
			return
		}
		api.JSON(w, 200, map[string]any{"seconds": secs, "networks": rows})
	})
	// What each VPN is carrying right now. A client tunnel's received bytes are what you downloaded; a
	// server tunnel's received bytes are what the connected devices sent, so the names swap there.
	// The last fifteen minutes, once a second, for each VPN (kind=vpn) or each network (kind=net), so
	// their pages can draw the same graphs as the internet connections. rx and tx are from the port or
	// tunnel's side; a client VPN's rx is download, a network's rx is what its devices sent.
	a.API.Handle("GET /api/traffic/live", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		src := &a.netTraffic
		if r.URL.Query().Get("kind") == "vpn" {
			src = &a.vpnTraffic
		}
		links, seq := src.tail(0)
		out := map[string]map[string][]float64{}
		for id, v := range links {
			d, u := v.Tx, v.Rx // networks: down is what the devices received
			if r.URL.Query().Get("kind") == "vpn" {
				d, u = v.Rx, v.Tx
			}
			out[id] = map[string][]float64{"down": d, "up": u}
		}
		if r.URL.Query().Get("kind") == "vpn" {
			for _, vv := range a.vpnSnapshot().Views {
				if vv.Role == "server" {
					if x, ok := out[strconv.FormatInt(vv.ID, 10)]; ok {
						x["down"], x["up"] = x["up"], x["down"]
					}
				}
			}
		}
		api.JSON(w, 200, map[string]any{"interval": int(trafficEvery / time.Second), "seq": seq, "series": out})
	})
	a.API.Handle("GET /api/vpn/speed", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		role := map[string]string{}
		for _, v := range a.vpnSnapshot().Views {
			role[strconv.FormatInt(v.ID, 10)] = v.Role
		}
		out := map[string]map[string]float64{}
		for id, v := range a.vpnTraffic.latest() {
			d, u := v[0], v[1]
			if role[id] == "server" {
				d, u = u, d
			}
			out[id] = map[string]float64{"down": d, "up": u}
		}
		api.JSON(w, 200, map[string]any{"vpns": out})
	})
	a.API.Handle("GET /api/net/zone-speed", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		// A port's received bytes are what the devices on it sent, so the names swap here.
		out := map[string]map[string]float64{}
		for zone, v := range a.netTraffic.latest() {
			out[zone] = map[string]float64{"down": v[1], "up": v[0]}
		}
		api.JSON(w, 200, map[string]any{"zones": out})
	})
	a.registerViaRoutes()
	a.API.Handle("GET /api/net/throughput", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		n, _ := strconv.Atoi(r.URL.Query().Get("tail"))
		links, seq := a.traffic.tail(n)
		api.JSON(w, 200, map[string]any{"interval": int(trafficEvery / time.Second), "seq": seq, "links": links})
	})
}
