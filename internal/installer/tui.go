package installer

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// The text-mode installer asks the same questions as the web installer, one at a time, on the
// machine's own screen or a serial console. It needs no network and no setup code: whoever is
// at the keyboard is at the machine.

var (
	errClosed  = errors.New("input closed")
	errRestart = errors.New("start over")
)

// Term is a line-oriented terminal. It speaks plain ANSI and never positions the cursor,
// so it works on a monitor, a serial terminal, or a terminal emulator alike.
type Term struct {
	r    *bufio.Reader
	w    io.Writer
	cur  [3]any // the heading on screen: step, of, title
	W, H int    // screen size in characters
	M    string // left margin that centres the prompts under a themed heading

	last  string // the last screen drawn, so an unchanged one is not sent again
	drawn bool   // a screen is already showing, so the next one can be drawn over it

	probes *probeBook // what listening for other DHCP servers found, port by port

	typed atomic.Bool // the person has started typing an answer: the screen must not be redrawn under them
}

func NewTerm(r io.Reader, w io.Writer) *Term {
	return &Term{r: bufio.NewReader(r), w: w, W: 80, H: 24, probes: newProbeBook()}
}

// show draws a finished screen and leaves the cursor visible for the next prompt.
//
// A screen drawn over another one is written in place (each line erased to its end as it is
// written) instead of wiping the display first, so a progress bar that updates every moment
// does not make the whole screen blink.
func (t *Term) show(s *Screen) { t.draw(s, false) }

// refresh redraws a screen that updates by itself, such as a progress bar, and sends nothing
// at all when it looks exactly as it did.
func (t *Term) refresh(s *Screen) { t.draw(s, true) }

func (t *Term) draw(s *Screen, skipSame bool) {
	out := s.String()
	if skipSame && t.drawn && out == t.last {
		return
	}
	t.last = out
	if t.drawn {
		out = strings.Replace(out, "\x1b[2J\x1b[H", "\x1b[H", 1)
		out = strings.ReplaceAll(out, "\r\n", "\x1b[K\r\n") + "\x1b[K\x1b[J"
	}
	t.drawn = true
	io.WriteString(t.w, out+"\x1b[?25h")
}

func (t *Term) p(f string, a ...any) {
	fmt.Fprintf(t.w, strings.ReplaceAll(f, "\n", "\r\n"+t.M), a...)
}

func (t *Term) clear() {
	t.drawn, t.last = false, ""
	io.WriteString(t.w, asciiReset+"\x1b[0m\x1b[2J\x1b[H")
}

// readLine reads until Enter. Backspace edits, Ctrl-U clears, Ctrl-C starts over, and arrow
// keys and other escape sequences are ignored. With echo off each character shows as a star.
func (t *Term) readLine(echo bool) (string, error) {
	var line []rune
	defer t.typed.Store(false)
	for {
		t.typed.Store(len(line) > 0)
		b, err := t.r.ReadByte()
		if err != nil {
			return "", errClosed
		}
		switch {
		case b == '\r' || b == '\n':
			if b == '\r' && t.r.Buffered() > 0 {
				if n, _ := t.r.Peek(1); len(n) == 1 && n[0] == '\n' {
					t.r.ReadByte()
				}
			}
			io.WriteString(t.w, "\r\n")
			return string(line), nil
		case b == 0x03:
			io.WriteString(t.w, "\r\n")
			return "", errRestart
		case b == 0x04 && len(line) == 0:
			return "", errClosed
		case b == 0x7f || b == 0x08:
			if len(line) > 0 {
				line = line[:len(line)-1]
				io.WriteString(t.w, "\b \b")
			}
		case b == 0x15:
			for range line {
				io.WriteString(t.w, "\b \b")
			}
			line = line[:0]
		case b == 0x1b:
			c, err := t.r.ReadByte()
			if err != nil {
				return "", errClosed
			}
			if c == '[' || c == 'O' {
				for {
					d, err := t.r.ReadByte()
					if err != nil {
						return "", errClosed
					}
					if d >= 0x40 && d <= 0x7e {
						break
					}
				}
			}
		case b >= 0x20 && b != 0x7f:
			line = append(line, rune(b))
			if echo {
				io.WriteString(t.w, string(rune(b)))
			} else {
				io.WriteString(t.w, "*")
			}
		}
	}
}

