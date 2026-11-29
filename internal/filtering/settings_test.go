package filtering

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const seed = "http:\n  pprof:\n    port: 6060\n    enabled: false\n  address: 127.0.0.1:3001\n  session_ttl: 720h\nusers: []\nuser_rules:\n  - '||ads.example^'\nschema_version: 34\n"

type fakeRun struct {
	active    bool
	failStart bool
	calls     []string
}

func (f *fakeRun) Run(_ context.Context, name string, args ...string) (string, error) {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	if args[0] == "is-active" && !f.active || args[0] == "start" && f.failStart {
		return "", errors.New("exit 3")
	}
	return "", nil
}

func TestAdGuardHomesSettingsAreReadAndReplacedWhileItIsStopped(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "adguardhome")
	run := &fakeRun{}
	s := &Settings{Dir: dir, Run: run}
	if _, ok, err := s.Read(); ok || err != nil {
		t.Fatalf("nothing there yet: %v %v", ok, err)
	}
	// never run here: the folder is made, nothing is stopped or started
	if err := s.Replace([]byte(seed)); err != nil {
		t.Fatal(err)
	}
	if len(run.calls) != 1 {
		t.Errorf("%q", run.calls)
	}
	if b, ok, err := s.Read(); !ok || err != nil || string(b) != seed {
		t.Fatalf("%v %v %q", ok, err, b)
	}
	if fi, _ := os.Stat(filepath.Join(dir, "AdGuardHome.yaml")); fi.Mode().Perm() != 0600 {
		t.Errorf("%v", fi.Mode())
	}
	// running: stopped, written, started again
	run.active, run.calls = true, nil
	next := strings.Replace(seed, "ads.example", "other.example", 1)
	if err := s.Replace([]byte(next)); err != nil {
		t.Fatal(err)
	}
	want := []string{"systemctl is-active --quiet peakroute-adguard.service", "systemctl stop peakroute-adguard.service", "systemctl start peakroute-adguard.service"}
	if strings.Join(run.calls, ";") != strings.Join(want, ";") {
		t.Errorf("%q", run.calls)
	}
	run.failStart = true
	if err := s.Replace([]byte(next)); err == nil || !strings.Contains(err.Error(), "start") {
		t.Errorf("%v", err)
	}
}

func TestAdGuardHomesSettingsThatWouldOpenItsInterfaceAreRefused(t *testing.T) {
	for name, good := range map[string]string{"seed": seed, "short": "http:\n  address: 127.0.0.1:3001\nschema_version: 34\n", "quoted": "http:\n  address: \"127.0.0.1:3001\"\nschema_version: 34\n"} {
		if err := CheckSettings([]byte(good)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	run := &fakeRun{active: true}
	s := &Settings{Dir: t.TempDir(), Run: run}
	for name, bad := range map[string]string{
		"empty":             "",
		"every address":     strings.Replace(seed, "127.0.0.1:3001", "0.0.0.0:3001", 1),
		"another port":      strings.Replace(seed, "127.0.0.1:3001", "127.0.0.1:30011", 1),
		"no http":           "users: []\nschema_version: 34\n",
		"address elsewhere": "http:\n  address: 0.0.0.0:80\ndns:\n  address: 127.0.0.1:3001\nschema_version: 34\n",
		"no schema":         "http:\n  address: 127.0.0.1:3001\n",
		"too large":         seed + strings.Repeat("#", maxSettings),
	} {
		if err := s.Replace([]byte(bad)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if len(run.calls) != 0 {
		t.Errorf("AdGuard Home was touched for a bad file: %q", run.calls)
	}
}
