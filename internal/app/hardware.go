package app

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"nopewarden/internal/api"
	"nopewarden/internal/netd"
	"nopewarden/internal/update"
)

// Temperatures and fans, read from the kernel's hardware monitor. Only what can be trusted is shown:
// the processor's temperature, the board's temperatures, and how each fan is doing. The speed a board
// reports for a fan can be off by a factor (a chip that assumes two pulses per turn on a fan that sends
// one), so no rpm is ever shown. A fan is judged against its own normal instead: what it read before at
// the same commanded speed, learned over the first minutes and kept across restarts, and what the
// fan test measured. A box with no fan chip says nothing about fans.
//
// Everything the Overview tile and the Settings card say about temperatures and fans is worded here,
// once, so the two cannot disagree.

var hwmonRoot = "/sys/class/hwmon"

// How a fan is judged. They are variables so a test can move the clock.
var (
	hwSettle     = 3 * time.Minute  // after start, nothing is decided
	hwLearn      = 10 * time.Minute // after start, a new baseline is still being learned
	hwSampleGap  = 20 * time.Second // baseline samples are taken at most this often per fan
	hwDegradeFor = 2 * time.Minute  // how long a fan must stay low before it is called degraded
	hwFailAfter  = 2 * time.Minute  // how long a fan must read zero while the board commands it, before it is failed
	hwFailAuto   = 10 * time.Minute // the same when the chip runs the fan itself, which may stop and start it on purpose
	hwRearm      = 10 * time.Minute // after a failed or degraded fan, how long it must read normally before the Logs can say it again
	hwNeedN      = 5                // samples in a speed range before it counts as a baseline
	hwLow        = 0.7              // under this share of its own normal is degraded
	hwNow        = time.Now
)

const (
	hwSetFans = "hw.fans"     // what was learned about each fan, kept across restarts
	hwSetTest = "hw.fantest"  // the last fan test
	hwSetUnit = "hw.tempunit" // C or F
)

type hwTemp struct {
	Name  string  `json:"name"`
	Kind  string  `json:"kind"` // cpu, board
	C     float64 `json:"c"`
	High  float64 `json:"high"`
	Crit  float64 `json:"crit,omitempty"`
	State string  `json:"state"` // ok, warm, hot
}

type hwFan struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Pct   int    `json:"pct"`   // the speed the board is commanding, 0 to 100, or -1 when not known
	State string `json:"state"` // operational, degraded, failed
	Tone  string `json:"tone"`  // good, warn, bad
	Word  string `json:"word"`  // Operational, Degraded, Failed
	Line  string `json:"line"`  // running at 51 %
	Test  string `json:"test,omitempty"`
	TestT string `json:"test_tone,omitempty"`
	// What the reading was made of, for the Logs. Never sent to the console.
	Raw  float64 `json:"-"` // the chip's own figure (not rpm)
	Auto bool    `json:"-"` // the chip, not the board, decides this fan's speed
}

// hwSample is one 30-second reading of a fan kept for the Logs, so a failure can be read with what
// came before it.
type hwSample struct {
	At   int64
	Raw  float64
	Pct  int
	Auto bool
	CPU  float64
}

type hwCooling struct {
	State string `json:"state"` // ok, cool, warm, hot, degraded, failed
	Tone  string `json:"tone"`
	Word  string `json:"word"`
}

type hwLastTest struct {
	At      int64  `json:"at"`
	Stopped string `json:"stopped,omitempty"`
	Note    string `json:"note,omitempty"`
}

type hwReading struct {
	Temps    []hwTemp    `json:"temps"`
	Fans     []hwFan     `json:"fans"`
	HasFans  bool        `json:"has_fans"` // a fan chip was found
	Unit     string      `json:"unit"`     // C or F
	Cooling  *hwCooling  `json:"cooling,omitempty"`
	Learning bool        `json:"learning"` // the fans' normal is still being learned
	LastTest *hwLastTest `json:"last_test,omitempty"`
}

type fanBucket struct {
	M float64 `json:"m"`
	N int     `json:"n"`
}