// ask shows a prompt with its default in brackets and repeats until the answer is accepted.
func (t *Term) ask(prompt, def string, check func(string) error) (string, error) {
	for {
		if def != "" {
			t.p("  %s [%s]: ", prompt, def)
		} else {
			t.p("  %s: ", prompt)
		}
		s, err := t.readLine(true)
		if err != nil {
			return "", err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			s = def
		}
		if check != nil {
			if err := check(s); err != nil {
				t.p("  %s%s%s\n", red, err.Error(), reset)
				continue
			}
		}
		return s, nil
	}
}

func (t *Term) yesno(prompt string, def bool) (bool, error) {
	d := "y/N"
	if def {
		d = "Y/n"
	}
	for {
		t.p("  %s [%s]: ", prompt, d)
		s, err := t.readLine(true)
		if err != nil {
			return false, err
		}
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "":
			return def, nil
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
		t.p("  Please answer y or n.\n")
	}
}

// choose lists options by number. A zero default means there is none.
func (t *Term) choose(title string, opts []string, def int) (int, error) {
	t.p("\n  %s%s%s\n\n", bold, title, reset)
	for i, o := range opts {
		t.p("    %d) %s\n", i+1, o)
	}
	t.p("\n")
	d := ""
	if def > 0 {
		d = strconv.Itoa(def)
	}
	for {
		s, err := t.ask("Number", d, nil)
		if err != nil {
			return 0, err
		}
		n, err := strconv.Atoi(s)
		if err == nil && n >= 1 && n <= len(opts) {
			return n - 1, nil
		}
		t.p("  %sEnter a number from 1 to %d.%s\n", red, len(opts), reset)
	}
}

func (t *Term) password(prompt string) (string, error) {
	t.p("  %s: ", prompt)
	return t.readLine(false)
}

// ---------------------------------------------------------------- the wizard

// TextEnv is what the wizard looks at. Tests replace the pieces.
type TextEnv struct {
	In          *Installer
	Ports       func() []Port
	Refresh     func() // bring ports up so cables are noticed
	Poll        time.Duration
	Settle      time.Duration          // how long to wait for a port to come up before listing
	Probe       func(Port) ProbeResult // listens on a port for other DHCP servers; nil means not checked
	Serial      string                 // description of the serial console, shown on the first screen
	RestartWait time.Duration          // how long to wait for the restart; tests shorten it
	// SerialUsed says which serial console ("ttyS0,115200") the person typed on during this
	// installation, or "". The installed machine then talks on that port too.
	SerialUsed func() string
}

// restartWait is how long the screen waits for the machine to restart before it says it could not.
func (e *TextEnv) restartWait() time.Duration {
	if e.RestartWait > 0 {
		return e.RestartWait
	}
	return 30 * time.Second
}

func NewTextEnv(in *Installer, serial string) *TextEnv {
	return &TextEnv{In: in, Ports: WiredPorts, Refresh: EnsureLinksUp, Poll: 500 * time.Millisecond, Settle: time.Second, Serial: serial, Probe: DefaultProbe}
}

// portLine describes a port for the list.
func portLine(p Port) string {
	state := "no cable"
	mark := dim + "○" + reset
	if p.Link {
		mark = green + "●" + reset
		state = "cable connected"
		if p.Speed != "" {
			state += ", " + p.Speed + " Mb/s"
		}
	}
	if p.Addr != "" {
		a := p.Addr
		if i := strings.IndexByte(a, '/'); i > 0 {
			a = a[:i]
		}
		state += ", address " + a
	} else if p.Link {
		state += ", no address yet"
	}
	line := fmt.Sprintf("%s %-10s %s", mark, p.Name, state)
	if p.Hardware != "" {
		line += "\n         " + dim + p.Hardware + reset
	} else if p.USB {
		line += "  (USB adapter)"
	}
	return line
}

