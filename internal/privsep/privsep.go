// Package privsep carries requests from the unprivileged daemon to the root helper ("netd").
// The helper accepts a short list of operations, validates every argument, and checks the
// caller's identity from the kernel on each connection.
package privsep

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"syscall"
	"time"

	"nopewarden/internal/fw"
	"nopewarden/internal/netcfg"
	"nopewarden/internal/netd"
	"nopewarden/internal/speedtest"
	"nopewarden/internal/threatcfg"
	"nopewarden/internal/wanmon"
)

// NetController is the network side of the helper; *netd.Service implements it.
type NetController interface {
	Apply(p netd.Plan, window time.Duration) (string, time.Time, error)
	Confirm(token string) error
	Rollback() error
	Pending() (string, time.Time, bool)
	Status() map[string]wanmon.State
	PauseWAN(name string, until int64) error
	ApplyVPN(p netd.VPNPlan) error
	ResetNetwork() error
	VPNStatus() netd.VPNStatus
	VPNSizeTest(name string) (netd.SizeReport, error)
	FWEvents(since uint64, max int) ([]netd.FWEvent, uint64)
	SetSystem(hostname, zone string) error
	UPnPApply(ms []netd.UPnPMapping) error
	UpdateStart(path string) error
	SystemCheck() (netd.SystemUpdates, error)
	SystemUpdateStart() error
	Power(action string) error
	SpeedTest(ctx context.Context, p speedtest.Params) (speedtest.Result, error)
	Diag(kind, target string) (string, error)
	SSHApply(p netd.SSHPlan) error
	UnboundStatus() netd.UnboundInfo
	UnboundApply(p netd.UnboundPlan) error
	SSHLog(since int64) ([]string, error)
	HAApply(p netd.HAPlan) error
	MgmtApply(p netd.MgmtPlan) error
	NDPIApply(p netd.NDPIPlan) error
	NDPIInstalled() bool
	OverrideApply(p netd.OverridePlan) error
	FlowAcct(on bool) error
	ConntrackDump() (string, error)
	ConntrackEnd(proto, src string, sport int, dst string, dport int) error
	UsbList() ([]netd.UsbDisk, error)
	UsbCopy(uuid, src, name string, keep int) error
	SQMApply(p netd.SQMPlan) (string, error)
	ThreatStatus() netd.ThreatInfo
	ThreatInstallPreview() (netd.ThreatPreview, error)
	ThreatInstallStart() error
	ThreatRemove() error
	ThreatApply(p threatcfg.Plan) error
	ThreatUpdateRules() error
	ThreatRollback() error
	LCDStatus() netd.LCDInfo
	HwLoad() []string
	FanTestStart() error
	FanTestState() netd.FanTestStatus
	FanTestAbort()
	LCDDetect() (netd.LCDFacts, error)
	LCDInstallStart() error
	LCDRemove() error
	LCDApply(p netd.LCDPlan) error
	DiagServices() []netd.DiagService
	DiagLog(unit string, lines int) (string, error)
	DiagRestart(unit string) error
	DiagBundle() (string, error)
	DiskHealth() netd.DiskReport
	DiskToolInstall() error
	DiskSelfTest(name, kind string) error
	UPSStatus(u netd.UPSSetup) netd.UPSStatus
	UPSSetupApply(u netd.UPSSetup) error
	UPSShutdown(cut bool) error
	TermOpen(rows, cols int) (string, error)
	TermRead(id string, since int, wait time.Duration) ([]byte, int, bool, error)
	TermWrite(id string, data []byte) error
	TermResize(id string, rows, cols int) error
	TermClose(id string) (netd.TermSummary, error)
	TermList() []netd.TermInfo
}

const maxRequest = 16 << 20

