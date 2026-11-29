package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"nopewarden/internal/auth"
	"nopewarden/internal/netcfg"
	"nopewarden/internal/netd"
	"nopewarden/internal/speedtest"
	"nopewarden/internal/threatcfg"
	"nopewarden/internal/wanmon"
)

type fakeNet struct {
	mu      sync.Mutex
	wan     map[string]wanmon.State // what the demo console shows for each internet connection
	plan    netd.Plan
	pending bool
	paused  []string
	disk    netd.DiskReport // what the demo console shows for drive health
	ups     netd.UPSStatus  // what the fake UPS reports
	upsErr  bool            // the fake UPS does not answer
	shut    []bool          // clean shutdowns asked for, with whether the UPS was told to cut its output
	tests   []string        // self-tests asked for, as "drive:kind"

	lcd        netd.LCDInfo       // the front panel display software, as the demo console shows it
	fan        netd.FanTestStatus // the fan test as the fake helper reports it
	fanErr     error
	termLive   []netd.TermInfo // sessions the fake helper says are open
	termClosed []string
	fanStarted int
	lcdFacts   netd.LCDFacts // what a Detect finds
	lcdErr     error
	lcdPlan    netd.LCDPlan // the last plan applied

	vpn      netd.VPNPlan
	vpnCalls int
	upnp     []netd.UPnPMapping
	status   netd.VPNStatus
	events   []netd.FWEvent
	hostname string
	zone     string

	updatePath string
	sysUpdates netd.SystemUpdates
	sysErr     error
	sysStarted bool
	powerCalls []string
	resets     int
	speedCalls []speedtest.Params
	speedErr   error

	powerSave    map[string]bool
	sshPlans     []netd.SSHPlan
	unbound      netd.UnboundInfo
	unboundPlans []netd.UnboundPlan
	unboundErr   error
	sshLines     []string
	haPlans      []netd.HAPlan
	ndpiPlans    []netd.NDPIPlan
	ndpiHave     bool
	threatInfo   netd.ThreatInfo
	threatPlans  []threatcfg.Plan
	threatErr    error
	threatCalls  []string
	diagUnits    []netd.DiagService
	restarted    string
	termOpened   int
	termWrote    string
	termGone     bool
	ovPlans      []netd.OverridePlan
	ovErr        error
	flowAcct     []bool
	ended        []string
	flowDump     string
	usbDisks     []netd.UsbDisk
	usbCopies    []string
	sqmPlans     []netd.SQMPlan
	mgmtPlans    []netd.MgmtPlan
	mgmtErr      error
	sqmErr       error
}

func (f *fakeNet) Diag(kind, target string) (string, error) { return kind + " " + target, nil }

func (f *fakeNet) UnboundStatus() netd.UnboundInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.unbound
}

func (f *fakeNet) UnboundApply(p netd.UnboundPlan) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.unboundPlans = append(f.unboundPlans, p)
	f.unbound.Running = p.Enabled && f.unbound.Installed
	return f.unboundErr
}

func (f *fakeNet) SSHApply(p netd.SSHPlan) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sshPlans = append(f.sshPlans, p)
	return nil
}

func (f *fakeNet) HAApply(p netd.HAPlan) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.haPlans = append(f.haPlans, p)
	return nil
}
func (f *fakeNet) NDPIApply(p netd.NDPIPlan) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ndpiPlans = append(f.ndpiPlans, p)
	return nil
}
func (f *fakeNet) MgmtApply(p netd.MgmtPlan) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mgmtPlans = append(f.mgmtPlans, p)
	return f.mgmtErr
}

