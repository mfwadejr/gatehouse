package netd

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The fan test. The board normally decides how fast each fan runs. The test takes over for about a
// minute, runs every fan it can control from the board's lowest running speed up to full speed, writes
// down how each one responds, and hands control back to the board. The processor's temperature is
// watched every second: if it climbs the test stops, the fans go to full speed and the board takes
// over again. What the board was doing before is saved to a file first, so a crash or a restart in the
// middle puts it back on the next start. The result is a relative picture of each fan (does it speed
// up, does it stall at low speed), not a true speed: the speed a board reports can be off by a factor.

var (
	fanHwmon     = "/sys/class/hwmon"
	fanTestTick  = time.Second
	fanTestFirst = 14 // seconds at the lowest speed: the fan has to spin down first
	fanTestHold  = 10 // seconds at each other speed
	fanTestMaxC  = 60.0
	fanTestRise  = 10.0
	fanTestStart = 50.0 // refuse to start above this
	fanTestPct   = []int{0, 25, 50, 75, 100}
)

const fanRestoreFile = "fantest.restore"

// FanPoint is what one fan read at one commanded speed (Raw is the chip's own figure, not rpm).
type FanPoint struct {
	Pct int     `json:"pct"`
	Raw float64 `json:"raw"`
}

// FanTestFan is one fan's response over the test.
type FanTestFan struct {
	Key    string     `json:"key"`
	Name   string     `json:"name"`
	Points []FanPoint `json:"points"`
}

// FanTestStatus is the test as it is now, or as it ended.
type FanTestStatus struct {
	Running  bool         `json:"running"`
	Step     int          `json:"step"`
	Steps    int          `json:"steps"`
	Pct      int          `json:"pct"`
	Done     bool         `json:"done"`
	Stopped  string       `json:"stopped,omitempty"` // why it ended early
	Error    string       `json:"error,omitempty"`
	CPU      float64      `json:"cpu"`
	Fans     []FanTestFan `json:"fans"`
	Finished int64        `json:"finished"`
}

type fanCtl struct {
	dir, n, key, name string
	pwm, enable       string
	origPWM, origEn   string
	lowest            int
}

var fantest struct {
	sync.Mutex
	st    FanTestStatus
	abort chan struct{}
}

func fanNum(path string) (float64, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	return v, err == nil
}

func fanText(path string) string {
	b, _ := os.ReadFile(path)
	return strings.TrimSpace(string(b))
}

// fanCPUTemp is the hottest processor reading in degrees, or 0 when there is none.
func fanCPUTemp() float64 {
	dirs, _ := filepath.Glob(filepath.Join(fanHwmon, "hwmon*"))
	best := 0.0
	for _, d := range dirs {
		chip := fanText(filepath.Join(d, "name"))
		if chip != "coretemp" && chip != "k10temp" {
			continue
		}
		ins, _ := filepath.Glob(filepath.Join(d, "temp*_input"))
		for _, f := range ins {
			if v, ok := fanNum(f); ok && v/1000 > best {
				best = v / 1000
			}
		}
	}
	return best
}

// fanControls lists the fans that turn now and have a speed control the test may take over.
func fanControls() []*fanCtl {
	dirs, _ := filepath.Glob(filepath.Join(fanHwmon, "hwmon*"))
	sort.Strings(dirs)
	var out []*fanCtl
	for _, d := range dirs {
		chip := fanText(filepath.Join(d, "name"))
		if chip == "coretemp" || chip == "k10temp" || chip == "acpitz" {
			continue
		}
		fans, _ := filepath.Glob(filepath.Join(d, "fan*_input"))
		sort.Strings(fans)
		for _, f := range fans {
			base := filepath.Base(f)
			n := strings.TrimSuffix(strings.TrimPrefix(base, "fan"), "_input")
			if v, ok := fanNum(f); !ok || v <= 0 {
				continue // an empty header
			}
			pwm := filepath.Join(d, "pwm"+n)
			en := filepath.Join(d, "pwm"+n+"_enable")
			if _, err := os.Stat(pwm); err != nil {
				continue
			}
			if _, err := os.Stat(en); err != nil {
				continue
			}
			low := 15 // about 6 %
			if v, ok := fanNum(filepath.Join(d, "pwm"+n+"_start_output")); ok && v >= 8 && v <= 100 {
				low = int(v)
			}
			out = append(out, &fanCtl{dir: d, n: n, key: chip + ":fan" + n, name: "Fan " + n, pwm: pwm, enable: en, lowest: low})
		}
	}
	return out
}

type fanSaved struct {
	PWM    string `json:"pwm"`
	Enable string `json:"enable"`
	PWMF   string `json:"pwm_file"`
	EnF    string `json:"enable_file"`
}

func (s *Service) fanRestorePath() string {
	if s.StateDir == "" {
		return ""
	}
	return filepath.Join(s.StateDir, fanRestoreFile)
}

