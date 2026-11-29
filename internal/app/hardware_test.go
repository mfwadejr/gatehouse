package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nopewarden/internal/netd"
)

func hwWrite(t *testing.T, root, dir string, files map[string]string) {
	t.Helper()
	d := filepath.Join(root, dir)
	os.MkdirAll(d, 0o755)
	for n, v := range files {
		os.WriteFile(filepath.Join(d, n), []byte(v+"\n"), 0o644)
	}
}

// The reading from the real box: coretemp, the board's ACPI zones and a Winbond chip with stray alarms,
// an odd cold sensor, working fans and empty headers.
func TestHardwareReading(t *testing.T) {
	root := t.TempDir()
	old := hwmonRoot
	hwmonRoot = root
	defer func() { hwmonRoot = old }()
	hwWrite(t, root, "hwmon0", map[string]string{"name": "acpitz", "temp1_input": "27800", "temp2_input": "29800"})
	hwWrite(t, root, "hwmon1", map[string]string{"name": "coretemp", "temp1_input": "30000", "temp1_label": "Package id 0", "temp1_max": "80000", "temp1_crit": "100000",
		"temp2_input": "30000", "temp2_label": "Core 0", "temp3_input": "31000", "temp3_label": "Core 1"})
	hwWrite(t, root, "hwmon2", map[string]string{"name": "w83627dhg", "temp1_input": "31000", "temp1_max": "15000", "temp2_input": "17500", "temp2_max": "80000", "temp3_input": "31500",
		"fan1_input": "11250", "fan2_input": "0", "fan3_input": "10227", "in0_input": "1750"})
	a := &App{}
	r := a.readHardware()
	if !r.HasFans {
		t.Fatal("a fan chip was not noticed")
	}
	var cpu, board int
	for _, x := range r.Temps {
		if x.Kind == "cpu" {
			cpu++
			if x.C != 30 || x.High != 80 || x.Crit != 100 {
				t.Fatalf("processor: %+v", x)
			}
		} else {
			board++
			if x.C < 20 {
				t.Fatalf("a cold sensor was shown: %+v", x)
			}
			if x.High != 80 { // the chip's 15 degree limit is an unset default
				t.Fatalf("board limit: %+v", x)
			}
		}
	}
	if cpu != 1 || board != 4 {
		t.Fatalf("temps cpu=%d board=%d: %+v", cpu, board, r.Temps)
	}
	if len(r.Fans) != 2 { // the fan reading zero that never turned is an empty header
		t.Fatalf("fans: %+v", r.Fans)
	}
	// Board sensors are numbered in order once the cold one is dropped: no number is skipped.
	names := ""
	for _, x := range r.Temps {
		if x.Kind == "board" {
			names += x.Name + ","
		}
	}
	if names != "Board 1,Board 2,Board 3,Board 4," {
		t.Fatalf("board names: %s", names)
	}
}

func hwClock(t *testing.T) (set func(time.Duration), restore func()) {
	old := hwNow
	base := time.Unix(1_800_000_000, 0)
	cur := base
	hwNow = func() time.Time { return cur }
	return func(d time.Duration) { cur = base.Add(d) }, func() { hwNow = old }
}