type hwState struct {
	mu       sync.Mutex
	start    time.Time
	loaded   bool                          // a baseline from an earlier run was loaded
	dirty    bool                          // the baseline has changed since it was saved
	seen     map[string]bool               // fans that have turned
	base     map[string]map[int]*fanBucket // per fan, per tenth of commanded speed, the normal reading
	last     map[string]time.Time          // when each fan was last sampled
	lowSince map[string]time.Time
	zeroFrom map[string]time.Time
	hot      bool
	warned   map[string]bool       // fans already reported in the Logs this episode
	okSince  map[string]time.Time  // since when a reported fan has read normally again
	flaps    map[string]int        // times a reported fan dropped out again before it had stayed normal
	ring     map[string][]hwSample // the last readings of each fan, for the Logs
	test     *hwTestSaved
	testing  bool // a test is running in the helper (the watcher is polling)
}

type hwTestFan struct {
	Key     string          `json:"key"`
	Name    string          `json:"name"`
	Points  []netd.FanPoint `json:"points"`
	Verdict string          `json:"verdict"`
	Tone    string          `json:"tone"`
}

type hwTestSaved struct {
	At      int64       `json:"at"`
	Stopped string      `json:"stopped,omitempty"`
	Fans    []hwTestFan `json:"fans"`
}

type hwSaved struct {
	Seen map[string]bool                 `json:"seen"`
	Base map[string]map[string]fanBucket `json:"base"`
}

func hwNum(path string) (float64, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	return v, err == nil
}

func hwText(path string) string {
	b, _ := os.ReadFile(path)
	return strings.TrimSpace(string(b))
}

// tempUnit is "C" or "F": how this box shows temperatures.
func (a *App) tempUnit() string {
	if a.Config != nil && a.Config.Setting(hwSetUnit, "C") == "F" {
		return "F"
	}
	return "C"
}

// tempIn converts degrees Celsius to the box's unit, rounded to a whole degree.
func (a *App) tempIn(c float64) int {
	if a.tempUnit() == "F" {
		return int(math.Round(c*9/5 + 32))
	}
	return int(math.Round(c))
}

// tempText is "30 °C" or "86 °F".
func (a *App) tempText(c float64) string {
	return fmt.Sprintf("%d °%s", a.tempIn(c), a.tempUnit())
}

// hwLoadSaved restores what was learned and the last test; called once before the first reading.
func (a *App) hwLoadSaved() {
	if a.Config == nil {
		return
	}
	a.hw.mu.Lock()
	defer a.hw.mu.Unlock()
	if raw := a.Config.Setting(hwSetFans, ""); raw != "" {
		var s hwSaved
		if json.Unmarshal([]byte(raw), &s) == nil {
			a.hw.initLocked()
			for k, v := range s.Seen {
				a.hw.seen[k] = v
			}
			for k, bs := range s.Base {
				m := map[int]*fanBucket{}
				for bk, b := range bs {
					if n, err := strconv.Atoi(bk); err == nil {
						bb := b
						m[n] = &bb
					}
				}
				a.hw.base[k] = m
			}
			a.hw.loaded = len(s.Base) > 0
		}
	}
	if raw := a.Config.Setting(hwSetTest, ""); raw != "" {
		var t hwTestSaved
		if json.Unmarshal([]byte(raw), &t) == nil {
			a.hw.test = &t
		}
	}
}

func (s *hwState) initLocked() {
	if s.seen == nil {
		s.seen = map[string]bool{}
		s.base = map[string]map[int]*fanBucket{}
		s.last = map[string]time.Time{}
		s.lowSince = map[string]time.Time{}
		s.zeroFrom = map[string]time.Time{}
		s.warned = map[string]bool{}
	}
	if s.okSince == nil {
		s.okSince = map[string]time.Time{}
		s.flaps = map[string]int{}
		s.ring = map[string][]hwSample{}
	}
}

// hwSave keeps what was learned, if it changed.
func (a *App) hwSave() {
	if a.Config == nil {
		return
	}
	a.hw.mu.Lock()
	if !a.hw.dirty {
		a.hw.mu.Unlock()
		return
	}
	s := hwSaved{Seen: map[string]bool{}, Base: map[string]map[string]fanBucket{}}
	for k, v := range a.hw.seen {
		s.Seen[k] = v
	}
	for k, m := range a.hw.base {
		out := map[string]fanBucket{}
		for b, v := range m {
			out[strconv.Itoa(b)] = *v
		}
		s.Base[k] = out
	}
	a.hw.dirty = false
	a.hw.mu.Unlock()
	b, _ := json.Marshal(s)
	a.Config.SetSetting(hwSetFans, string(b))
}