type request struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type response struct {
	Error  string          `json:"error,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
}

type applyParams struct {
	Script  string `json:"script"`
	Seconds int    `json:"seconds"`
	Author  string `json:"author"`
}

type tokenParams struct {
	Token string `json:"token"`
}

type applyResult struct {
	Token    string `json:"token"`
	Deadline int64  `json:"deadline"`
}

type pendingResult struct {
	OK       bool   `json:"ok"`
	Token    string `json:"token"`
	Deadline int64  `json:"deadline"`
}

// Server is the root side.
type Server struct {
	FW  fw.Controller
	Net NetController
	// AllowUID lists the user ids that may call; root is always allowed.
	AllowUID []uint32
	// MinWindow and MaxWindow bound the confirmation window a caller may ask for.
	MinWindow, MaxWindow time.Duration
}

func (s *Server) allowed(uid uint32) bool {
	if uid == 0 {
		return true
	}
	for _, u := range s.AllowUID {
		if u == uid {
			return true
		}
	}
	return false
}

// Listen creates the socket with tight permissions.
func Listen(path string, gid int) (net.Listener, error) {
	os.Remove(path)
	old := syscall.Umask(0o117)
	l, err := net.Listen("unix", path)
	syscall.Umask(old)
	if err != nil {
		return nil, err
	}
	if gid >= 0 {
		os.Chown(path, 0, gid)
	}
	os.Chmod(path, 0o660)
	return l, nil
}

func peerUID(c net.Conn) (uint32, error) {
	uc, ok := c.(*net.UnixConn)
	if !ok {
		return 0, errors.New("not a unix connection")
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return 0, err
	}
	var cred *syscall.Ucred
	var cerr error
	if err := raw.Control(func(fd uintptr) {
		cred, cerr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return 0, err
	}
	if cerr != nil {
		return 0, cerr
	}
	return cred.Uid, nil
}

// Serve handles connections until the listener closes.
func (s *Server) Serve(l net.Listener) error {
	if s.MinWindow == 0 {
		s.MinWindow = 15 * time.Second
	}
	if s.MaxWindow == 0 {
		s.MaxWindow = 10 * time.Minute
	}
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go s.handle(c)
	}
}

func (s *Server) handle(c net.Conn) {
	defer c.Close()
	uid, err := peerUID(c)
	if err != nil || !s.allowed(uid) {
		json.NewEncoder(c).Encode(response{Error: "not permitted"})
		return
	}
	c.SetDeadline(time.Now().Add(2 * time.Minute))
	var req request
	if err := json.NewDecoder(io.LimitReader(bufio.NewReader(c), maxRequest)).Decode(&req); err != nil {
		json.NewEncoder(c).Encode(response{Error: "bad request"})
		return
	}
	c.SetDeadline(time.Now().Add(8 * time.Minute)) // some calls (asking Debian what is new) take minutes
	res, err := s.dispatch(req)
	out := response{}
	if err != nil {
		out.Error = err.Error()
	} else if res != nil {
		out.Result, _ = json.Marshal(res)
	}
	json.NewEncoder(c).Encode(out)
}

func (s *Server) dispatch(r request) (any, error) {
	switch r.Method {
	case "fw.check":
		var p applyParams
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.FW.Check(p.Script)
	case "fw.apply":
		var p applyParams
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		w := time.Duration(p.Seconds) * time.Second
		if w < s.MinWindow || w > s.MaxWindow {
			return nil, fmt.Errorf("confirmation window must be between %s and %s", s.MinWindow, s.MaxWindow)
		}
		if len(p.Author) > 64 {
			p.Author = p.Author[:64]
		}
		tok, dl, err := s.FW.Apply(p.Script, w, p.Author)
		if err != nil {
			return nil, err
		}
		return applyResult{tok, dl.Unix()}, nil
	case "fw.confirm":
		var p tokenParams
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.FW.Confirm(p.Token)
	case "fw.rollback":
		return nil, s.FW.Rollback()
	case "fw.pending":
		t, d, ok := s.FW.Pending()
		return pendingResult{ok, t, d.Unix()}, nil
	case "fw.sets":
		var p struct {
			Fills map[string]fw.SetFill `json:"fills"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.FW.LoadSets(p.Fills)
	case "fw.counters":
		return s.FW.Counters()
	case "fw.netcount.set":
		var p struct {
			Ifaces []string `json:"ifaces"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.FW.SetNetCounters(p.Ifaces)
	case "fw.netcount.read":
		return s.FW.NetCounters()
	}
	// Everything that is not the firewall goes to the network side. It answers "unknown method"
	// itself for names it does not know.
	if !strings.HasPrefix(r.Method, "fw.") {
		return s.dispatchNet(r)
	}
	return nil, errors.New("unknown method")
}

func (s *Server) dispatchNet(r request) (any, error) {
	if s.Net == nil {
		return nil, errors.New("network management is not enabled")
	}
	switch r.Method {
	case "net.apply":
		var p netd.Plan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		w := time.Duration(p.Seconds) * time.Second
		if w < s.MinWindow || w > s.MaxWindow {
			return nil, fmt.Errorf("confirmation window must be between %s and %s", s.MinWindow, s.MaxWindow)
		}
		tok, dl, err := s.Net.Apply(p, w)
		if err != nil {
			return nil, err
		}
		return applyResult{tok, dl.Unix()}, nil
	case "net.confirm":
		var p tokenParams
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.Confirm(p.Token)
	case "net.rollback":
		return nil, s.Net.Rollback()
	case "net.reset":
		return nil, s.Net.ResetNetwork()
	case "net.pending":
		t, d, ok := s.Net.Pending()
		return pendingResult{ok, t, d.Unix()}, nil
	case "wan.status":
		return s.Net.Status(), nil
	case "wan.pause":
		var p struct {
			Name  string `json:"name"`
			Until int64  `json:"until"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil || p.Name == "" {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.PauseWAN(p.Name, p.Until)
	case "vpn.apply":
		var p netd.VPNPlan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.ApplyVPN(p)
	case "vpn.status":
		return s.Net.VPNStatus(), nil
	case "vpn.sizetest":
		var p struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil || p.Name == "" {
			return nil, errors.New("bad parameters")
		}
		return s.Net.VPNSizeTest(p.Name)
	case "diag.run":
		var p struct {
			Kind   string `json:"kind"`
			Target string `json:"target"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return s.Net.Diag(p.Kind, p.Target)
	case "ssh.apply":
		var p netd.SSHPlan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.SSHApply(p)
	case "unbound.status":
		return s.Net.UnboundStatus(), nil
	case "unbound.apply":
		var p netd.UnboundPlan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.UnboundApply(p)
	case "ha.apply":
		var p netd.HAPlan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.HAApply(p)
	case "mgmt.apply":
		var p netd.MgmtPlan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.MgmtApply(p)
	case "ndpi.apply":
		var p netd.NDPIPlan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.NDPIApply(p)
	case "override.apply":
		var p netd.OverridePlan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.OverrideApply(p)
	case "sqm.apply":
		var p netd.SQMPlan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return s.Net.SQMApply(p)
	case "flow.acct":
		var p struct {
			On bool `json:"on"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.FlowAcct(p.On)
	case "flow.dump":
		return s.Net.ConntrackDump()
	case "flow.end":
		var p struct {
			Proto string `json:"proto"`
			Src   string `json:"src"`
			SPort int    `json:"sport"`
			Dst   string `json:"dst"`
			DPort int    `json:"dport"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.ConntrackEnd(p.Proto, p.Src, p.SPort, p.Dst, p.DPort)
	case "usb.list":
		return s.Net.UsbList()
	case "usb.copy":
		var p struct {
			UUID string `json:"uuid"`
			Src  string `json:"src"`
			Name string `json:"name"`
			Keep int    `json:"keep"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.UsbCopy(p.UUID, p.Src, p.Name, p.Keep)
	case "ndpi.installed":
		return s.Net.NDPIInstalled(), nil
	case "hw.load":
		return s.Net.HwLoad(), nil
	case "fantest.start":
		return nil, s.Net.FanTestStart()
	case "fantest.state":
		return s.Net.FanTestState(), nil
	case "fantest.abort":
		s.Net.FanTestAbort()
		return nil, nil
	case "lcd.status":
		return s.Net.LCDStatus(), nil
	case "lcd.detect":
		return s.Net.LCDDetect()
	case "lcd.install":
		return nil, s.Net.LCDInstallStart()
	case "lcd.remove":
		return nil, s.Net.LCDRemove()
	case "lcd.apply":
		var p netd.LCDPlan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.LCDApply(p)
	case "threat.status":
		return s.Net.ThreatStatus(), nil
	case "threat.preview":
		return s.Net.ThreatInstallPreview()
	case "threat.install":
		return nil, s.Net.ThreatInstallStart()
	case "threat.remove":
		return nil, s.Net.ThreatRemove()
	case "threat.apply":
		var p threatcfg.Plan
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.ThreatApply(p)
	case "threat.update":
		return nil, s.Net.ThreatUpdateRules()
	case "threat.rollback":
		return nil, s.Net.ThreatRollback()
	case "diag.services":
		return s.Net.DiagServices(), nil
	case "diag.log":
		var p struct {
			Unit  string `json:"unit"`
			Lines int    `json:"lines"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return s.Net.DiagLog(p.Unit, p.Lines)
	case "diag.restart":
		var p struct {
			Unit string `json:"unit"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.DiagRestart(p.Unit)
	case "diag.bundle":
		return s.Net.DiagBundle()
	case "disk.health":
		return s.Net.DiskHealth(), nil
	case "disk.test":
		var p struct{ Name, Kind string }
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.DiskSelfTest(p.Name, p.Kind)
	case "ups.status":
		var u netd.UPSSetup
		if err := json.Unmarshal(r.Params, &u); err != nil {
			return nil, errors.New("bad parameters")
		}
		return s.Net.UPSStatus(u), nil
	case "ups.setup":
		var u netd.UPSSetup
		if err := json.Unmarshal(r.Params, &u); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.UPSSetupApply(u)
	case "ups.shutdown":
		var p struct{ Cut bool }
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.UPSShutdown(p.Cut)
	case "disk.install":
		return nil, s.Net.DiskToolInstall()
	case "term.open":
		var p struct{ Rows, Cols int }
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return s.Net.TermOpen(p.Rows, p.Cols)
	case "term.read":
		var p struct {
			ID     string `json:"id"`
			Since  int    `json:"since"`
			WaitMS int    `json:"wait_ms"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		if p.WaitMS < 0 || p.WaitMS > 5000 {
			p.WaitMS = 5000
		}
		d, next, closed, err := s.Net.TermRead(p.ID, p.Since, time.Duration(p.WaitMS)*time.Millisecond)
		if err != nil {
			return nil, err
		}
		return TermChunk{Data: d, Next: next, Closed: closed}, nil
	case "term.write":
		var p struct {
			ID   string `json:"id"`
			Data []byte `json:"data"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.TermWrite(p.ID, p.Data)
	case "term.resize":
		var p struct {
			ID         string `json:"id"`
			Rows, Cols int
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.TermResize(p.ID, p.Rows, p.Cols)
	case "term.list":
		return s.Net.TermList(), nil
	case "term.close":
		var p struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return s.Net.TermClose(p.ID)
	case "ssh.log":
		var p struct {
			Since int64 `json:"since"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return s.Net.SSHLog(p.Since)
	case "net.upnp":
		var p struct {
			Maps []netd.UPnPMapping `json:"maps"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.UPnPApply(p.Maps)
	case "update.start":
		var p struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.UpdateStart(p.Path)
	case "system.check":
		return s.Net.SystemCheck()
	case "system.start":
		return nil, s.Net.SystemUpdateStart()
	case "speed.run":
		var p speedtest.Params
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		return s.Net.SpeedTest(ctx, p)
	case "system.power":
		var p struct {
			Action string `json:"action"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.Power(p.Action)
	case "net.system":
		var p struct {
			Hostname string `json:"hostname"`
			Zone     string `json:"zone"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		return nil, s.Net.SetSystem(p.Hostname, p.Zone)
	case "fwlog.read":
		var p struct {
			Since uint64 `json:"since"`
			Max   int    `json:"max"`
		}
		if err := json.Unmarshal(r.Params, &p); err != nil {
			return nil, errors.New("bad parameters")
		}
		ev, last := s.Net.FWEvents(p.Since, p.Max)
		return FWBatch{Events: ev, Last: last}, nil
	}
	return nil, errors.New("unknown method")
}

// Client is the daemon side. It satisfies fw.Controller.
type Client struct{ Path string }

var _ fw.Controller = (*Client)(nil)

func (c *Client) call(method string, params any, out any) error {
	return c.callWithin(2*time.Minute, method, params, out)
}

// callWithin is call for requests that legitimately take longer, like asking Debian what is new.
func (c *Client) callWithin(limit time.Duration, method string, params any, out any) error {
	conn, err := net.DialTimeout("unix", c.Path, 3*time.Second)
	if err != nil {
		return fmt.Errorf("the network helper is not running: %w", err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(limit))
	p, _ := json.Marshal(params)
	if err := json.NewEncoder(conn).Encode(request{Method: method, Params: p}); err != nil {
		return err
	}
	var resp response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return err
	}
	if resp.Error != "" {
		return errors.New(resp.Error)
	}
	if out != nil && resp.Result != nil {
		return json.Unmarshal(resp.Result, out)
	}
	return nil
}

func (c *Client) Check(script string) error {
	return c.call("fw.check", applyParams{Script: script}, nil)
}

func (c *Client) Apply(script string, window time.Duration, author string) (string, time.Time, error) {
	var r applyResult
	err := c.call("fw.apply", applyParams{Script: script, Seconds: int(window / time.Second), Author: author}, &r)
	if err != nil {
		if err.Error() == fw.ErrPending.Error() {
			return "", time.Time{}, fw.ErrPending
		}
		return "", time.Time{}, err
	}
	return r.Token, time.Unix(r.Deadline, 0), nil
}

func (c *Client) Confirm(token string) error { return c.call("fw.confirm", tokenParams{token}, nil) }
func (c *Client) Rollback() error            { return c.call("fw.rollback", nil, nil) }

func (c *Client) LoadSets(fills map[string]fw.SetFill) error {
	return c.call("fw.sets", struct {
		Fills map[string]fw.SetFill `json:"fills"`
	}{fills}, nil)
}

func (c *Client) Counters() (map[string]fw.Counter, error) {
	var out map[string]fw.Counter
	err := c.call("fw.counters", nil, &out)
	return out, err
}

func (c *Client) SetNetCounters(ifaces []string) error {
	return c.call("fw.netcount.set", struct {
		Ifaces []string `json:"ifaces"`
	}{ifaces}, nil)
}

func (c *Client) NetCounters() (map[string]fw.NetCount, error) {
	var out map[string]fw.NetCount
	err := c.call("fw.netcount.read", nil, &out)
	return out, err
}

func (c *Client) Pending() (string, time.Time, bool) {
	var r pendingResult
	if err := c.call("fw.pending", nil, &r); err != nil || !r.OK {
		return "", time.Time{}, false
	}
	return r.Token, time.Unix(r.Deadline, 0), true
}

// NetClient is the daemon side of the network operations.
func (c *Client) NetApply(p netd.Plan, window time.Duration) (string, time.Time, error) {
	p.Seconds = int(window / time.Second)
	var r applyResult
	if err := c.call("net.apply", p, &r); err != nil {
		if err.Error() == netcfg.ErrPending.Error() {
			return "", time.Time{}, netcfg.ErrPending
		}
		return "", time.Time{}, err
	}
	return r.Token, time.Unix(r.Deadline, 0), nil
}

func (c *Client) NetConfirm(token string) error {
	return c.call("net.confirm", tokenParams{token}, nil)
}
func (c *Client) NetRollback() error { return c.call("net.rollback", nil, nil) }
func (c *Client) NetReset() error    { return c.call("net.reset", nil, nil) }

func (c *Client) NetPending() (string, time.Time, bool) {
	var r pendingResult
	if err := c.call("net.pending", nil, &r); err != nil || !r.OK {
		return "", time.Time{}, false
	}
	return r.Token, time.Unix(r.Deadline, 0), true
}

func (c *Client) WanStatus() (map[string]wanmon.State, error) {
	var out map[string]wanmon.State
	err := c.call("wan.status", nil, &out)
	return out, err
}

// PauseWAN pauses an internet connection until the given time (unix seconds); zero starts it again.
func (c *Client) PauseWAN(name string, until int64) error {
	return c.call("wan.pause", map[string]any{"name": name, "until": until}, nil)
}

func (c *Client) ApplyVPN(p netd.VPNPlan) error { return c.call("vpn.apply", p, nil) }

func (c *Client) VPNStatus() (netd.VPNStatus, error) {
	var out netd.VPNStatus
	err := c.call("vpn.status", nil, &out)
	return out, err
}

// VPNSizeTest measures one tunnel's packet size now and applies the result.
func (c *Client) VPNSizeTest(name string) (netd.SizeReport, error) {
	var out netd.SizeReport
	err := c.call("vpn.sizetest", map[string]string{"name": name}, &out)
	return out, err
}

// SetSystem changes the device name and time zone.
func (c *Client) SetSystem(hostname, zone string) error {
	return c.call("net.system", map[string]string{"hostname": hostname, "zone": zone}, nil)
}

// Diag runs a ping or traceroute from the machine itself.
func (c *Client) Diag(kind, target string) (string, error) {
	var out string
	err := c.callWithin(time.Minute, "diag.run", map[string]string{"kind": kind, "target": target}, &out)
	return out, err
}

// SSHApply puts remote login in the state asked for.
func (c *Client) SSHApply(p netd.SSHPlan) error {
	return c.callWithin(2*time.Minute, "ssh.apply", p, nil)
}

// UnboundStatus says whether Unbound is installed and running.
func (c *Client) UnboundStatus() netd.UnboundInfo {
	var out netd.UnboundInfo
	if err := c.call("unbound.status", nil, &out); err != nil {
		return netd.UnboundInfo{Why: "NopeWarden could not ask the network helper (" + err.Error() + ")."}
	}
	return out
}

// UnboundApply writes Unbound's settings and starts it, or stops it.
func (c *Client) UnboundApply(p netd.UnboundPlan) error {
	return c.callWithin(3*time.Minute, "unbound.apply", p, nil)
}

// HAApply installs or removes the high-availability services.
func (c *Client) HAApply(p netd.HAPlan) error {
	return c.callWithin(2*time.Minute, "ha.apply", p, nil)
}

// MgmtApply sets up or removes the management port's address.
func (c *Client) MgmtApply(p netd.MgmtPlan) error {
	return c.callWithin(time.Minute, "mgmt.apply", p, nil)
}

// NDPIApply starts or stops the traffic-labelling program.
func (c *Client) NDPIApply(p netd.NDPIPlan) error {
	return c.callWithin(2*time.Minute, "ndpi.apply", p, nil)
}

// OverrideApply puts the per-device VLAN rules in place.
func (c *Client) OverrideApply(p netd.OverridePlan) error {
	return c.callWithin(time.Minute, "override.apply", p, nil)
}

// SQMApply puts the speed limits (smart queues) in place and says which queue type was used.
func (c *Client) SQMApply(p netd.SQMPlan) (string, error) {
	var out string
	err := c.callWithin(2*time.Minute, "sqm.apply", p, &out)
	return out, err
}

// FlowAcct turns per-connection traffic counting on or off.
func (c *Client) FlowAcct(on bool) error {
	return c.call("flow.acct", map[string]bool{"on": on}, nil)
}

// ConntrackDump returns the kernel's live connection list as text.
func (c *Client) ConntrackDump() (string, error) {
	var out string
	err := c.callWithin(time.Minute, "flow.dump", nil, &out)
	return out, err
}

// ConntrackEnd ends one live connection.
func (c *Client) ConntrackEnd(proto, src string, sport int, dst string, dport int) error {
	return c.call("flow.end", map[string]any{"proto": proto, "src": src, "sport": sport, "dst": dst, "dport": dport}, nil)
}

// UsbList lists the USB drives that are plugged in.
func (c *Client) UsbList() ([]netd.UsbDisk, error) {
	var out []netd.UsbDisk
	err := c.callWithin(time.Minute, "usb.list", nil, &out)
	return out, err
}

// UsbCopy copies a backup file onto a USB drive.
func (c *Client) UsbCopy(uuid, src, name string, keep int) error {
	return c.callWithin(5*time.Minute, "usb.copy", map[string]any{"uuid": uuid, "src": src, "name": name, "keep": keep}, nil)
}

// HwLoad loads the temperature and fan drivers this machine has chips for.
func (c *Client) HwLoad() []string {
	var out []string
	c.callWithin(2*time.Minute, "hw.load", nil, &out)
	return out
}

// FanTestStart begins the fan test in the helper.
func (c *Client) FanTestStart() error { return c.call("fantest.start", nil, nil) }

// FanTestState reports the fan test as it is now or as it last ended.
func (c *Client) FanTestState() netd.FanTestStatus {
	var out netd.FanTestStatus
	c.call("fantest.state", nil, &out)
	return out
}

// FanTestAbort stops a running fan test; the board takes the fans back.
func (c *Client) FanTestAbort() { c.call("fantest.abort", nil, nil) }

// LCDStatus describes the front panel display software.
func (c *Client) LCDStatus() netd.LCDInfo {
	var out netd.LCDInfo
	c.call("lcd.status", nil, &out)
	return out
}

// LCDDetect looks for a front panel display and reports what the machine shows.
func (c *Client) LCDDetect() (netd.LCDFacts, error) {
	var out netd.LCDFacts
	err := c.callWithin(2*time.Minute, "lcd.detect", nil, &out)
	return out, err
}

// LCDInstallStart installs the display software in the background.
func (c *Client) LCDInstallStart() error { return c.call("lcd.install", nil, nil) }

// LCDRemove takes the display software out.
func (c *Client) LCDRemove() error { return c.callWithin(15*time.Minute, "lcd.remove", nil, nil) }

// LCDApply switches the display on or off with the given settings.
func (c *Client) LCDApply(p netd.LCDPlan) error {
	return c.callWithin(2*time.Minute, "lcd.apply", p, nil)
}

// ThreatStatus describes the optional threat-watching engine.
func (c *Client) ThreatStatus() netd.ThreatInfo {
	var out netd.ThreatInfo
	c.call("threat.status", nil, &out)
	return out
}

// ThreatInstallPreview says what installing the engine would do.
func (c *Client) ThreatInstallPreview() (netd.ThreatPreview, error) {
	var out netd.ThreatPreview
	err := c.callWithin(4*time.Minute, "threat.preview", nil, &out)
	return out, err
}

// ThreatInstallStart installs the engine in the background.
func (c *Client) ThreatInstallStart() error { return c.call("threat.install", nil, nil) }

// ThreatRemove takes the engine out.
func (c *Client) ThreatRemove() error { return c.callWithin(15*time.Minute, "threat.remove", nil, nil) }

// ThreatApply runs the engine as planned, or stops it.
func (c *Client) ThreatApply(p threatcfg.Plan) error {
	return c.callWithin(15*time.Minute, "threat.apply", p, nil)
}

// ThreatUpdateRules fetches the newest rules.
func (c *Client) ThreatUpdateRules() error {
	return c.callWithin(15*time.Minute, "threat.update", nil, nil)
}

// ThreatRollback puts the previous rules back.
func (c *Client) ThreatRollback() error {
	return c.callWithin(2*time.Minute, "threat.rollback", nil, nil)
}

// NDPIInstalled reports whether the program is present on this system.
func (c *Client) NDPIInstalled() bool {
	var ok bool
	return c.call("ndpi.installed", nil, &ok) == nil && ok
}

// SSHLog returns recent remote sign-in lines.
func (c *Client) SSHLog(since int64) ([]string, error) {
	var out []string
	err := c.call("ssh.log", map[string]int64{"since": since}, &out)
	return out, err
}

// UPnPApply replaces the set of ports opened on request by devices on the inside.
func (c *Client) UPnPApply(ms []netd.UPnPMapping) error {
	return c.call("net.upnp", map[string]any{"maps": ms}, nil)
}

// UpdateStart asks the helper to check and install a downloaded update.
func (c *Client) UpdateStart(path string) error {
	return c.call("update.start", map[string]string{"path": path}, nil)
}

// SystemCheck refreshes the package lists and says what the operating system has waiting.
func (c *Client) SystemCheck() (netd.SystemUpdates, error) {
	var out netd.SystemUpdates
	err := c.callWithin(7*time.Minute, "system.check", nil, &out)
	return out, err
}

// Power restarts or shuts down the machine, or restarts only NopeWarden ("reboot", "poweroff",
// "restart-nopewarden").
func (c *Client) Power(action string) error {
	return c.call("system.power", map[string]string{"action": action}, nil)
}

// SpeedTest measures one connection through its own device. It takes about twenty seconds.
func (c *Client) SpeedTest(p speedtest.Params) (speedtest.Result, error) {
	var out speedtest.Result
	err := c.callWithin(2*time.Minute, "speed.run", p, &out)
	return out, err
}

// SystemUpdateStart installs only the operating system's updates.
func (c *Client) SystemUpdateStart() error {
	return c.call("system.start", nil, nil)
}

// FWBatch is a run of firewall events and the sequence number to ask for next.
type FWBatch struct {
	Events []netd.FWEvent `json:"events"`
	Last   uint64         `json:"last"`
}

func (c *Client) FWEvents(since uint64, max int) ([]netd.FWEvent, uint64, error) {
	var out FWBatch
	err := c.call("fwlog.read", map[string]any{"since": since, "max": max}, &out)
	return out.Events, out.Last, err
}

// TermChunk is what a terminal read returns.
type TermChunk struct {
	Data   []byte `json:"data"`
	Next   int    `json:"next"`
	Closed bool   `json:"closed"`
}

// DiagServices lists the NopeWarden services and how each is doing.
func (c *Client) DiagServices() []netd.DiagService {
	var out []netd.DiagService
	c.call("diag.services", nil, &out)
	return out
}

// DiagLog returns the last lines of one service's log.
func (c *Client) DiagLog(unit string, lines int) (string, error) {
	var out string
	err := c.call("diag.log", map[string]any{"unit": unit, "lines": lines}, &out)
	return out, err
}

// DiagRestart restarts one of the listed services.
func (c *Client) DiagRestart(unit string) error {
	return c.call("diag.restart", map[string]any{"unit": unit}, nil)
}

// DiagBundle gathers the support bundle text.
func (c *Client) DiagBundle() (string, error) {
	var out string
	err := c.callWithin(3*time.Minute, "diag.bundle", nil, &out)
	return out, err
}

// DiskHealth reads what each drive reports about its health.
func (c *Client) DiskHealth() netd.DiskReport {
	var out netd.DiskReport
	c.callWithin(2*time.Minute, "disk.health", nil, &out)
	return out
}

// DiskToolInstall installs the program that reads drive health.
func (c *Client) DiskToolInstall() error {
	return c.callWithin(12*time.Minute, "disk.install", nil, nil)
}

// DiskSelfTest starts a drive's own self-test.
func (c *Client) DiskSelfTest(name, kind string) error {
	return c.call("disk.test", struct{ Name, Kind string }{name, kind}, nil)
}

// UPSStatus reads the UPS.
func (c *Client) UPSStatus(u netd.UPSSetup) netd.UPSStatus {
	var out netd.UPSStatus
	c.callWithin(30*time.Second, "ups.status", u, &out)
	return out
}

// UPSSetupApply installs the UPS software if needed and points it at the UPS.
func (c *Client) UPSSetupApply(u netd.UPSSetup) error {
	return c.callWithin(12*time.Minute, "ups.setup", u, nil)
}

// UPSShutdown shuts the machine down cleanly, optionally telling the UPS to cut its output and come
// back when the power does.
func (c *Client) UPSShutdown(cut bool) error {
	return c.call("ups.shutdown", struct{ Cut bool }{cut}, nil)
}

// TermOpen starts a shell and returns its id.
func (c *Client) TermOpen(rows, cols int) (string, error) {
	var out string
	err := c.call("term.open", map[string]any{"rows": rows, "cols": cols}, &out)
	return out, err
}

// TermRead returns new shell output, waiting briefly for some.
func (c *Client) TermRead(id string, since int, wait time.Duration) ([]byte, int, bool, error) {
	var out TermChunk
	err := c.call("term.read", map[string]any{"id": id, "since": since, "wait_ms": int(wait / time.Millisecond)}, &out)
	return out.Data, out.Next, out.Closed, err
}

// TermWrite sends keystrokes.
func (c *Client) TermWrite(id string, data []byte) error {
	return c.call("term.write", map[string]any{"id": id, "data": data}, nil)
}

// TermResize sets the window size.
func (c *Client) TermResize(id string, rows, cols int) error {
	return c.call("term.resize", map[string]any{"id": id, "rows": rows, "cols": cols}, nil)
}

// TermList lists the open terminal sessions.
func (c *Client) TermList() []netd.TermInfo {
	var out []netd.TermInfo
	c.call("term.list", nil, &out)
	if out == nil {
		out = []netd.TermInfo{}
	}
	return out
}

// TermClose ends a session.
func (c *Client) TermClose(id string) (netd.TermSummary, error) {
	var out netd.TermSummary
	err := c.call("term.close", map[string]any{"id": id}, &out)
	return out, err
}