// A fan is judged against its own normal at the same commanded speed: no rpm is shown, the speed the
// board asks for is, and the verdict is Operational, Degraded or Failed.
func TestHardwareFanStates(t *testing.T) {
	root := t.TempDir()
	old := hwmonRoot
	hwmonRoot = root
	defer func() { hwmonRoot = old }()
	at, restore := hwClock(t)
	defer restore()
	fan := func(raw, pwm string) {
		hwWrite(t, root, "hwmon0", map[string]string{"name": "coretemp", "temp1_input": "30000", "temp1_label": "Package id 0"})
		hwWrite(t, root, "hwmon1", map[string]string{"name": "w83627dhg", "temp1_input": "31000",
			"fan1_input": raw, "pwm1": pwm, "pwm1_enable": "2", "fan3_input": "0", "pwm3": "130", "pwm3_enable": "2"})
	}
	a := &App{}
	state := func() hwFan {
		r := a.readHardware()
		if len(r.Fans) != 1 {
			t.Fatalf("an empty header should be hidden: %+v", r.Fans)
		}
		return r.Fans[0]
	}
	// Learning: every 30 seconds for twelve minutes at 51 % (pwm 130) and about 11000.
	for s := 0; s <= 12*60; s += 30 {
		at(time.Duration(s) * time.Second)
		fan("11000", "130")
		if f := state(); f.State != "operational" || f.Line != "running at 51 %" || f.Pct != 51 {
			t.Fatalf("t=%d %+v", s, f)
		}
	}
	b, _ := json.Marshal(a.readHardware())
	if strings.Contains(string(b), "rpm") {
		t.Fatalf("rpm leaked into the reading: %s", b)
	}
	// Slow, but only briefly: not a verdict yet.
	at(13 * time.Minute)
	fan("6000", "130")
	if f := state(); f.State != "operational" {
		t.Fatalf("%+v", f)
	}
	// Still slow two minutes later: degraded, with the wording and the cooling tag.
	at(15*time.Minute + 5*time.Second)
	fan("6000", "130")
	f := state()
	if f.State != "degraded" || f.Word != "Degraded" || f.Tone != "warn" || !strings.Contains(f.Line, "slower than it normally is at 51 %") {
		t.Fatalf("%+v", f)
	}
	if c := a.readHardware().Cooling; c == nil || c.Word != "Cooling degraded" {
		t.Fatalf("%+v", c)
	}
	// It recovers: operational again, and the Logs warning can come back next time.
	at(16 * time.Minute)
	fan("11100", "130")
	if f := state(); f.State != "operational" {
		t.Fatalf("%+v", f)
	}
	// The board asks for speed and the fan reads zero: failed after a short wait, not at once.
	at(17 * time.Minute)
	fan("0", "130")
	if f := state(); f.State != "operational" {
		t.Fatalf("a single zero reading is not a failure: %+v", f)
	}
	at(17*time.Minute + 25*time.Second)
	fan("0", "130")
	f = state()
	if f.State != "failed" || f.Word != "Failed" || f.Tone != "bad" {
		t.Fatalf("%+v", f)
	}
	if c := a.readHardware().Cooling; c == nil || c.Word != "Cooling failed" {
		t.Fatalf("%+v", c)
	}
	// A fan the board has switched off (0 %) is not failed.
	at(18 * time.Minute)
	fan("0", "0")
	if f := state(); f.State != "operational" || !strings.Contains(f.Line, "off") {
		t.Fatalf("%+v", f)
	}
}

// Nothing is decided in the first minutes after a restart: fans are still spinning up.
func TestHardwareSettles(t *testing.T) {
	root := t.TempDir()
	old := hwmonRoot
	hwmonRoot = root
	defer func() { hwmonRoot = old }()
	at, restore := hwClock(t)
	defer restore()
	a := &App{}
	a.hw.seen = map[string]bool{"w83627dhg:fan1": true}
	for _, s := range []int{0, 30, 60, 90, 120} {
		at(time.Duration(s) * time.Second)
		hwWrite(t, root, "hwmon0", map[string]string{"name": "w83627dhg", "fan1_input": "0", "pwm1": "200"})
		if f := a.readHardware().Fans[0]; f.State != "operational" {
			t.Fatalf("t=%d decided too early: %+v", s, f)
		}
	}
}