// bucket is the tenth of the commanded speed a reading belongs to (-1 when the speed is not known).
func fanBucketOf(pct int) int {
	if pct < 0 {
		return -1
	}
	return pct / 10
}

// judgeFan says how one fan is doing. raw is the chip's own figure (not rpm) and pct what the board
// commands. It also learns: while the fan is fine, each reading nudges its normal for that speed.
//
// auto says the chip runs this fan on its own (thermal cruise): the speed the board reports is then
// only what it asked for, and the chip may stop and start the fan itself, so a zero proves much less.
func (s *hwState) judgeFan(key string, raw float64, pct int, auto bool, now time.Time) string {
	s.initLocked()
	if s.start.IsZero() {
		s.start = now
	}
	up := now.Sub(s.start)
	if raw > 0 {
		if !s.seen[key] {
			s.seen[key] = true
			s.dirty = true
		}
		delete(s.zeroFrom, key)
	}
	if raw <= 0 {
		if pct == 0 { // the board has it off on purpose
			delete(s.zeroFrom, key)
			delete(s.lowSince, key)
			return "operational"
		}
		if up < hwSettle {
			return "operational"
		}
		// A zero is only evidence if the fan has been seen turning at about this speed before.
		if bk := s.base[key][fanBucketOf(pct)]; bk == nil || bk.N < hwNeedN {
			delete(s.zeroFrom, key)
			return "operational"
		}
		from, ok := s.zeroFrom[key]
		if !ok {
			s.zeroFrom[key] = now
			return "operational"
		}
		wait := hwFailAfter
		if auto {
			wait = hwFailAuto
		}
		if now.Sub(from) >= wait {
			return "failed"
		}
		return "operational"
	}
	b := fanBucketOf(pct)
	m := s.base[key]
	if m == nil {
		m = map[int]*fanBucket{}
		s.base[key] = m
	}
	bk := m[b]
	if bk != nil && bk.N >= hwNeedN && up >= hwSettle && (s.loaded || up >= hwLearn) && raw < bk.M*hwLow {
		from, ok := s.lowSince[key]
		if !ok {
			s.lowSince[key] = now
			from = now
		}
		if now.Sub(from) >= hwDegradeFor {
			return "degraded"
		}
		return "operational" // low for a short while is not a verdict yet; and it is not learned
	}
	delete(s.lowSince, key)
	if now.Sub(s.last[key]) >= hwSampleGap {
		s.last[key] = now
		if bk == nil {
			bk = &fanBucket{M: raw, N: 1}
			m[b] = bk
		} else if bk.N < 20 {
			bk.M = (bk.M*float64(bk.N) + raw) / float64(bk.N+1)
			bk.N++
		} else {
			bk.M = bk.M*0.95 + raw*0.05
		}
		s.dirty = true
	}
	return "operational"
}

// fanWords is the one place a fan's state is worded.
func fanWords(state string, pct int) (tone, word, line string) {
	at := ""
	if pct >= 0 {
		at = fmt.Sprintf("%d %%", pct)
	}
	switch state {
	case "failed":
		line = "not turning"
		if pct > 0 {
			line = "not turning, though the board asks for " + at
		}
		return "bad", "Failed", line
	case "degraded":
		line = "slower than it normally is"
		if pct > 0 {
			line = "slower than it normally is at " + at
		}
		return "warn", "Degraded", line
	}
	switch {
	case pct == 0:
		return "good", "Operational", "off, as the board has it at 0 %"
	case pct > 0:
		return "good", "Operational", "running at " + at
	}
	return "good", "Operational", "turning"
}