func (f *fakeNet) OverrideApply(p netd.OverridePlan) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ovPlans = append(f.ovPlans, p)
	return f.ovErr
}
func (f *fakeNet) FlowAcct(on bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.flowAcct = append(f.flowAcct, on)
	return nil
}
func (f *fakeNet) SQMApply(p netd.SQMPlan) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sqmPlans = append(f.sqmPlans, p)
	if f.sqmErr != nil {
		return "", f.sqmErr
	}
	if len(p.Links) == 0 {
		return "", nil
	}
	return "cake", nil
}
func (f *fakeNet) LCDStatus() netd.LCDInfo { return f.lcd }
func (f *fakeNet) HwLoad() []string        { return nil }
func (f *fakeNet) FanTestStart() error {
	if f.fanErr != nil {
		return f.fanErr
	}
	f.fanStarted++
	f.fan.Running = true
	return nil
}
func (f *fakeNet) FanTestState() netd.FanTestStatus { return f.fan }
func (f *fakeNet) FanTestAbort() {
	f.fan.Running = false
	f.fan.Done = true
	f.fan.Stopped = "it was stopped"
}
func (f *fakeNet) LCDDetect() (netd.LCDFacts, error) {
	return f.lcdFacts, f.lcdErr
}
func (f *fakeNet) LCDInstallStart() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lcd.Installed = true
	f.lcd.Drivers = []string{"CFontz633", "hd44780"}
	return nil
}
func (f *fakeNet) LCDRemove() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lcd = netd.LCDInfo{}
	return nil
}
func (f *fakeNet) LCDApply(p netd.LCDPlan) error {
	if err := p.Check(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lcdPlan = p
	f.lcd.Running = p.Enabled
	return nil
}

func (f *fakeNet) ThreatStatus() netd.ThreatInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.threatInfo
}
func (f *fakeNet) ThreatInstallPreview() (netd.ThreatPreview, error) {
	return netd.ThreatPreview{Packages: []string{"suricata", "suricata-update"}, DownloadMB: 21, DiskMB: 88}, nil
}
func (f *fakeNet) ThreatInstallStart() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.threatCalls = append(f.threatCalls, "install")
	f.threatInfo.State = "installing"
	return f.threatErr
}
func (f *fakeNet) ThreatRemove() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.threatCalls = append(f.threatCalls, "remove")
	f.threatInfo.Installed = false
	return nil
}
func (f *fakeNet) ThreatApply(p threatcfg.Plan) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.threatPlans = append(f.threatPlans, p)
	return f.threatErr
}
func (f *fakeNet) ThreatUpdateRules() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.threatCalls = append(f.threatCalls, "update")
	return nil
}
func (f *fakeNet) ThreatRollback() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.threatCalls = append(f.threatCalls, "rollback")
	return nil
}
func (f *fakeNet) ConntrackDump() (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.flowDump, nil
}
func (f *fakeNet) ConntrackEnd(proto, src string, sport int, dst string, dport int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ended = append(f.ended, fmt.Sprintf("%s %s:%d>%s:%d", proto, src, sport, dst, dport))
	return nil
}
func (f *fakeNet) UsbList() ([]netd.UsbDisk, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.usbDisks, nil
}
func (f *fakeNet) UsbCopy(uuid, src, name string, keep int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	f.usbCopies = append(f.usbCopies, uuid+" "+name+" "+strconv.Itoa(len(b)))
	return nil
}
func (f *fakeNet) NDPIInstalled() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ndpiHave
}
func (f *fakeNet) SSHLog(since int64) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sshLines, nil
}

func (f *fakeNet) NetApply(p netd.Plan, w time.Duration) (string, time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.pending {
		return "", time.Time{}, netcfg.ErrPending
	}
	f.plan, f.pending = p, true
	return "ntok", time.Now().Add(w), nil
}
func (f *fakeNet) NetConfirm(t string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.pending || t != "ntok" {
		return http.ErrNotSupported
	}
	f.pending = false
	return nil
}
func (f *fakeNet) NetReset() error    { f.mu.Lock(); f.resets++; f.mu.Unlock(); return nil }
func (f *fakeNet) NetRollback() error { f.mu.Lock(); f.pending = false; f.mu.Unlock(); return nil }
func (f *fakeNet) NetPending() (string, time.Time, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return "ntok", time.Now().Add(time.Minute), f.pending
}
func (f *fakeNet) PauseWAN(name string, until int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.paused = append(f.paused, fmt.Sprintf("%s=%d", name, until))
	if st, ok := f.wan[name]; ok {
		st.Paused, st.PausedUntil = until > 0, until
		f.wan[name] = st
	}
	return nil
}
func (f *fakeNet) WanStatus() (map[string]wanmon.State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string]wanmon.State{}
	for k, v := range f.wan {
		out[k] = v
	}
	return out, nil
}
func (f *fakeNet) ApplyVPN(p netd.VPNPlan) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.vpn, f.vpnCalls = p, f.vpnCalls+1
	return nil
}
func (f *fakeNet) VPNSizeTest(name string) (netd.SizeReport, error) {
	return netd.SizeReport{Name: name, Before: 1500, After: 1360, Source: "measured", Passing: true}, nil
}
func (f *fakeNet) VPNStatus() (netd.VPNStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status, nil
}

func (f *fakeNet) UpdateStart(path string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updatePath = path
	return nil
}

func (f *fakeNet) SystemCheck() (netd.SystemUpdates, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sysUpdates, f.sysErr
}