// The test's points tell a fan that responds from one that stalls or does not follow the board, and a
// finished test becomes each fan's normal straight away.
func TestFanVerdictAndSeed(t *testing.T) {
	pts := func(v ...float64) []netd.FanPoint {
		out := make([]netd.FanPoint, len(v))
		for i, x := range v {
			out[i] = netd.FanPoint{Pct: []int{6, 25, 50, 75, 100}[i], Raw: x}
		}
		return out
	}
	cases := []struct {
		p, prev  []netd.FanPoint
		contains string
		tone     string
	}{
		{pts(4000, 7000, 9000, 10500, 12000), nil, "Responds normally", "good"},
		{pts(0, 7000, 9000, 10500, 12000), nil, "Stalls at low speed", "warn"},
		{pts(0, 0, 9000, 10500, 12000), nil, "until above 25", "bad"},
		{pts(0, 0, 0, 0, 0), nil, "any speed", "bad"},
		{pts(9000, 9100, 9000, 9200, 9100), nil, "Does not change speed", "warn"},
		{pts(3000, 5000, 6500, 7500, 8500), pts(4000, 7000, 9000, 10500, 12000), "Slower than in the last test", "warn"},
	}
	for i, c := range cases {
		v, tone := fanVerdict(c.p, c.prev)
		if !strings.Contains(v, c.contains) || tone != c.tone {
			t.Fatalf("case %d: %q %q", i, v, tone)
		}
	}
	root := t.TempDir()
	old := hwmonRoot
	hwmonRoot = root
	defer func() { hwmonRoot = old }()
	at, restore := hwClock(t)
	defer restore()
	a := &App{}
	st := netd.FanTestStatus{Done: true, Finished: 1_800_000_000, Fans: []netd.FanTestFan{{Key: "w83627dhg:fan1", Name: "Fan 1", Points: pts(4000, 7000, 9000, 10500, 12000)}}}
	a.hwFinishTest(st, "tester")
	// Straight away: a reading far below the tested figure at 50 % is slow once the wait is over.
	for s := 0; s <= 6*60; s += 30 {
		at(time.Duration(s) * time.Second)
		hwWrite(t, root, "hwmon0", map[string]string{"name": "w83627dhg", "fan1_input": "5000", "pwm1": "128", "pwm1_enable": "2"})
		a.readHardware()
	}
	at(7 * time.Minute)
	f := a.readHardware().Fans[0]
	if f.State != "degraded" || f.Test != "Responds normally" || f.TestT != "good" {
		t.Fatalf("%+v", f)
	}
}

// The tile and the Settings card both draw straight from this reading, so what they say is one thing:
// every fan's tone, word and line come from fanWords, and the cooling tag from hwCoolingOf.
func TestHardwareTileAndCardAgree(t *testing.T) {
	for _, st := range []string{"operational", "degraded", "failed"} {
		for _, pct := range []int{-1, 0, 51} {
			tone, word, line := fanWords(st, pct)
			if tone == "" || word == "" || line == "" || strings.Contains(strings.ToLower(line), "rpm") {
				t.Fatalf("%s %d: %q %q %q", st, pct, tone, word, line)
			}
		}
	}
	r := hwReading{Temps: []hwTemp{{Kind: "cpu", C: 30, High: 80, State: "ok"}}, Fans: []hwFan{{State: "operational"}, {State: "degraded"}}}
	if c := hwCoolingOf(r); c.Word != "Cooling degraded" {
		t.Fatalf("%+v", c)
	}
	r.Fans[1].State = "failed"
	if c := hwCoolingOf(r); c.Word != "Cooling failed" {
		t.Fatalf("%+v", c)
	}
	r.Fans = r.Fans[:1]
	if c := hwCoolingOf(r); c.Word != "Cooling is fine" {
		t.Fatalf("%+v", c)
	}
	r.Temps[0].State = "warm"
	if c := hwCoolingOf(r); c.Word != "Check cooling" {
		t.Fatalf("%+v", c)
	}
}

// The unit is one box-wide setting and the Logs message, the front panel and the card all follow it.
func TestHardwareUnit(t *testing.T) {
	a := &App{}
	if a.tempText(30) != "30 °C" {
		t.Fatal(a.tempText(30))
	}
}

// With no fan chip nothing about fans appears; with no sensors at all the reading is empty.
func TestHardwareWithoutFanChip(t *testing.T) {
	root := t.TempDir()
	old := hwmonRoot
	hwmonRoot = root
	defer func() { hwmonRoot = old }()
	hwWrite(t, root, "hwmon0", map[string]string{"name": "coretemp", "temp1_input": "45000", "temp1_label": "Package id 0"})
	r := (&App{}).readHardware()
	if r.HasFans || len(r.Fans) != 0 || len(r.Temps) != 1 {
		t.Fatalf("%+v", r)
	}
	os.RemoveAll(filepath.Join(root, "hwmon0"))
	r = (&App{}).readHardware()
	if len(r.Temps) != 0 || len(r.Fans) != 0 {
		t.Fatalf("%+v", r)
	}
}