// readHardware reads every sensor chip once. Fans that have never turned are left out (an empty
// header).
func (a *App) readHardware() hwReading {
	r := hwReading{Unit: a.tempUnit()}
	dirs, _ := filepath.Glob(filepath.Join(hwmonRoot, "hwmon*"))
	sort.Strings(dirs)
	var board []hwTemp
	cpu := -1.0
	var cpuT []hwTemp
	now := hwNow()
	a.hw.mu.Lock()
	defer a.hw.mu.Unlock()
	a.hw.initLocked()
	for _, d := range dirs {
		chip := hwText(filepath.Join(d, "name"))
		isCPU := chip == "coretemp" || chip == "k10temp"
		ins, _ := filepath.Glob(filepath.Join(d, "temp*_input"))
		sort.Strings(ins)
		for _, f := range ins {
			v, ok := hwNum(f)
			if !ok || v <= 0 {
				continue
			}
			c := v / 1000
			base := strings.TrimSuffix(f, "_input")
			label := hwText(base + "_label")
			high, _ := hwNum(base + "_max")
			crit, _ := hwNum(base + "_crit")
			high, crit = high/1000, crit/1000
			if high < 40 || high > 130 {
				high = 80 // an unset or silly limit on the chip: use the usual one
			}
			if crit < high || crit > 140 {
				crit = 0
			}
			t := hwTemp{C: math.Round(c*10) / 10, High: high, Crit: crit, State: "ok"}
			if c >= high {
				t.State = "hot"
			} else if c >= high-10 {
				t.State = "warm"
			}
			if isCPU {
				t.Kind, t.Name = "cpu", "Processor"
				if label != "" && !strings.HasPrefix(label, "Package") {
					t.Name = "Processor " + strings.ToLower(label)
				}
				if strings.HasPrefix(label, "Package") || (label == "" && cpu < 0) {
					cpuT = append(cpuT, t)
				}
				if c > cpu {
					cpu = c
				}
				continue
			}
			t.Kind = "board"
			board = append(board, t)
		}
		fans, _ := filepath.Glob(filepath.Join(d, "fan*_input"))
		sort.Strings(fans)
		if len(fans) > 0 && !isCPU && chip != "acpitz" {
			r.HasFans = true
		}
		for _, f := range fans {
			v, ok := hwNum(f)
			if !ok {
				continue
			}
			key := chip + ":" + filepath.Base(strings.TrimSuffix(f, "_input"))
			n := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "fan"), "_input")
			pct := -1
			auto := false
			if p, ok := hwNum(filepath.Join(d, "pwm"+n)); ok {
				pct = int(math.Round(p * 100 / 255))
				if en, ok := hwNum(filepath.Join(d, "pwm"+n+"_enable")); ok {
					if en == 0 {
						pct = 100 // the board has speed control off: full speed
					}
					auto = en >= 2 // 1 is manual; 2 and above are the chip's own modes
				}
				if pct < 0 {
					pct = 0
				}
				if pct > 100 {
					pct = 100
				}
			}
			state := a.hw.judgeFan(key, v, pct, auto, now)
			if !a.hw.seen[key] {
				continue // an empty header: never turned
			}
			tone, word, line := fanWords(state, pct)
			fan := hwFan{Key: key, Name: "Fan " + n, Pct: pct, State: state, Tone: tone, Word: word, Line: line, Raw: v, Auto: auto}
			if a.hw.test != nil {
				for _, tf := range a.hw.test.Fans {
					if tf.Key == key {
						fan.Test, fan.TestT = tf.Verdict, tf.Tone
					}
				}
			}
			r.Fans = append(r.Fans, fan)
		}
	}
	if len(cpuT) > 0 {
		r.Temps = append(r.Temps, cpuT[0])
	} else if cpu > 0 {
		r.Temps = append(r.Temps, hwTemp{Name: "Processor", Kind: "cpu", C: math.Round(cpu*10) / 10, High: 80, State: "ok"})
	}
	// Board sensors: those far below the processor are not on anything warm, so they are left out
	// first and the rest are numbered in order, so the numbers never skip.
	n := 0
	for _, t := range board {
		if cpu > 0 && t.C < cpu-10 {
			continue
		}
		n++
		t.Name = fmt.Sprintf("Board %d", n)
		r.Temps = append(r.Temps, t)
	}
	if r.Temps == nil {
		r.Temps = []hwTemp{}
	}
	if r.Fans == nil {
		r.Fans = []hwFan{}
	}
	if !a.hw.start.IsZero() {
		up := now.Sub(a.hw.start)
		r.Learning = r.HasFans && len(r.Fans) > 0 && !a.hw.loaded && up < hwLearn
	}
	r.Cooling = hwCoolingOf(r)
	if a.hw.test != nil {
		lt := &hwLastTest{At: a.hw.test.At, Stopped: a.hw.test.Stopped}
		for _, f := range a.hw.test.Fans {
			if f.Tone == "bad" || f.Tone == "warn" {
				lt.Note = "At least one fan did not respond as it should; see below."
			}
		}
		r.LastTest = lt
	}
	return r
}