func portsSignature(ps []Port) string {
	var b strings.Builder
	for _, p := range ps {
		fmt.Fprintf(&b, "%s:%v:%s;", p.Name, p.Link, p.Addr)
	}
	return b.String()
}

// portAsk describes one "which port?" question.
type portAsk struct {
	step    int
	title   string
	intro   []string
	exclude string // a port already chosen for the other job
	wan     bool   // the internet port: it may be unplugged now, and a port with an address is the likely one
}

// pickPort asks which network port to use. The list updates by itself as a cable is plugged in
// or an adapter appears, so the person can plug a cable in and watch it show up. A choice is
// always required. The management port needs a cable, unless the person insists on one without;
// the internet port may be unplugged for now.
//
// With fewer than two wired ports the question cannot be answered: NopeWarden needs one port for
// the internet and one for the network, so the screen says so and waits for an adapter.
func (t *Term) pickPort(env *TextEnv, a portAsk) (Port, error) {
	type lineRes struct {
		s   string
		err error
	}
	lines := make(chan lineRes, 1)
	reading := false
	read := func() {
		if reading {
			return
		}
		reading = true
		go func() { s, err := t.readLine(true); lines <- lineRes{s, err} }()
	}
	env.Refresh()
	time.Sleep(env.Settle)
	var all, ports []Port
	sig := "\x00"
	def := 0
	short := false
	draw := func() {
		t.banner(env, a.step, steps, a.title)
		short = len(all) < 2
		if short {
			t.p("  %sNopeWarden needs at least two network ports.%s One carries\n", amber, reset)
			t.p("  the internet, one carries your own network. This machine has %d.\n\n", len(all))
			for i, p := range all {
				t.p("    %d) %s\n", i+1, portLine(p))
			}
			t.p("\n  Plug in a USB network adapter. This screen updates by itself.\n")
			return
		}
		for _, l := range a.intro {
			t.p("  %s\n", l)
		}
		t.p("\n")
		def = 0
		withLink := 0
		var cand int
		for i, p := range ports {
			t.p("    %d) %s\n", i+1, portLine(p))
			if note := portNote(t.probes, p, a.wan, a.exclude); note != "" {
				t.p("%s\n", note)
			}
			if p.Link {
				withLink++
				if !a.wan {
					cand = i + 1
				}
			}
		}
		// The internet port is always the person's choice: a port that has an address, or hears a DHCP
		// server, is only a hint (a virtual machine with both ports on one network has two of them).
		// The LAN port is suggested when only one cable is connected.
		if !a.wan && withLink == 1 {
			def = cand
		}

		if !a.wan && withLink == 0 {
			t.p("\n  %sNo cable is connected yet.%s\n", amber, reset)
		}
		t.p("\n")
		if def > 0 {
			t.p("  Number [%d]: ", def)
		} else {
			t.p("  Number: ")
		}
	}
	tick := time.NewTicker(env.Poll)
	defer tick.Stop()
	for {
		env.Refresh()
		all = env.Ports()
		ports = ports[:0:0]
		for _, p := range all {
			if p.Name != a.exclude {
				ports = append(ports, p)
			}
		}
		t.probes.kick(all, env.Probe)
		if s := portsSignature(all) + t.probes.signature(); s != sig {
			sig = s
			draw()
		}
		read()
		select {
		case <-tick.C:
			continue
		case r := <-lines:
			reading = false
			if r.err != nil {
				return Port{}, r.err
			}
			if short {
				continue // nothing to choose yet; the list is waiting for an adapter
			}
			ans := strings.TrimSpace(r.s)
			n := def
			if ans != "" {
				v, err := strconv.Atoi(ans)
				if err != nil || v < 1 || v > len(ports) {
					t.p("  %sEnter one of the numbers above.%s\n", red, reset)
					t.p("  Number: ")
					continue
				}
				n = v
			}
			if n == 0 {
				if a.wan {
					t.p("  %sPick the port the internet will come in on, even if it is not plugged in yet.%s\n  Number: ", amber, reset)
				} else {
					t.p("  %sPick a port from the list. Plug a cable in first if none shows a cable.%s\n  Number: ", amber, reset)
				}
				continue
			}
			p := ports[n-1]
			if !p.Link && !a.wan {
				ok, err := t.yesno("No cable is plugged into "+p.Name+". Use it anyway?", false)
				if err != nil {
					return Port{}, err
				}
				if !ok {
					sig = "\x00"
					continue
				}
			}
			return p, nil
		}
	}
}

