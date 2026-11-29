package filtering

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
	"time"

	"peakroute/internal/fsutil"
)

// AdGuard Home keeps everything set in its own interface (filter lists, rules, allow lists, clients) in one file of its own, outside the
// router's configuration. Settings reads and replaces it, for backups.

// SettingsDir is where AdGuard Home keeps its files (image/overlay: peakroute-adguard.service).
const SettingsDir = "/var/lib/adguardhome"

const (
	settingsName = "AdGuardHome.yaml"
	settingsUnit = "peakroute-adguard.service"
	maxSettings  = 4 << 20
)

// Runner runs a program and returns what it printed.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (string, error)
}

// Settings is AdGuard Home's configuration file on this router.
type Settings struct {
	Dir string // SettingsDir unless a test says otherwise
	Run Runner
}

func (s *Settings) dir() string {
	if s.Dir != "" {
		return s.Dir
	}
	return SettingsDir
}

// Read gives the file; false when there is none (AdGuard Home has never run here).
func (s *Settings) Read() ([]byte, bool, error) {
	b, err := os.ReadFile(filepath.Join(s.dir(), settingsName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil || len(b) == 0 {
		return nil, false, err
	}
	return b, true, nil
}

var (
	// the "http:" block (its lines are indented) with the address of the web interface on the loopback
	loopbackWeb = regexp.MustCompile(`(?m)^http:[ \t]*\n(?:[ \t]+[^\n]*\n)*?  address:[ \t]*["']?127\.0\.0\.1:3001["']?[ \t]*$`)
	hasSchema   = regexp.MustCompile(`(?m)^schema_version:[ \t]*[0-9]+`)
)

// CheckSettings refuses a file that is not AdGuard Home's configuration as this router runs it: its web interface has no accounts of its
// own, so it must stay on the loopback, behind the router's sign-in.
func CheckSettings(body []byte) error {
	switch {
	case len(body) > maxSettings:
		return errors.New("AdGuard Home's settings are too large")
	case !hasSchema.Match(body):
		return errors.New("AdGuard Home's settings cannot be read")
	case !loopbackWeb.Match(body):
		return errors.New("AdGuard Home's settings would open its web interface elsewhere than 127.0.0.1:3001, behind the router's sign-in")
	}
	return nil
}

// Replace writes the file, with AdGuard Home stopped while it does (it writes the file itself) and started again if it was running. The
// file belongs to whoever the folder belongs to (the service runs as a user systemd makes up).
func (s *Settings) Replace(body []byte) (err error) {
	if err := CheckSettings(body); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, e := s.Run.Run(ctx, "systemctl", "is-active", "--quiet", settingsUnit); e == nil {
		if _, e := s.Run.Run(ctx, "systemctl", "stop", settingsUnit); e != nil {
			return errors.New("AdGuard Home could not be stopped")
		}
		defer func() {
			if _, e := s.Run.Run(ctx, "systemctl", "start", settingsUnit); e != nil && err == nil {
				err = errors.New("AdGuard Home did not start again")
			}
		}()
	}
	// a folder made here (AdGuard Home has never run) is taken over by systemd at its first start
	if err := os.MkdirAll(s.dir(), 0755); err != nil {
		return err
	}
	info, err := os.Stat(s.dir())
	if err != nil {
		return err
	}
	path := filepath.Join(s.dir(), settingsName)
	if err := fsutil.WriteFileAtomic(path, body, 0600); err != nil {
		return err
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return os.Chown(path, int(st.Uid), int(st.Gid))
	}
	return nil
}