func (f *fakeNet) SystemUpdateStart() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sysStarted = true
	return nil
}

func (f *fakeNet) UPnPApply(ms []netd.UPnPMapping) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.upnp = ms
	return nil
}

func (f *fakeNet) SetSystem(h, z string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hostname, f.zone = h, z
	return nil
}

func (f *fakeNet) FWEvents(since uint64, max int) ([]netd.FWEvent, uint64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []netd.FWEvent
	for _, e := range f.events {
		if e.Seq > since {
			out = append(out, e)
		}
	}
	return out, uint64(len(f.events)), nil
}

func TestNetworkFlow(t *testing.T) {
	web, dnsAddr := freeAddr(t), freeAddr(t)
	fn := &fakeNet{}
	a, err := New(Config{DataDir: t.TempDir(), WebAddr: web, DNSAddrs: []string{dnsAddr}, Net: fn})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.Auth.CreateUser("admin", "correct horse battery", "admin")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	defer func() { cancel(); <-done }()
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + web, hc: &http.Client{Jar: jar}}
	for i := 0; i < 300; i++ {
		if resp, err := c.hc.Get(c.base + "/api/health"); err == nil {
			resp.Body.Close()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	_, m, _ := c.call("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "correct horse battery"})
	c.csrf = m["csrf"].(string)
	_, m, _ = c.call("POST", "/api/auth/enrol/begin", nil)
	secret := m["secret"].(string)
	c.call("POST", "/api/auth/enrol/confirm", map[string]string{"code": auth.TOTPCodeAt(secret, time.Now())})
	step := 0
	code := func() map[string]string {
		step++
		return map[string]string{"code": auth.TOTPCodeAt(secret, time.Now().Add(time.Duration(30*step)*time.Second))}
	}

	// Bad input never reaches storage.
	if code, _, _ := c.call("PUT", "/api/net/interfaces", map[string]any{"name": "eth1; reboot", "kind": "phys", "ipv4": "192.168.1.1/24", "enabled": true}); code != 400 {
		t.Fatalf("hostile interface name: %d", code)
	}
	if code, _, _ := c.call("PUT", "/api/net/interfaces", map[string]any{"name": "eth1", "kind": "phys", "ipv4": "not-an-address", "enabled": true}); code != 400 {
		t.Fatalf("bad address: %d", code)
	}
	if code, _, body := c.call("PUT", "/api/net/interfaces", map[string]any{"name": "eth1", "kind": "phys", "ipv4": "192.168.1.1/24", "enabled": true}); code != 200 {
		t.Fatalf("lan: %d %s", code, body)
	}
	if code, _, body := c.call("PUT", "/api/net/wans", map[string]any{"name": "Fibre", "iface": "eth0", "type": "pppoe", "pppoe_user": "me@isp", "pppoe_pass": "s3cret!", "enabled": true}); code != 200 {
		t.Fatalf("pppoe: %d %s", code, body)
	}
	if code, _, body := c.call("PUT", "/api/net/wans", map[string]any{"name": "Backup", "iface": "eth2", "type": "dhcp", "priority": 2, "enabled": true}); code != 200 {
		t.Fatalf("dhcp: %d %s", code, body)
	}
	_, _, body := c.call("GET", "/api/net/wans", nil)
	if bytes.Contains(body, []byte("s3cret")) || !bytes.Contains(body, []byte(`"has_pass":true`)) {
		t.Fatalf("password leaked or missing flag: %s", body)
	}
	// Editing without re-entering the password keeps it.
	if code, _, _ := c.call("PUT", "/api/net/wans", map[string]any{"id": 1, "name": "Fibre", "iface": "eth0", "type": "pppoe", "pppoe_user": "me@isp", "enabled": true}); code != 200 {
		t.Fatalf("edit: %d", code)
	}
	_, _, body = c.call("POST", "/api/net/preview", nil)
	if !bytes.Contains(body, []byte(`"ok":true`)) || !bytes.Contains(body, []byte(`"changed":true`)) {
		t.Fatalf("preview: %s", body)
	}
	if rc, _, body := c.call("POST", "/api/net/apply", code()); rc != 200 {
		t.Fatalf("apply: %d %s", rc, body)
	}
	p := fn.plan
	if len(p.Links) != 2 || p.Links[0].Dev != "ppp-fibre" || p.Links[0].Table != 100 || p.Links[1].Table != 101 || p.Links[1].Mark != 0x101 {
		t.Fatalf("links: %+v", p.Links)
	}
	if p.Config.WANs[0].PPPoEPass != "s3cret!" {
		t.Fatal("the saved password was not passed to the helper")
	}
	if code, _, _ := c.call("POST", "/api/net/apply", code()); code != 409 {
		t.Fatalf("stacked apply: %d", code)
	}
	if code, _, body := c.call("POST", "/api/net/confirm", map[string]string{"token": "ntok"}); code != 200 {
		t.Fatalf("confirm: %d %s", code, body)
	}
	_, _, body = c.call("POST", "/api/net/preview", nil)
	if !bytes.Contains(body, []byte(`"changed":false`)) {
		t.Fatalf("still changed after confirm: %s", body)
	}
	if code, _, _ := c.call("PUT", "/api/net/mode", map[string]string{"mode": "balance"}); code != 200 {
		t.Fatal("mode")
	}
	_, _, body = c.call("POST", "/api/net/preview", nil)
	if !bytes.Contains(body, []byte(`"changed":true`)) {
		t.Fatalf("mode change not noticed: %s", body)
	}
}

func TestFirstRunSetup(t *testing.T) {
	web, dnsAddr := freeAddr(t), freeAddr(t)
	dir := t.TempDir()
	a, err := New(Config{DataDir: dir, WebAddr: web, DNSAddrs: []string{dnsAddr}})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	defer func() { cancel(); <-done }()
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + web, hc: &http.Client{Jar: jar}}
	for i := 0; i < 300; i++ {
		if resp, err := c.hc.Get(c.base + "/api/health"); err == nil {
			resp.Body.Close()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, m, _ := c.call("GET", "/api/setup", nil); m["needed"] != true {
		t.Fatal("setup not offered on a fresh box")
	}
	if st, _ := os.ReadFile(dir + "/setup-state"); strings.TrimSpace(string(st)) != "account" {
		t.Fatalf("the machine's screen is not told setup is unfinished: %q", st)
	}
	body := map[string]string{"username": "admin", "password": "short"}
	if rc, _, _ := c.call("POST", "/api/setup", body); rc != 400 {
		t.Fatalf("weak password accepted: %d", rc)
	}
	body["password"] = "correct horse battery"
	if rc, _, b := c.call("POST", "/api/setup", body); rc != 200 {
		t.Fatalf("setup: %d %s", rc, b)
	}
	if rc, _, _ := c.call("POST", "/api/setup", body); rc != 409 {
		t.Fatalf("second setup: %d", rc)
	}
	if st, _ := os.ReadFile(dir + "/setup-state"); strings.TrimSpace(string(st)) != "wizard" {
		t.Fatalf("after the account, the screen should say the wizard is open: %q", st)
	}
	if rc, _, _ := c.call("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "correct horse battery"}); rc != 200 {
		t.Fatal("cannot log in as the new admin")
	}
}

func (f *fakeNet) SpeedTest(p speedtest.Params) (speedtest.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.speedCalls = append(f.speedCalls, p)
	if f.speedErr != nil {
		return speedtest.Result{}, f.speedErr
	}
	return speedtest.Result{DownBps: 412e6, UpBps: 38e6, DelayMS: 9, JitterMS: 1, LoadedMS: 25, Grade: "A", Server: "Cloudflare TST", BytesUsed: 100e6, Seconds: 20}, nil
}
func (f *fakeNet) Power(action string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.powerCalls = append(f.powerCalls, action)
	return nil
}

// A change in the tunnel file NopeWarden writes must show as waiting to be applied on a machine
// that has tunnels, and must not touch one that has none.
func TestFingerprintNoticesTunnelFileVersion(t *testing.T) {
	plain := &netd.Plan{}
	if a, b := fingerprint(plain), fingerprint(&netd.Plan{}); a != b {
		t.Fatal("a plan without tunnels must be stable")
	}
	with := &netd.Plan{}
	with.Config.Tunnels = append(with.Config.Tunnels, netcfg.Tunnel{Name: "tun0", Enabled: true})
	q := *with
	q.Seconds = 0
	b, _ := json.Marshal(q)
	h := sha256.Sum256(b)
	if hex.EncodeToString(h[:]) == fingerprint(with) {
		t.Fatal("the tunnel file version is not part of the fingerprint")
	}
}

func (f *fakeNet) DiagServices() []netd.DiagService {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.diagUnits
}
func (f *fakeNet) DiagLog(unit string, lines int) (string, error) {
	if unit == "bogus" {
		return "", errors.New("that service cannot be shown")
	}
	return "2026-11-01 log of " + unit, nil
}
func (f *fakeNet) DiagRestart(unit string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.restarted = unit
	return nil
}
func (f *fakeNet) DiagBundle() (string, error) { return "machine info password=hunter2", nil }
func (f *fakeNet) DiskHealth() netd.DiskReport {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.disk
}
func (f *fakeNet) DiskToolInstall() error { return nil }
func (f *fakeNet) UPSStatus(u netd.UPSSetup) netd.UPSStatus {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.upsErr {
		return netd.UPSStatus{Tool: true, Charge: -1, Runtime: -1, Load: -1, Error: "Connection failure"}
	}
	return f.ups
}
func (f *fakeNet) UPSSetupApply(u netd.UPSSetup) error { return nil }
func (f *fakeNet) UPSShutdown(cut bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.shut = append(f.shut, cut)
	return nil
}
func (f *fakeNet) DiskSelfTest(name, kind string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tests = append(f.tests, name+":"+kind)
	return nil
}
func (f *fakeNet) TermOpen(rows, cols int) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.termOpened++
	id := "t" + strconv.Itoa(f.termOpened)
	f.termLive = append(f.termLive, netd.TermInfo{ID: id, Started: time.Now().Unix()})
	return id, nil
}
func (f *fakeNet) TermRead(id string, since int, wait time.Duration) ([]byte, int, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return []byte("hello"), since + 5, f.termGone, nil
}
func (f *fakeNet) TermWrite(id string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.termWrote = string(data)
	return nil
}
func (f *fakeNet) TermResize(id string, rows, cols int) error { return nil }
func (f *fakeNet) TermList() []netd.TermInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []netd.TermInfo{}
	for _, t := range f.termLive {
		out = append(out, t)
	}
	return out
}
func (f *fakeNet) TermClose(id string) (netd.TermSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	kept := f.termLive[:0]
	found := false
	for _, t := range f.termLive {
		if t.ID != id {
			kept = append(kept, t)
		} else {
			found = true
		}
	}
	f.termLive = kept
	if !found {
		return netd.TermSummary{}, errors.New("that terminal is not open")
	}
	f.termClosed = append(f.termClosed, id)
	return netd.TermSummary{Seconds: 7}, nil
}

func TestPausingAnInternetConnection(t *testing.T) {
	c, fn, _ := siteBox(t, "192.168.1.1/24")
	id := wanIDByName(t, c, "Fibre")
	fn.mu.Lock()
	fn.wan = map[string]wanmon.State{"Fibre": {Up: true, Checked: true, Health: "working"}}
	fn.mu.Unlock()

	rc, m, raw := c.call("GET", fmt.Sprintf("/api/internet/pause-check?ids=%d", id), nil)
	if rc != 200 || m["cuts_all"] != true {
		t.Fatalf("pausing the only working connection must warn that the internet stops: %d %s", rc, raw)
	}
	if rc, _, _ := c.call("POST", "/api/internet/pause", map[string]any{"ids": []int64{id}, "minutes": 0}); rc != 400 {
		t.Fatalf("a pause with no time was accepted: %d", rc)
	}
	if rc, _, _ := c.call("POST", "/api/internet/pause", map[string]any{"ids": []int64{9999}, "minutes": 30}); rc != 400 {
		t.Fatalf("a connection that does not exist was accepted: %d", rc)
	}
	rc, _, raw = c.call("POST", "/api/internet/pause", map[string]any{"ids": []int64{id}, "minutes": 30})
	if rc != 200 {
		t.Fatalf("pause: %d %s", rc, raw)
	}
	if len(fn.paused) != 1 || !strings.HasPrefix(fn.paused[0], "Fibre=") || strings.HasSuffix(fn.paused[0], "=0") {
		t.Fatalf("the helper was told: %v", fn.paused)
	}
	if rc, _, _ := c.call("POST", "/api/internet/pause", map[string]any{"all": true, "minutes": -1}); rc != 200 {
		t.Fatal("pause all until resumed failed")
	}
	if rc, _, _ := c.call("POST", "/api/internet/resume", map[string]any{"all": true}); rc != 200 {
		t.Fatal("resume failed")
	}
	if last := fn.paused[len(fn.paused)-1]; last != "Fibre=0" {
		t.Fatalf("resume told the helper %q", last)
	}
	_, ev, _ := c.call("GET", "/api/logs?kind=event&limit=20", nil)
	text := fmt.Sprint(ev)
	if !strings.Contains(text, "Internet paused") || !strings.Contains(text, "Internet resumed") {
		t.Fatalf("pause and resume are not in Admin activity: %s", text)
	}
}
