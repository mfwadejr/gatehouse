package netd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fanTree(t *testing.T, cpu string) (root string, rd func(string) string) {
	t.Helper()
	root = t.TempDir()
	w := func(d, n, v string) {
		os.MkdirAll(filepath.Join(root, d), 0o755)
		os.WriteFile(filepath.Join(root, d, n), []byte(v+"\n"), 0o644)
	}
	w("hwmon0", "name", "coretemp")
	w("hwmon0", "temp1_input", cpu)
	w("hwmon1", "name", "w83627dhg")
	w("hwmon1", "fan1_input", "11000")
	w("hwmon1", "pwm1", "130")
	w("hwmon1", "pwm1_enable", "2")
	w("hwmon1", "pwm1_start_output", "15")
	w("hwmon1", "fan2_input", "0") // an empty header
	w("hwmon1", "pwm2", "130")
	w("hwmon1", "pwm2_enable", "2")
	return root, func(p string) string {
		b, _ := os.ReadFile(filepath.Join(root, p))
		return strings.TrimSpace(string(b))
	}
}

func fanFast(t *testing.T, root string) {
	old := []any{fanHwmon, fanTestTick, fanTestFirst, fanTestHold}
	fanHwmon, fanTestTick, fanTestFirst, fanTestHold = root, time.Millisecond, 4, 4
	t.Cleanup(func() {
		fanHwmon, fanTestTick, fanTestFirst, fanTestHold = old[0].(string), old[1].(time.Duration), old[2].(int), old[3].(int)
	})
	fantest.Lock()
	fantest.st = FanTestStatus{}
	fantest.Unlock()
}

func fanWait(t *testing.T, s *Service) FanTestStatus {
	t.Helper()
	for i := 0; i < 2000; i++ {
		if st := s.FanTestState(); st.Done {
			return st
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("the test did not finish")
	return FanTestStatus{}
}

// The test steps every controllable fan through the range, ignores the empty header, and hands the
// board its own settings back afterwards.
func TestFanTestRampAndRestore(t *testing.T) {
	root, rd := fanTree(t, "32000")
	fanFast(t, root)
	s := &Service{StateDir: t.TempDir()}
	if err := s.FanTestStart(); err != nil {
		t.Fatal(err)
	}
	if err := s.FanTestStart(); err == nil {
		t.Fatal("a second test must not start while one runs")
	}
	if rd("hwmon1/pwm1_enable") != "1" {
		t.Fatal("the fan was not taken into manual control")
	}
	st := fanWait(t, s)
	if st.Stopped != "" || len(st.Fans) != 1 || len(st.Fans[0].Points) != 5 {
		t.Fatalf("%+v", st)
	}
	if got := []int{st.Fans[0].Points[1].Pct, st.Fans[0].Points[4].Pct}; got[0] != 25 || got[1] != 100 {
		t.Fatalf("%v", got)
	}
	if rd("hwmon1/pwm1_enable") != "2" || rd("hwmon1/pwm1") != "130" {
		t.Fatalf("the board's own settings were not restored: %s %s", rd("hwmon1/pwm1_enable"), rd("hwmon1/pwm1"))
	}
	if _, err := os.Stat(filepath.Join(s.StateDir, fanRestoreFile)); err == nil {
		t.Fatal("the saved settings should be gone once restored")
	}
}

// A hot or climbing processor ends the test at once, the fans are sent to full speed first, and the
// board gets control back.
func TestFanTestGuard(t *testing.T) {
	root, rd := fanTree(t, "32000")
	fanFast(t, root)
	s := &Service{StateDir: t.TempDir()}
	if err := s.FanTestStart(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	// Replace the file in one step: writing it in place can be caught half-written (empty) by the test's
	// reader, which looks like an unreadable sensor.
	tmp := filepath.Join(root, "hwmon0", "temp1_input.new")
	os.WriteFile(tmp, []byte("47000\n"), 0o644)
	os.Rename(tmp, filepath.Join(root, "hwmon0", "temp1_input")) // up 15 degrees
	st := fanWait(t, s)
	if !strings.Contains(st.Stopped, "rose by") {
		t.Fatalf("%+v", st)
	}
	if rd("hwmon1/pwm1_enable") != "2" {
		t.Fatal("the board did not get the fans back")
	}
}

func TestFanTestRefuses(t *testing.T) {
	root, _ := fanTree(t, "55000")
	fanFast(t, root)
	s := &Service{StateDir: t.TempDir()}
	if err := s.FanTestStart(); err == nil || !strings.Contains(err.Error(), "cool") {
		t.Fatalf("a warm processor must refuse: %v", err)
	}
	os.WriteFile(filepath.Join(root, "hwmon0", "temp1_input"), []byte("0\n"), 0o644)
	if err := s.FanTestStart(); err == nil || !strings.Contains(err.Error(), "cannot be read") {
		t.Fatalf("an unreadable processor temperature must refuse: %v", err)
	}
}

// A test cut short by a restart is undone on the next start.
func TestFanTestRecover(t *testing.T) {
	root, rd := fanTree(t, "32000")
	fanFast(t, root)
	s := &Service{StateDir: t.TempDir()}
	os.WriteFile(filepath.Join(s.StateDir, fanRestoreFile), []byte(`[{"pwm":"130","enable":"2","pwm_file":"`+filepath.Join(root, "hwmon1", "pwm1")+`","enable_file":"`+filepath.Join(root, "hwmon1", "pwm1_enable")+`"}]`), 0o600)
	os.WriteFile(filepath.Join(root, "hwmon1", "pwm1_enable"), []byte("1\n"), 0o644)
	os.WriteFile(filepath.Join(root, "hwmon1", "pwm1"), []byte("15\n"), 0o644)
	s.FanTestRecover()
	if rd("hwmon1/pwm1_enable") != "2" || rd("hwmon1/pwm1") != "130" {
		t.Fatal("not restored")
	}
}