// usedNetworks lists the networks the ports are already on, so the management network can avoid them.
func usedNetworks(ports []Port) []netip.Prefix {
	var out []netip.Prefix
	for _, p := range ports {
		if pf, err := netip.ParsePrefix(p.Addr); err == nil {
			out = append(out, pf)
		}
	}
	return out
}

// askMgmtAddr asks for the management network: the port's address, then whether NopeWarden hands out
// addresses on it. The suggested address avoids every network the ports are on now (and the network the
// internet port was offered, when it has no address yet), and a typed address that overlaps one is refused,
// because the machine could not tell the two networks apart.
//
// If another DHCP server answered on this port, handing out addresses is switched off by default and the
// screen says why. It can be turned on anyway.
func (t *Term) askMgmtAddr(env *TextEnv, mgmt, wan Port) (addr string, noDHCP bool, err error) {
	var others []Port
	for _, p := range env.Ports() {
		if p.Name != mgmt.Name { // what this port is on now is replaced by the new network
			others = append(others, p)
		}
	}
	used := usedNetworks(others)
	if t.cur[0] != nil {
		t.again(env) // a clean screen: this step has several things to say, and a 24-line terminal would scroll
		t.p("  Internet (WAN)      %s%s%s\n  Your network (LAN)  %s%s%s\n", bold, wan.Name, reset, bold, mgmt.Name, reset)
	}
	lan := t.probes.wait(mgmt.Name, probeWait+3*time.Second)
	wanRes := t.probes.wait(wan.Name, probeWait+3*time.Second)
	for _, o := range wanRes.Offers { // the network the internet side is on, even before it has an address
		if n := o.Network(); n.IsValid() {
			used = append(used, n)
		}
	}
	def := SuggestMgmtAddr(used)
	if w := networkWarning(wanRes, lan, wan.Name, mgmt.Name); w != nil {
		t.p("\n")
		for _, l := range w {
			t.p("  %s%s%s\n", amber, l, reset)
		}
	}
	t.p("\n  This is the address of NopeWarden on your own network, and the\n")
	t.p("  one you open in a browser.\n\n")
	v, err := t.ask("Address", def, func(s string) error {
		p, err := ParseMgmtAddr(s)
		if err != nil {
			return err
		}
		if ClashesWith(p, used) {
			return errors.New("a port is already on a network that overlaps this one; choose a different address")
		}
		return nil
	})
	if err != nil {
		return "", false, err
	}
	p, _ := ParseMgmtAddr(v)

	// Should NopeWarden hand out addresses to computers on this network?
	t.p("\n")
	handOut := true
	switch {
	case lan.Heard():
		for _, l := range wrap(fmt.Sprintf("DHCP is off because another DHCP server (%s) answered on %s.", addrList(lan.Servers()), mgmt.Name), textWidth) {
			t.p("  %s%s%s\n", amber, l, reset)
		}
		t.p("  Two servers on one network give computers conflicting\n  addresses. You can turn it on, and change it later in setup.\n\n")
		handOut, err = t.yesno("Hand out addresses on "+mgmt.Name+" anyway?", false)
	case lan.Unsure():
		// The port already has an address, so something on this cable handed it out, but nothing answered
		// the check. A wrong "none" is the harmful mistake, so say what is known and default to off.
		for _, l := range wrap(fmt.Sprintf("DHCP is off because %s already has an address (%s) from a DHCP server that did not answer the check.", mgmt.Name, lan.HasAddress), textWidth) {
			t.p("  %s%s%s\n", amber, l, reset)
		}
		t.p("  Two servers on one network give computers conflicting\n  addresses. You can turn it on, and change it later in setup.\n\n")
		handOut, err = t.yesno("Hand out addresses on "+mgmt.Name+" anyway?", false)
	case lan.Err != nil:
		t.p("  Could not check whether another DHCP server is on %s.\n", mgmt.Name)
		t.p("  If one is, answer n. You can change this later in setup.\n\n")
		handOut, err = t.yesno("Should NopeWarden hand out addresses (DHCP) on "+mgmt.Name+"?", true)
	default:
		t.p("  No other DHCP server answered on %s.\n\n", mgmt.Name)
		handOut, err = t.yesno("Should NopeWarden hand out addresses (DHCP) on "+mgmt.Name+"?", true)
	}
	if err != nil {
		return "", false, err
	}
	return p.String(), !handOut, nil
}

