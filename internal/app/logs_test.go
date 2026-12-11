package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	dnssrv "nopewarden/internal/dns"
	"nopewarden/internal/netd"
)

func TestFWReason(t *testing.T) {
	cases := []struct{ verdict, tag, from, to, want string }{
		{"allow", "internet:Home", "Home", "Internet", `"Home" network is allowed to use the internet`},
		{"drop", "rule:Guests:Home:No guests", "Guests", "Home", `Blocked by your rule "No guests" (Guests to Home)`},
		{"allow", "rule:Home:Internet:Games", "Home", "Internet", `Allowed by your rule "Games"`},
		{"drop", "default:fwd", "Guests", "Home", `no rule allows "Guests" to reach "Home"`},
		{"drop", "default:in", "Internet", "Router", `connect to the router itself`},
		{"drop", "killswitch:Mullvad", "Kids", "Internet", `kill switch for VPN "Mullvad"`},
	}
	for _, c := range cases {
		if got := fwReason(c.verdict, c.tag, c.from, c.to); !strings.Contains(got, c.want) {
			t.Errorf("%s: %q does not contain %q", c.tag, got, c.want)
		}
	}
}

func TestNetdParsesKernelLog(t *testing.T) {
	rec := "4,1234,56789,-;gh|drop|rule:Guests:Home:No guests IN=br1 OUT=br0 MAC=aa SRC=192.168.20.5 DST=192.168.1.10 LEN=60 TOS=0x00 PROTO=TCP SPT=51000 DPT=445 WINDOW=64240"
	ev, ok := netd.ParseKmsg(rec, time.Unix(1000, 0))
	if !ok || ev.Verdict != "drop" || ev.Tag != "rule:Guests:Home:No guests" || ev.Src != "192.168.20.5" || ev.DPort != 445 || ev.Proto != "tcp" || ev.In != "br1" {
		t.Fatalf("parsed: %+v %v", ev, ok)
	}
	if _, ok := netd.ParseKmsg("6,1,2,-;usb 1-1: new device", time.Now()); ok {
		t.Fatal("unrelated kernel line accepted")
	}
}

func TestUnifiedLog(t *testing.T) {
	web, dnsAddr := freeAddr(t), freeAddr(t)
	fn := &fakeNet{}
	a, err := New(Config{DataDir: t.TempDir(), WebAddr: web, DNSAddrs: []string{dnsAddr}, Net: fn, FW: &fakeFW{}})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	now := time.Now().Unix()
	a.storeFW([]netd.FWEvent{
		{TS: now - 5, Verdict: "drop", Tag: "default:fwd", In: "br1", Out: "br0", Src: "192.168.20.5", Dst: "192.168.1.10", Proto: "tcp", DPort: 445},
		{TS: now - 3, Verdict: "allow", Tag: "internet:Home", In: "br0", Out: "eth0", Src: "192.168.1.20", Dst: "142.250.80.46", Proto: "tcp", DPort: 443},
	})
	a.Logs.Exec(`INSERT INTO events(ts,area,severity,actor,title,detail) VALUES(?,?,?,?,?,?)`, now-1, "vpn", "warning", "system", "VPN Mullvad is down", "No answer")
	res := func(query string) []LogItem {
		t.Helper()
		var out struct{ Items []LogItem }
		rr := newRec()
		a.logSearch(rr, newReq(query), nil)
		decode(t, rr, &out)
		return out.Items
	}
	if got := res("/api/logs?q=445"); len(got) != 1 || got[0].Verdict != "blocked" || !strings.Contains(got[0].Why, "no rule allows") {
		t.Fatalf("port search: %+v", got)
	}
	if got := res("/api/logs?verdict=allowed&kind=firewall"); len(got) != 1 || got[0].What != "TCP to 142.250.80.46:443" {
		t.Fatalf("allowed: %+v", got)
	}
	if got := res("/api/logs?q=mullvad"); len(got) != 1 || got[0].Kind != "event" {
		t.Fatalf("event search: %+v", got)
	}
	if got := res("/api/logs"); len(got) != 3 || got[0].Kind != "event" {
		t.Fatalf("merged order: %+v", got)
	}
}

func newRec() *httptest.ResponseRecorder { return httptest.NewRecorder() }
func newReq(u string) *http.Request      { return httptest.NewRequest("GET", u, nil) }
func decode(t *testing.T, r *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(r.Body.Bytes(), v); err != nil {
		t.Fatalf("%v: %s", err, r.Body.String())
	}
}