// hwCoolingOf is the one-line verdict on cooling that the tile's tag shows.
func hwCoolingOf(r hwReading) *hwCooling {
	var cpu *hwTemp
	for i := range r.Temps {
		if r.Temps[i].Kind == "cpu" {
			cpu = &r.Temps[i]
			break
		}
	}
	failed, degraded := 0, 0
	for _, f := range r.Fans {
		switch f.State {
		case "failed":
			failed++
		case "degraded":
			degraded++
		}
	}
	switch {
	case failed > 0:
		return &hwCooling{State: "failed", Tone: "bad", Word: "Cooling failed"}
	case degraded > 0:
		return &hwCooling{State: "degraded", Tone: "warn", Word: "Cooling degraded"}
	case cpu != nil && cpu.State == "hot":
		return &hwCooling{State: "hot", Tone: "bad", Word: "Check cooling"}
	case cpu != nil && cpu.State == "warm":
		return &hwCooling{State: "warm", Tone: "warn", Word: "Check cooling"}
	case len(r.Fans) > 0:
		return &hwCooling{State: "ok", Tone: "good", Word: "Cooling is fine"}
	case cpu != nil:
		return &hwCooling{State: "cool", Tone: "good", Word: "Cool"}
	}
	return nil
}

// hwLoop loads the sensor drivers once, then watches: a hot processor or a failed or degraded fan is
// said once in the events and again only after it has recovered.
func (a *App) hwLoop(ctx context.Context) {
	a.hwLoadSaved()
	if a.Net != nil {
		a.Net.HwLoad()
	}
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	saved := time.Now()
	for {
		r := a.readHardware()
		a.hwWatch(r)
		if time.Since(saved) > 5*time.Minute {
			a.hwSave()
			saved = time.Now()
		}
		select {
		case <-ctx.Done():
			a.hwSave()
			return
		case <-t.C:
		}
	}
}

func (a *App) hwWatch(r hwReading) {
	for _, s := range a.hwDecide(r, hwNow()) {
		a.event("system", "warning", s[0], s[1])
	}
}

// fanEvidence says in plain words what a fan's readings were, so an event in the Logs can be checked
// against what the chip really reported.
func (a *App) fanEvidence(f hwFan, cpuC float64, ring []hwSample) string {
	mode := "the board sets its speed"
	if f.Auto {
		mode = "the chip runs it by itself, so it may stop and start the fan on purpose"
	}
	cmd := "not known"
	if f.Pct >= 0 {
		cmd = fmt.Sprintf("%d %%", f.Pct)
	}
	out := fmt.Sprintf(" What it read: the chip's figure was %.0f (never a true speed) when the board asked for %s; %s.", f.Raw, cmd, mode)
	if cpuC > 0 {
		out += " Processor " + a.tempText(cpuC) + "."
	}
	if n := len(ring); n > 0 {
		from := 0
		if n > 8 {
			from = n - 8
		}
		var parts []string
		for _, x := range ring[from:] {
			parts = append(parts, fmt.Sprintf("%s %.0f", time.Unix(x.At, 0).Format("15:04"), x.Raw))
		}
		out += " Recent readings: " + strings.Join(parts, ", ") + "."
	}
	return out
}