// again redraws the current heading on a clean screen, so a long step does not scroll its
// first questions off a 24-line terminal.
func (t *Term) again(env *TextEnv) {
	t.banner(env, t.cur[0].(int), t.cur[1].(int), t.cur[2].(string))
}

func (t *Term) banner(env *TextEnv, step, of int, title string) {
	t.cur = [3]any{step, of, title}
	t.heading(fmtf("Installer · step %d of %d", step, of), title)
}

// heading clears the screen and draws the themed heading; prompts that follow are centred under it.
func (t *Term) heading(sub, title string) {
	sc := NewScreen(t.W, t.H)
	sc.header(sub)
	sc.mid(bold + title + reset)
	sc.blank()
	t.M = strings.Repeat(" ", max(2, (t.W-58)/2))
	t.show(sc)
	io.WriteString(t.w, t.M)
}

const steps = 4

// RunText walks through the questions and installs. It returns when the machine is about to
// reboot, when the input closes, or after a failed install the person gives up on.
func RunText(t *Term, env *TextEnv) error {
	for {
		err := textOnce(t, env)
		if err == errRestart {
			t.p("\n  Starting over.\n")
			time.Sleep(300 * time.Millisecond)
			continue
		}
		return err
	}
}

func textOnce(t *Term, env *TextEnv) error {
	// Welcome
	w := NewScreen(t.W, t.H)
	w.header("Installer")
	w.mid(bold + "Install NopeWarden on this machine" + reset)
	w.blank()
	w.mid(fg + "This erases the disk you choose. Nothing changes until you confirm." + reset)
	w.blank()
	w.mid(dim + "Enter accepts the suggestion in [brackets]   ·   Ctrl-C starts over" + reset)
	if env.Serial != "" {
		w.blank()
		w.mid(dim + "Serial console: " + env.Serial + reset)
	}
	w.blank()
	w.mid(bold + "Press Enter to begin" + reset)
	t.show(w)
	if _, err := t.readLine(true); err != nil {
		return err
	}

	t.probes = newProbeBook()

	// 0. Started in legacy (BIOS) mode: stop before anything is erased.
	if err := t.checkBootMode(env); err != nil {
		return err
	}

	// 1. The internet port and your own network port, chosen together on one screen
	wan, mp, err := t.pickBothPorts(env)
	if err != nil {
		return err
	}

	// 2. The address of NopeWarden on your own network
	mgmtAddr, noDHCP, err := t.askMgmtAddr(env, mp, wan)
	if err != nil {
		return err
	}

	// 3. Disk
	var disk Disk
	for {
		t.banner(env, 3, steps, "Where should NopeWarden be installed?")
		disks, err := env.In.Disks()
		if err != nil {
			t.p("\n  %s%v%s\n", red, err, reset)
			return err
		}
		var opts []string
		var idx []int
		for i, d := range disks {
			if d.InUse {
				continue
			}
			label := fmt.Sprintf("%-14s %s  %s", d.Path, humanSize(d.Size), strings.TrimSpace(d.Model))
			if d.Parts > 0 {
				label += fmt.Sprintf("  (%d partitions, will be erased)", d.Parts)
			}
			opts = append(opts, label)
			idx = append(idx, i)
		}
		if len(opts) == 0 {
			t.p("\n  %sNo disk to install on was found.%s\n", amber, reset)
			t.p("  The disk must be at least 4 GB, and not the USB stick you started from.\n\n")
			if hints := env.In.DiskHints(); len(hints) > 0 {
				t.p("  What this machine can see:\n")
				for _, h := range hints {
					t.p("    %s\n", h)
				}
				t.p("\n  If a controller says \"none loaded\", the system has no driver for it. If the BIOS has\n  the disk controller in RAID mode, set it to AHCI. Send these lines when asking for help.\n\n")
			}
			t.p("  Press Enter to look again. ")
			if _, err := t.readLine(true); err != nil {
				return err
			}
			continue
		}
		// No default: the disk is erased, so a stray Enter (a noisy serial line can send one) must
		// never be able to pick it. The person has to type the number.
		n, err := t.choose("Everything on the disk you choose will be erased.", opts, 0)
		if err != nil {
			return err
		}
		disk = disks[idx[n]]
		break
	}

	// 4. Confirm
	req := Request{Disk: disk.Path, MgmtPort: mp.Name, MgmtMAC: mp.MAC, WanPort: wan.Name, WanMAC: wan.MAC, MgmtAddr: mgmtAddr, NoDHCP: noDHCP}
	if env.SerialUsed != nil {
		req.Serial = env.SerialUsed()
	}
	for {
		t.banner(env, 4, steps, "Review and confirm")
		wanState := "not plugged in yet"
		if wan.Link {
			wanState = "cable connected"
		}
		t.p("  Internet     %s%s%s  %s(%s)%s\n", bold, wan.Name, reset, dim, wanState, reset)
		t.p("  Your network %s%s%s  %s(NopeWarden is at %s)%s\n", bold, mp.Name, reset, dim, strings.Split(mgmtAddr, "/")[0], reset)
		dhcpState := "NopeWarden hands out addresses"
		if noDHCP {
			dhcpState = "off, another server does it"
		}
		t.p("  Addresses    %s%s%s\n", bold, dhcpState, reset)
		t.p("  Disk         %s%s %s%s  %s(everything on it will be erased)%s\n", bold, disk.Path, humanSize(disk.Size), reset, red, reset)
		t.p("\n  To go ahead, type %s%s%s below.\n  %sAnything else cancels.%s\n\n", bold, disk.Path, reset, dim, reset)
		c, err := t.ask("Disk name", "", nil)
		if err != nil {
			return err
		}
		if c != disk.Path {
			return errRestart
		}
		req.Confirm = c
		if err := env.In.Start(req); err != nil {
			t.p("\n  %s%v%s\n\n", red, err, reset)
			t.p("  Press Enter to start over. ")
			if _, err := t.readLine(true); err != nil {
				return err
			}
			return errRestart
		}
		break
	}

	// 4. Install
	for {
		st := env.In.Status()
		n, total := 0, len(st.Steps)
		cur := ""
		for _, x := range st.Steps {
			if x.State == "done" {
				n++
			}
			if x.State == "running" {
				cur = x.Name
			}
		}
		sc := NewScreen(t.W, t.H)
		switch st.State {
		case "done":
			return finish(t, env)
		case "error":
			sc.header("Installation failed")
			sc.mid(red + "●" + reset + bold + " " + trim(st.Error, t.W-8) + reset)
			sc.blank()
			for _, l := range strings.Split(lastLines(st.Log, 5), "\n") {
				sc.mid(dim + trim(l, t.W-8) + reset)
			}
			sc.blank()
			sc.mid(fg + "Nothing more was changed. Press Enter to start over." + reset)
			t.show(sc)
			if _, err := t.readLine(true); err != nil {
				return err
			}
			return errRestart
		}
		sc.header("Installing")
		sc.mid(bar(n, total, 40))
		sc.blank()
		if cur == "" {
			cur = "Starting"
		}
		sc.mid(bold + cur + reset + dim + fmtf("   step %d of %d", min(n+1, total), total) + reset)
		sc.blank()
		sc.mid(dim + "This takes a few minutes. Do not switch the machine off." + reset)
		t.refresh(sc)
		time.Sleep(env.Poll)
	}
}

