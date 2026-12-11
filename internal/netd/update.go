package netd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"nopewarden/internal/speedtest"
	"nopewarden/internal/update"
)

// Where updates live. Downloads arrive in a folder the console can write; everything the helper
// trusts is copied into folders only root can write, and the outcome is written where the console
// can read it but not change it.
var (
	UpdateInbox  = "/var/lib/nopewarden/update"
	UpdateStage  = "/var/lib/nopewarden-update/stage"
	UpdateState  = "/var/lib/nopewarden-update"
	ReleaseFile  = "/etc/nopewarden-release"
	aptAutoFile  = "/etc/apt/apt.conf.d/99nopewarden-auto-upgrades"
	runUpdateCmd = func(self string) error {
		return exec.Command("systemd-run", "--unit=nopewarden-update", "--collect", self, "update-apply").Run()
	}
)

func currentRelease() string {
	b, err := os.ReadFile(ReleaseFile)
	if err != nil {
		return "0.0.0"
	}
	return strings.TrimSpace(string(b))
}

// UpdateStart checks a downloaded update again, as root, and starts installing it. The install
// runs as its own service, because it restarts the console and this helper.
func (s *Service) UpdateStart(path string) error {
	pub, err := update.EmbeddedKey()
	if err != nil {
		return err
	}
	clean := filepath.Clean(path)
	// The console leaves a note next to the package when the owner approved the system updates too.
	_, noteErr := os.Lstat(clean + ".with-os")
	withOS := noteErr == nil
	if filepath.Dir(clean) != filepath.Clean(UpdateInbox) || !strings.HasSuffix(clean, ".tar.gz") {
		return errors.New("the update file is not where updates are kept")
	}
	read := func(p string) ([]byte, error) {
		fi, err := os.Lstat(p)
		if err != nil || !fi.Mode().IsRegular() {
			return nil, errors.New("the update file is missing or not a plain file")
		}
		return os.ReadFile(p)
	}
	data, err := read(clean)
	if err != nil {
		return err
	}
	sig, err := read(clean + ".sig")
	if err != nil {
		return err
	}
	p, err := update.Open(data, string(sig), pub)
	if err != nil {
		return err
	}
	if update.Compare(p.Manifest.Version, currentRelease()) <= 0 {
		return fmt.Errorf("version %s is not newer than the installed version %s", p.Manifest.Version, currentRelease())
	}
	if st := update.ReadState(UpdateState); st != "idle" {
		return update.ErrBusy
	}
	if err := os.MkdirAll(UpdateState, 0o755); err != nil {
		return err
	}
	os.RemoveAll(UpdateStage)
	if err := os.MkdirAll(UpdateStage, 0o700); err != nil {
		return err
	}
	// The copies are the bytes that were just checked, so nothing can change them in between.
	if err := os.WriteFile(filepath.Join(UpdateStage, "package.tar.gz"), data, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(UpdateStage, "package.sig"), sig, 0o600); err != nil {
		return err
	}
	return launchUpdate(update.Plan{NopeWarden: true, System: withOS})
}

// launchUpdate records what the run covers and starts it as its own service.
func launchUpdate(plan update.Plan) error {
	noAutoUpgrade()
	update.WritePlan(UpdateState, plan)
	os.WriteFile(filepath.Join(UpdateState, "state"), []byte("starting\n"), 0o644)
	self, err := os.Executable()
	if err != nil {
		self = update.BinaryDest
	}
	if err := runUpdateCmd(self); err != nil {
		os.WriteFile(filepath.Join(UpdateState, "state"), []byte("idle\n"), 0o644)
		return fmt.Errorf("could not start the installer: %v", err)
	}
	return nil
}

// SystemUpdateStart installs only the operating system's updates, for when there is no newer
// NopeWarden. It runs the same way as a full update, so progress and results look the same.
func (s *Service) SystemUpdateStart() error {
	if err := onDebian13(); err != nil {
		return err
	}
	if st := update.ReadState(UpdateState); st != "idle" {
		return update.ErrBusy
	}
	if err := os.MkdirAll(UpdateState, 0o755); err != nil {
		return err
	}
	os.RemoveAll(UpdateStage)
	if err := os.MkdirAll(UpdateStage, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(UpdateStage, "system-only"), nil, 0o600); err != nil {
		return err
	}
	return launchUpdate(update.Plan{System: true})
}

// Power restarts or shuts down the machine, or restarts only NopeWarden's own services. The action
// happens a few seconds later, in a separate timer unit, so the answer reaches the browser first.
func (s *Service) Power(action string) error {
	var args []string
	switch action {
	case "reboot":
		args = []string{"systemctl", "reboot"}
	case "poweroff":
		args = []string{"systemctl", "poweroff"}
	case "restart-nopewarden":
		args = []string{"systemctl", "restart", "nopewarden-netd", "nopewarden", "nopewarden-screen"}
	default:
		return errors.New("unknown power action")
	}
	return runPowerCmd(append([]string{"systemd-run", "--unit=nopewarden-power", "--collect", "--on-active=3s"}, args...))
}

var runPowerCmd = func(argv []string) error {
	if out, err := exec.Command(argv[0], argv[1:]...).CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

var speedMu sync.Mutex

// SpeedTest measures one connection through its own device. It runs here, as the helper, because
// binding a socket to one device needs the helper's privileges.
func (s *Service) SpeedTest(ctx context.Context, p speedtest.Params) (speedtest.Result, error) {
	if !speedMu.TryLock() {
		return speedtest.Result{}, errors.New("another speed test is running. Wait for it to finish")
	}
	defer speedMu.Unlock()
	if !speedtest.ValidDevice(p.Dev) {
		return speedtest.Result{}, errors.New("that is not a network device")
	}
	if _, err := os.Stat(filepath.Join("/sys/class/net", p.Dev)); err != nil {
		return speedtest.Result{}, errors.New("that connection's port is not present right now")
	}
	return speedtest.Run(ctx, p)
}