// hwDecide works out what to say in the Logs for this reading. A failed or degraded fan is said once;
// it can be said again only after it has read normally for hwRearm, so a fan that keeps dropping out
// is one entry (and, the third time, one that says so), not one every time.
func (a *App) hwDecide(r hwReading, now time.Time) [][2]string {
	a.hw.mu.Lock()
	defer a.hw.mu.Unlock()
	a.hw.initLocked()
	var say [][2]string
	hot, cool := false, true
	var cpu *hwTemp
	for i, t := range r.Temps {
		if t.Kind == "cpu" {
			cpu = &r.Temps[i]
		}
		if t.Kind == "cpu" && t.State == "hot" {
			hot = true
		}
		if t.Kind == "cpu" && t.C > t.High-5 {
			cool = false
		}
	}
	if hot && !a.hw.hot && cpu != nil {
		a.hw.hot = true
		say = append(say, [2]string{"The processor is running hot", a.tempText(cpu.C) + ". It slows itself down near its limit; check the fans and the room."})
	} else if a.hw.hot && cool {
		a.hw.hot = false
	}
	cpuC := 0.0
	if cpu != nil {
		cpuC = cpu.C
	}
	for _, f := range r.Fans {
		ring := append(a.hw.ring[f.Key], hwSample{At: now.Unix(), Raw: f.Raw, Pct: f.Pct, Auto: f.Auto, CPU: cpuC})
		if len(ring) > 40 {
			ring = ring[len(ring)-40:]
		}
		a.hw.ring[f.Key] = ring
		if f.State == "operational" {
			if a.hw.warned[f.Key] {
				if _, ok := a.hw.okSince[f.Key]; !ok {
					a.hw.okSince[f.Key] = now
				}
				if now.Sub(a.hw.okSince[f.Key]) >= hwRearm {
					delete(a.hw.warned, f.Key)
					delete(a.hw.okSince, f.Key)
					delete(a.hw.flaps, f.Key)
				}
			}
			continue
		}
		if a.hw.warned[f.Key] {
			// Already said. If it had read normally in between, it has dropped out again.
			if _, back := a.hw.okSince[f.Key]; back {
				delete(a.hw.okSince, f.Key)
				a.hw.flaps[f.Key]++
				if a.hw.flaps[f.Key] == 2 {
					say = append(say, [2]string{f.Name + " keeps dropping out", "It has read zero or slow again before it stayed normal for " + hwRearm.String() + ". Until it has stayed normal that long this is not said again. It may be a loose connection, a fan the chip stops by itself, or a sensor that reads unreliably." + a.fanEvidence(f, cpuC, ring)})
				}
			}
			continue
		}
		a.hw.warned[f.Key] = true
		if f.State == "failed" {
			say = append(say, [2]string{f.Name + " has failed", "It was turning and now reads zero while the board asks it to run. Check it is plugged in and not blocked." + a.fanEvidence(f, cpuC, ring)})
		} else {
			say = append(say, [2]string{f.Name + " is running slower than normal", "It is turning, but slower than it did before at the same speed. It may be clogged with dust or wearing out." + a.fanEvidence(f, cpuC, ring)})
		}
	}
	return say
}

// cpuTemp is the processor temperature in degrees Celsius for the front panel, or 0 when unknown.
func (a *App) cpuTemp() int {
	for _, t := range a.readHardware().Temps {
		if t.Kind == "cpu" {
			return int(math.Round(t.C))
		}
	}
	return 0
}

// fanVerdict reads a test's points: does the fan follow the board's speed, does it stall low.
func fanVerdict(pts, prev []netd.FanPoint) (verdict, tone string) {
	if len(pts) < 3 {
		return "No result", "warn"
	}
	maxRaw := 0.0
	for _, p := range pts {
		if p.Raw > maxRaw {
			maxRaw = p.Raw
		}
	}
	switch {
	case maxRaw == 0:
		return "Did not turn at any speed", "bad"
	case pts[0].Raw == 0 && pts[1].Raw == 0:
		return fmt.Sprintf("Did not turn until above %d %%", pts[1].Pct), "bad"
	case pts[0].Raw == 0:
		return fmt.Sprintf("Stalls at low speed (does not turn at %d %%)", pts[0].Pct), "warn"
	case maxRaw < pts[0].Raw*1.2:
		return "Does not change speed: it may be a fixed-speed fan", "warn"
	}
	if len(prev) == len(pts) {
		sum, n := 0.0, 0
		for i := range pts {
			if prev[i].Raw > 0 {
				sum += pts[i].Raw / prev[i].Raw
				n++
			}
		}
		if n > 0 && sum/float64(n) < 0.8 {
			return "Slower than in the last test", "warn"
		}
	}
	return "Responds normally", "good"
}