// A DNS lookup shows the network that asked and the connection it left through, like the other rows.
func TestDNSRowsShowNetworkAndConnection(t *testing.T) {
	web, dnsAddr := freeAddr(t), freeAddr(t)
	a, err := New(Config{DataDir: t.TempDir(), WebAddr: web, DNSAddrs: []string{dnsAddr}, Net: &fakeNet{}, FW: &fakeFW{}})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	addVLAN(t, a, "eth1.20", "Cameras", 20, "eth1", true)
	if _, err := a.Config.Exec(`INSERT INTO wan_links(name,iface,type,enabled,priority) VALUES('T-Mobile','eth0','dhcp',1,1)`); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	defer close(stop)
	go a.QLog.Run(stop)
	now := time.Now().Unix()
	a.QLog.Add(dnssrv.LogEntry{TS: now - 2, Client: "192.168.20.107", QName: "play.hulu.com", QType: "A", Result: "forwarded", Upstream: "Cloudflare", Via: "eth0"})
	a.QLog.Add(dnssrv.LogEntry{TS: now - 1, Client: "192.168.20.107", QName: "cached.example.org", QType: "A", Result: "cached"})
	a.QLog.Add(dnssrv.LogEntry{TS: now, Client: "127.0.0.1", QName: dnssrv.HealthName, QType: "A", Result: "cached"})
	var items []LogItem
	for i := 0; i < 50 && len(items) < 2; i++ {
		var out struct{ Items []LogItem }
		rr := newRec()
		a.logSearch(rr, newReq("/api/logs?kind=dns"), nil)
		decode(t, rr, &out)
		if items = out.Items; len(items) < 2 {
			time.Sleep(100 * time.Millisecond)
		}
	}
	if len(items) != 2 {
		t.Fatalf("rows: %+v", items)
	}
	// NopeWarden's own health check is hidden unless asked for.
	time.Sleep(700 * time.Millisecond)
	var own struct{ Items []LogItem }
	rr := newRec()
	a.logSearch(rr, newReq("/api/logs?kind=dns&own=1"), nil)
	decode(t, rr, &own)
	if len(own.Items) != 3 {
		t.Fatalf("with own=1 want 3 rows, got %d", len(own.Items))
	}
	rr = newRec()
	a.logSearch(rr, newReq("/api/logs?kind=dns"), nil)
	var def struct{ Items []LogItem }
	decode(t, rr, &def)
	if len(def.Items) != 2 {
		t.Fatalf("by default want 2 rows (health check hidden), got %d", len(def.Items))
	}
	cached, fwd := items[0], items[1]
	if fwd.Via != "T-Mobile" || fwd.ViaKind != "wan" || fwd.FromZone != "Cameras" || fwd.ToZone != "Internet" {
		t.Fatalf("forwarded lookup: %+v", fwd)
	}
	if cached.Via != "" || cached.FromZone != "Cameras" || cached.ToZone != "NopeWarden" {
		t.Fatalf("cached lookup: %+v", cached)
	}
}

// An empty search can be widened to the next standard range that has matches, and only to one that has.
func TestLogWiderOffersTheNextRangeWithMatches(t *testing.T) {
	web, dnsAddr := freeAddr(t), freeAddr(t)
	a, err := New(Config{DataDir: t.TempDir(), WebAddr: web, DNSAddrs: []string{dnsAddr}, Net: &fakeNet{}, FW: &fakeFW{}})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	now := time.Now().Unix()
	ins := func(ago time.Duration, title string) {
		a.Logs.Exec(`INSERT INTO events(ts,area,severity,actor,title,detail) VALUES(?,?,?,?,?,?)`, now-int64(ago/time.Second), "system", "warning", "system", title, "")
	}
	ins(3*time.Hour, "Fan 2 has failed")
	ins(3*24*time.Hour, "Zebra rule created")
	ins(10*24*time.Hour, "Old backup finished")
	wider := func(q string) int {
		t.Helper()
		var out struct{ Hours int }
		rr := newRec()
		a.logWider(rr, newReq("/api/logs/wider?"+q), nil)
		decode(t, rr, &out)
		return out.Hours
	}
	if h := wider("hours=1&kind=event&q=fan"); h != 24 {
		t.Fatalf("fan is 3 hours old: %d", h)
	}
	if h := wider("hours=1&kind=event&q=zebra"); h != 168 {
		t.Fatalf("zebra is 3 days old, so 24 h has nothing and 7 d does: %d", h)
	}
	if h := wider("hours=1&kind=event&q=backup"); h != 720 {
		t.Fatalf("%d", h)
	}
	if h := wider("hours=1&kind=event&q=nothingatall"); h != 0 {
		t.Fatalf("nothing matches in any range: %d", h)
	}
	if h := wider("hours=720&kind=event&q=fan"); h != 0 {
		t.Fatalf("already the widest range: %d", h)
	}
	if h := wider("from=1&to=2&q=fan"); h != 0 {
		t.Fatalf("a custom period is not widened: %d", h)
	}
}