func trim(s string, n int) string {
	if n < 10 {
		n = 10
	}
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func humanSize(b int64) string {
	switch {
	case b >= 1<<40:
		return fmt.Sprintf("%.1f TB", float64(b)/(1<<40))
	default:
		return fmt.Sprintf("%d GB", b>>30)
	}
}

func lastLines(s string, n int) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, "\n")
}

// finish is the screen after a successful installation. It does not return until the machine has
// had time to restart, so the service never starts the installer over again.
func finish(t *Term, env *TextEnv) error {
	sc := NewScreen(t.W, t.H)
	sc.header("Installed")
	sc.mid(green + "●" + reset + bold + " Installation complete" + reset)
	sc.blank()
	sc.mid(bold + "Remove the USB stick now," + reset)
	sc.mid(fg + "then press Enter to restart." + reset)
	sc.blank()
	sc.mid(dim + "After it starts, this screen shows an address. Open it in a browser" + reset)
	sc.mid(dim + "on a computer plugged into the port you chose, to create your" + reset)
	sc.mid(dim + "administrator account and finish setup." + reset)
	t.show(sc)
	if _, err := t.readLine(true); err != nil {
		return err
	}
	if err := env.In.Reboot(); err != nil {
		return err
	}
	// The restart happens a moment from now, in the background. Returning here would end
	// this program before it, and the service would start the installer over again.
	r := NewScreen(t.W, t.H)
	r.header("Installed")
	r.mid(green + "●" + reset + bold + " Restarting" + reset)
	r.blank()
	r.mid(fg + "If you have not yet, take the USB stick out now." + reset)
	t.show(r)
	time.Sleep(env.restartWait())
	r = NewScreen(t.W, t.H)
	r.header("Installed")
	r.mid(amber + "●" + reset + bold + " Switch the machine off" + reset)
	r.blank()
	r.mid(fg + "It did not restart by itself. Hold the power button, take out the USB stick," + reset)
	r.mid(fg + "then switch it on again." + reset)
	t.show(r)
	time.Sleep(20 * env.restartWait()) // nothing more to do; do not start over
	return nil
}