// FanTestRecover puts the fans back as they were if a test was cut short (a crash, a restart).
func (s *Service) FanTestRecover() {
	p := s.fanRestorePath()
	if p == "" {
		return
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var saved []fanSaved
	if json.Unmarshal(b, &saved) == nil {
		for _, x := range saved {
			fanPut(x.PWMF, x.PWM)
			fanPut(x.EnF, x.Enable)
		}
	}
	os.Remove(p)
}

func fanPut(path, v string) {
	if path == "" || v == "" {
		return
	}
	os.WriteFile(path, []byte(v+"\n"), 0o644)
}

// FanTestStart begins the test in the background. It refuses when it would be unsafe.
func (s *Service) FanTestStart() error {
	fantest.Lock()
	defer fantest.Unlock()
	if fantest.st.Running {
		return errors.New("a fan test is already running")
	}
	s.FanTestRecover()
	cpu := fanCPUTemp()
	if cpu <= 0 {
		return errors.New("the processor's temperature cannot be read, so the fans are not tested")
	}
	if cpu > fanTestStart {
		return fmt.Errorf("the processor is at %.0f °C: let it cool below %.0f °C first", cpu, fanTestStart)
	}
	fans := fanControls()
	if len(fans) == 0 {
		return errors.New("no fan on this board can be controlled from here")
	}
	var saved []fanSaved
	for _, f := range fans {
		f.origPWM, f.origEn = fanText(f.pwm), fanText(f.enable)
		saved = append(saved, fanSaved{PWM: f.origPWM, Enable: f.origEn, PWMF: f.pwm, EnF: f.enable})
	}
	if p := s.fanRestorePath(); p != "" {
		b, _ := json.Marshal(saved)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, b, 0o600); err != nil {
			return errors.New("could not save the fan settings first, so the fans are not tested")
		}
	}
	for _, f := range fans {
		fanPut(f.enable, "1") // manual control, from here on the test is in charge
	}
	res := make([]FanTestFan, len(fans))
	for i, f := range fans {
		res[i] = FanTestFan{Key: f.key, Name: f.name}
	}
	fantest.abort = make(chan struct{})
	fantest.st = FanTestStatus{Running: true, Steps: len(fanTestPct), CPU: cpu, Fans: res}
	go s.fanTestRun(fans, cpu, fantest.abort)
	return nil
}

// FanTestState reports the test now or as it last ended.
func (s *Service) FanTestState() FanTestStatus {
	fantest.Lock()
	defer fantest.Unlock()
	st := fantest.st
	st.Fans = append([]FanTestFan(nil), st.Fans...)
	for i := range st.Fans {
		st.Fans[i].Points = append([]FanPoint(nil), st.Fans[i].Points...)
	}
	return st
}

// FanTestAbort ends a running test; the fans go to full speed and the board takes over again.
func (s *Service) FanTestAbort() {
	fantest.Lock()
	defer fantest.Unlock()
	if fantest.st.Running && fantest.abort != nil {
		select {
		case <-fantest.abort:
		default:
			close(fantest.abort)
		}
	}
}

func fanSet(f *fanCtl, v int) {
	fanPut(f.pwm, strconv.Itoa(v))
}

func (s *Service) fanTestRun(fans []*fanCtl, start float64, abort chan struct{}) {
	why := ""
	restore := func() {
		for _, f := range fans {
			fanPut(f.pwm, f.origPWM)
			fanPut(f.enable, f.origEn)
		}
		if p := s.fanRestorePath(); p != "" {
			os.Remove(p)
		}
		fantest.Lock()
		fantest.st.Running = false
		fantest.st.Done = true
		fantest.st.Stopped = why
		fantest.st.Finished = time.Now().Unix()
		fantest.Unlock()
	}
	defer restore()
	emergency := func() {
		for _, f := range fans {
			fanSet(f, 255)
		}
	}
	// guard checks the processor each second and says why the test must end, or "".
	guard := func() string {
		c := fanCPUTemp()
		fantest.Lock()
		fantest.st.CPU = c
		fantest.Unlock()
		if c <= 0 {
			return "the processor's temperature could no longer be read"
		}
		if c > fanTestMaxC {
			return fmt.Sprintf("the processor reached %.0f °C", c)
		}
		if c-start > fanTestRise {
			return fmt.Sprintf("the processor rose by %.0f °C", c-start)
		}
		return ""
	}
	for i, pct := range fanTestPct {
		secs := fanTestHold
		if i == 0 {
			secs = fanTestFirst
		}
		fantest.Lock()
		fantest.st.Step, fantest.st.Pct = i+1, pct
		fantest.Unlock()
		for _, f := range fans {
			v := f.lowest
			if pct > 0 {
				v = int(math.Round(float64(pct) * 255 / 100))
			}
			fanSet(f, v)
		}
		sum := make([]float64, len(fans))
		n := 0
		for t := 0; t < secs; t++ {
			select {
			case <-abort:
				why = "it was stopped"
				emergency()
				return
			case <-time.After(fanTestTick):
			}
			if w := guard(); w != "" {
				why = w
				emergency()
				return
			}
			if t >= secs-3 { // the last few seconds, when the fan has settled
				for k, f := range fans {
					v, _ := fanNum(filepath.Join(f.dir, "fan"+f.n+"_input"))
					sum[k] += v
				}
				n++
			}
		}
		fantest.Lock()
		shown := pct
		if pct == 0 {
			shown = int(math.Round(float64(fans[0].lowest) * 100 / 255))
		}
		for k := range fans {
			fantest.st.Fans[k].Points = append(fantest.st.Fans[k].Points, FanPoint{Pct: shown, Raw: math.Round(sum[k] / float64(max(n, 1)))})
		}
		fantest.Unlock()
	}
}
