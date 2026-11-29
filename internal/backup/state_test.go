package backup

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"peakroute/internal/devhistory"
	"peakroute/internal/filtering"
	"peakroute/internal/netdevices"
)

type stopped struct{}

func (stopped) Run(context.Context, string, ...string) (string, error) {
	return "", errors.New("not active")
}

const adguard = "http:\n  address: 127.0.0.1:3001\nuser_rules:\n  - '||ads.example^'\nschema_version: 34\n"

func TestAdGuardsSettingsTheMonitoringTokenAndTheNewHistoryComeBack(t *testing.T) {
	setup := func(name string) (*router, *netdevices.Monitor, *filtering.Settings) {
		r := newRouter(t, name, []string{"eth0", "eth1"}, nil)
		m, err := netdevices.OpenMonitor(filepath.Join(r.dir, "monitor_token.json"))
		if err != nil {
			t.Fatal(err)
		}
		f := &filtering.Settings{Dir: filepath.Join(t.TempDir(), "adguardhome"), Run: stopped{}}
		r.svc.Monitor, r.svc.Filtering = m, f
		return r, m, f
	}
	a, am, af := setup("alpha")
	token, err := am.Generate()
	if err != nil {
		t.Fatal(err)
	}
	if err := af.Replace([]byte(adguard)); err != nil {
		t.Fatal(err)
	}
	h, err := devhistory.Open(filepath.Join(a.dir, "device_history.db"))
	if err != nil {
		t.Fatal(err)
	}
	h.AddEvent(devhistory.Event{MAC: "a8:bb:cc:00:00:01", At: time.Now().Unix(), Online: true})
	defer h.Close()
	events := []byte(`[{"at":1,"to":"wan2"}]`)
	os.WriteFile(filepath.Join(a.dir, "failover_events.json"), events, 0600)
	data := backupOf(t, a, true)

	b, bm, bf := setup("beta")
	rep, err := b.svc.Inspect(data, pw)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Settings.Valid || !rep.Settings.Filtering || !rep.Settings.Monitoring {
		t.Fatalf("the report: %+v", rep.Settings)
	}
	res, err := b.svc.Restore(rep.Token, Options{Settings: true, History: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(res.Done, " "); strings.Contains(got, "failed") {
		t.Fatal(got)
	}
	if !bm.Check(token) {
		t.Error("the router that watches the access point would be refused")
	}
	if got, ok, _ := bf.Read(); !ok || string(got) != adguard {
		t.Errorf("AdGuard Home's settings: %v %q", ok, got)
	}
	ApplyPending(b.dir)
	h2, err := devhistory.Open(filepath.Join(b.dir, "device_history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer h2.Close()
	if ev, err := h2.Events("a8:bb:cc:00:00:01", time.Now().Add(-time.Hour), 5); err != nil || len(ev) != 1 {
		t.Errorf("device history: %v %+v", err, ev)
	}
	if got, _ := os.ReadFile(filepath.Join(b.dir, "failover_events.json")); !bytes.Equal(got, events) {
		t.Errorf("failover log: %s", got)
	}

	// AdGuard Home settings that would open its interface are left out and said so; the rest of the settings are restored
	os.WriteFile(filepath.Join(af.Dir, "AdGuardHome.yaml"), []byte(strings.Replace(adguard, "127.0.0.1", "0.0.0.0", 1)), 0600)
	rep, err = b.svc.Inspect(backupOf(t, a, false), pw)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Settings.Valid || rep.Settings.Filtering || rep.Settings.FilteringProblem == "" {
		t.Errorf("%+v", rep.Settings)
	}
	res, err = b.svc.Restore(rep.Token, Options{Settings: true})
	if err != nil || !strings.Contains(strings.Join(res.Done, " "), "AdGuard Home settings failed") {
		t.Errorf("%v %+v", err, res)
	}
	if got, _, _ := bf.Read(); string(got) != adguard {
		t.Errorf("changed: %q", got)
	}
}
