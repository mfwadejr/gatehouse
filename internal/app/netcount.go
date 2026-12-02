package app

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"nopewarden/internal/fw"
)

// Each network's own traffic, counted exactly by the firewall (see internal/fw/netcount.go). The
// counting table is kept in step with the networks here, and read every second. Where it is not loaded
// or cannot be read, the kernel's interface counters are used instead, as before.

const (
	netCountFresh = 5 * time.Second  // a reading older than this is not trusted
	netCountRetry = 30 * time.Second // how often to try loading the table again after a failure
)

type netCountState struct {
	mu    sync.Mutex
	set   string // the interfaces the table was last loaded for, joined
	tried time.Time
	cur   map[string]fw.NetCount
	at    time.Time
	src   map[string]string // per network: where its speed came from last time ("table" or "kernel")
}

// netCountIfaces are the interfaces of the networks that are not internet connections.
func (a *App) netCountIfaces() []string {
	skip := map[string]bool{}
	for _, dev := range a.wanDevices() {
		skip[dev] = true
	}
	var out []string
	for iface := range a.zoneByIface() {
		if !skip[iface] && iface != "" {
			out = append(out, iface)
		}
	}
	sort.Strings(out)
	return out
}

// refreshNetCounts loads the counting table when the networks changed, and reads it.
func (a *App) refreshNetCounts(now time.Time) {
	if a.FW == nil {
		return
	}
	want := a.netCountIfaces()
	key := strings.Join(want, "\n")
	st := &a.ncount
	st.mu.Lock()
	reload := key != st.set || (st.cur == nil && now.Sub(st.tried) > netCountRetry)
	if reload {
		st.tried = now
	}
	st.mu.Unlock()
	if reload {
		if err := a.FW.SetNetCounters(want); err == nil {
			st.mu.Lock()
			st.set = key
			st.mu.Unlock()
		}
	}
	cur, err := a.FW.NetCounters()
	st.mu.Lock()
	defer st.mu.Unlock()
	if err != nil || len(want) == 0 {
		st.cur = nil
		return
	}
	st.cur, st.at = cur, now
}

// netCounter is one counter of a network's interface: from the counting table when it is there and
// recent, otherwise from the kernel. The second value says which it was.
func (a *App) netCounter(dev, name string) (uint64, bool, bool) {
	st := &a.ncount
	st.mu.Lock()
	cur, at := st.cur, st.at
	st.mu.Unlock()
	if c, ok := cur[dev]; ok && time.Since(at) < netCountFresh {
		if name == "rx_bytes" {
			return c.Rx, true, true
		}
		if name == "tx_bytes" {
			return c.Tx, true, true
		}
	}
	n, ok := readCounter(dev, name)
	return n, ok, false
}

// netCountCheck is a side by side reading for the Diagnostics check: what the table counted and what
// the kernel's own counters counted over the same few seconds.
type netCountRow struct {
	Network   string  `json:"network"`
	Ports     string  `json:"ports"`
	DownTable float64 `json:"down_table"` // bits per second
	UpTable   float64 `json:"up_table"`
	DownPort  float64 `json:"down_port"`
	UpPort    float64 `json:"up_port"`
	Counted   bool    `json:"counted"` // false when the table has no reading for it
}

func (a *App) netCountCompare(secs int) ([]netCountRow, error) {
	if a.FW == nil {
		return nil, fmt.Errorf("the firewall helper is not available on this machine")
	}
	zones := a.zoneByIface()
	ports := map[string][]string{}
	skip := map[string]bool{}
	for _, dev := range a.wanDevices() {
		skip[dev] = true
	}
	for iface, zone := range zones {
		if !skip[iface] {
			ports[zone] = append(ports[zone], iface)
		}
	}
	read := func() (map[string]fw.NetCount, map[string][2]uint64, error) {
		t, err := a.FW.NetCounters()
		if err != nil {
			return nil, nil, fmt.Errorf("the network counters are not loaded yet; try again in a few seconds")
		}
		raw := map[string][2]uint64{}
		for _, ps := range ports {
			for _, p := range ps {
				rx, ok1 := readCounterRaw(p, "rx_bytes")
				tx, ok2 := readCounterRaw(p, "tx_bytes")
				if ok1 && ok2 {
					raw[p] = [2]uint64{rx, tx}
				}
			}
		}
		return t, raw, nil
	}
	t0, r0, err := read()
	if err != nil {
		return nil, err
	}
	start := time.Now()
	time.Sleep(time.Duration(secs) * time.Second)
	t1, r1, err := read()
	if err != nil {
		return nil, err
	}
	dt := time.Since(start).Seconds()
	var out []netCountRow
	for zone, ps := range ports {
		sort.Strings(ps)
		row := netCountRow{Network: zone, Ports: strings.Join(ps, ", ")}
		var tr, tt, pr, pt float64
		okAll := true
		for _, p := range ps {
			a0, ok0 := t0[p]
			a1, ok1 := t1[p]
			if !ok0 || !ok1 || a1.Rx < a0.Rx || a1.Tx < a0.Tx {
				okAll = false
			} else {
				tr += float64(a1.Rx - a0.Rx)
				tt += float64(a1.Tx - a0.Tx)
			}
			if b0, ok := r0[p]; ok {
				if b1, ok := r1[p]; ok && b1[0] >= b0[0] && b1[1] >= b0[1] {
					pr += float64(b1[0] - b0[0])
					pt += float64(b1[1] - b0[1])
				}
			}
		}
		row.Counted = okAll
		// A port's received bytes are what its devices sent, so "down" (what devices received) is what it sent.
		row.DownTable, row.UpTable = tt*8/dt, tr*8/dt
		row.DownPort, row.UpPort = pt*8/dt, pr*8/dt
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Network < out[j].Network })
	return out, nil
}