// hwFinishTest stores a finished test: the verdicts, and the fans' normal from what was measured.
func (a *App) hwFinishTest(st netd.FanTestStatus, user string) {
	a.hw.mu.Lock()
	a.hw.initLocked()
	saved := &hwTestSaved{At: st.Finished, Stopped: st.Stopped}
	var bad int
	for _, f := range st.Fans {
		var prev []netd.FanPoint
		if a.hw.test != nil {
			for _, p := range a.hw.test.Fans {
				if p.Key == f.Key {
					prev = p.Points
				}
			}
		}
		v, tone := fanVerdict(f.Points, prev)
		if st.Stopped != "" && len(f.Points) < len(fanTestPct()) {
			v, tone = "No result: the test stopped early", "warn"
		}
		if tone != "good" {
			bad++
		}
		saved.Fans = append(saved.Fans, hwTestFan{Key: f.Key, Name: f.Name, Points: f.Points, Verdict: v, Tone: tone})
		if st.Stopped == "" && tone != "bad" {
			// What the fan did across the whole range becomes its normal, straight away.
			m := a.hw.base[f.Key]
			if m == nil {
				m = map[int]*fanBucket{}
				a.hw.base[f.Key] = m
			}
			for _, p := range f.Points {
				if p.Raw > 0 {
					m[fanBucketOf(p.Pct)] = &fanBucket{M: p.Raw, N: 8}
				}
			}
			a.hw.seen[f.Key] = true
			a.hw.dirty = true
			a.hw.loaded = true // measured, so there is no waiting to learn
			delete(a.hw.lowSince, f.Key)
		}
	}
	a.hw.test = saved
	a.hw.mu.Unlock()
	if a.Config != nil {
		b, _ := json.Marshal(saved)
		a.Config.SetSetting(hwSetTest, string(b))
	}
	a.hwSave()
	switch {
	case st.Stopped != "":
		a.event(user, "warning", "The fan test ended early", "It stopped because "+st.Stopped+". The board has the fans back.")
	case bad > 0:
		a.event(user, "warning", "Fan test finished", fmt.Sprintf("%d fan(s) did not respond as they should. See Settings, Hardware.", bad))
	default:
		a.event(user, "info", "Fan test finished", "Every fan responded normally.")
	}
}

func (a *App) registerHardwareRoutes() {
	a.API.Handle("GET /api/hardware", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		api.JSON(w, 200, a.readHardware())
	})
	a.API.HandleAdmin("PUT /api/hardware/unit", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		var in struct {
			Unit string `json:"unit"`
		}
		if !api.Decode(w, r, &in) {
			return
		}
		if in.Unit != "C" && in.Unit != "F" {
			api.Error(w, http.StatusBadRequest, "choose Celsius or Fahrenheit")
			return
		}
		a.Config.SetSetting(hwSetUnit, in.Unit)
		ok(w)
	})
	a.API.Handle("GET /api/hardware/fantest", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		st := netd.FanTestStatus{}
		if a.Net != nil {
			st = a.Net.FanTestState()
		}
		api.JSON(w, 200, map[string]any{"running": st.Running, "step": st.Step, "steps": st.Steps, "pct": st.Pct, "cpu": st.CPU, "stopped": st.Stopped, "done": st.Done})
	})
	a.API.HandleAdmin("POST /api/hardware/fantest", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		if a.Net == nil {
			fail(w, errNoHelper)
			return
		}
		if st := update.ReadState(a.updateState()); st != "idle" {
			api.Error(w, http.StatusConflict, "an update is running ("+st+"); wait for it to finish")
			return
		}
		a.hw.mu.Lock()
		busy := a.hw.testing
		a.hw.mu.Unlock()
		if busy {
			api.Error(w, http.StatusConflict, "a fan test is already running")
			return
		}
		if err := a.Net.FanTestStart(); err != nil {
			fail(w, err)
			return
		}
		a.hw.mu.Lock()
		a.hw.testing = true
		a.hw.mu.Unlock()
		a.event(c.User.Username, "info", "Started the fan test", "The fans run from their lowest speed to full speed for about a minute, then the board takes them back.")
		go a.hwWatchTest(c.User.Username)
		ok(w)
	})
	a.API.HandleAdmin("POST /api/hardware/fantest/stop", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		if a.Net == nil {
			fail(w, errNoHelper)
			return
		}
		a.Net.FanTestAbort()
		ok(w)
	})
}

// hwWatchTest waits for the helper's test to end, then stores what it found.
func (a *App) hwWatchTest(user string) {
	defer func() {
		a.hw.mu.Lock()
		a.hw.testing = false
		a.hw.mu.Unlock()
	}()
	deadline := time.Now().Add(5 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(time.Second)
		st := a.Net.FanTestState()
		if st.Done && !st.Running {
			a.hwFinishTest(st, user)
			return
		}
	}
	a.Net.FanTestAbort()
	a.event(user, "warning", "The fan test took too long", "It was stopped and the board has the fans back.")
}

// fanTestPct is how many points a complete test has.
func fanTestPct() []int { return []int{0, 25, 50, 75, 100} }