// checkBootMode stops an installer that was started in legacy (BIOS) mode, before a disk is touched. Booting
// the stick from its UEFI: entry gives the installed system a boot the firmware will keep using. The person may
// still carry on, after being told what that means.
func (t *Term) checkBootMode(env *TextEnv) error {
	if env.In == nil || env.In.EFI == nil || env.In.EFI() {
		return nil
	}
	for {
		t.heading("Installer", "This stick was started in legacy (BIOS) mode")
		t.p("  The boot menu offers the USB stick twice: once as %sUEFI: <name of the stick>%s and once\n", bold, reset)
		t.p("  under its plain name. This time the plain name (legacy mode) was used.\n\n")
		t.p("  Restart the machine, open the boot menu, and choose the entry that starts with\n  %sUEFI:%s. If the firmware has Secure Boot on, turn it off first, or the entry may be missing.\n\n", bold, reset)
		t.p("  To install in legacy mode anyway, type %scontinue%s. Press Enter to look again.\n\n", bold, reset)
		c, err := t.ask("Answer", "", nil)
		if err != nil {
			return err
		}
		if strings.EqualFold(strings.TrimSpace(c), "continue") {
			return nil
		}
	}
}

// pickBothPorts shows every wired port once and asks for the internet port and then for the port of your own
// network. Nothing is preselected, whatever the cables say, and one port cannot be both. The list follows cables
// and adapters as they appear, but is never redrawn while an answer is being typed.
func (t *Term) pickBothPorts(env *TextEnv) (wan, lan Port, err error) {
	type lineRes struct {
		s   string
		err error
	}
	lines := make(chan lineRes, 1)
	reading := false
	read := func() {
		if reading {
			return
		}
		reading = true
		go func() { s, err := t.readLine(true); lines <- lineRes{s, err} }()
	}
	env.Refresh()
	time.Sleep(env.Settle)
	var ports []Port
	sig := "\x00"
	var chosen *Port // the internet port, once picked
	prompt := func() {
		if chosen == nil {
			t.p("  Number of the internet port: ")
		} else {
			t.p("  Number of your own network port: ")
		}
	}
	draw := func() {
		t.banner(env, 1, steps, "Which ports are the internet (WAN) and your own network (LAN)?")
		if len(ports) < 2 {
			t.p("  %sNopeWarden needs at least two network ports.%s One carries the internet, one carries\n", amber, reset)
			t.p("  your own network. This machine has %d.\n\n", len(ports))
			for i, p := range ports {
				t.p("    %d) %s\n", i+1, portLine(p))
			}
			t.p("\n  Plug in a USB network adapter. This screen updates by itself.\n")
			return
		}
		t.p("  The internet port is where your modem or internet router plugs in. It can be unplugged\n")
		t.p("  for now. Your own network port goes to your computer or a switch, not to another router.\n\n")
		for i, p := range ports {
			t.p("    %d) %s\n", i+1, portLine(p))
			if note := portNote(t.probes, p, true, ""); note != "" {
				t.p("%s\n", note)
			}
		}
		t.p("\n  %sNothing is chosen for you. A cable does not decide which port is which.%s\n", dim, reset)
		if chosen != nil {
			t.p("\n  Internet port: %s%s%s\n", bold, chosen.Name, reset)
		}
		t.p("\n")
		prompt()
	}
	tick := time.NewTicker(env.Poll)
	defer tick.Stop()
	for {
		env.Refresh()
		all := env.Ports()
		t.probes.kick(all, env.Probe)
		if s := portsSignature(all) + t.probes.signature(); s != sig && !t.typed.Load() {
			sig = s
			ports = all
			if chosen != nil { // a port that went away since it was picked means picking again
				found := false
				for _, p := range ports {
					if p.Name == chosen.Name {
						found = true
					}
				}
				if !found {
					chosen = nil
				}
			}
			draw()
		}
		read()
		select {
		case <-tick.C:
			continue
		case r := <-lines:
			reading = false
			if r.err != nil {
				return Port{}, Port{}, r.err
			}
			if len(ports) < 2 {
				continue
			}
			v, e := strconv.Atoi(strings.TrimSpace(r.s))
			if e != nil || v < 1 || v > len(ports) {
				t.p("  %sEnter one of the numbers above.%s\n", red, reset)
				prompt()
				continue
			}
			p := ports[v-1]
			if chosen == nil {
				c := p
				chosen = &c
				t.p("  Internet port: %s%s%s\n", bold, p.Name, reset)
				prompt()
				continue
			}
			if p.Name == chosen.Name {
				t.p("  %s%s is already the internet port. Choose a different one.%s\n", red, p.Name, reset)
				prompt()
				continue
			}
			if !p.Link {
				ok, e := t.yesno("No cable is plugged into "+p.Name+". Use it anyway?", false)
				if e != nil {
					return Port{}, Port{}, e
				}
				if !ok {
					sig = "\x00"
					continue
				}
			}
			return *chosen, p, nil
		}
	}
}
