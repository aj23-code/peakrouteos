package backup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"peakroute/internal/netdevices"
)

func watching(t *testing.T, r *router) *netdevices.Service {
	t.Helper()
	st, err := netdevices.OpenStore(filepath.Join(r.dir, "network_devices.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := &netdevices.Service{Store: st}
	r.svc.Watched = s
	return s
}

func TestTheWatchedSwitchesAndAccessPointsComeBackWithTheirSecrets(t *testing.T) {
	a := newRouter(t, "alpha", []string{"eth0", "eth1"}, nil)
	aw := watching(t, a)
	if _, err := aw.Store.Add(netdevices.Device{Name: "Switch", Address: "192.168.1.2", Kind: netdevices.KindSNMP, Enabled: true, SNMP: &netdevices.SNMPAuth{Version: "2c", Community: "s3cret"}}); err != nil {
		t.Fatal(err)
	}
	token, print := strings.Repeat("t", 43), strings.Repeat("ab", 32)
	if _, err := aw.Store.Add(netdevices.Device{Name: "Upstairs AP", Address: "192.168.1.9", Kind: netdevices.KindAP, Enabled: true, AP: &netdevices.APAuth{Token: token, Fingerprint: print}}); err != nil {
		t.Fatal(err)
	}
	data := backupOf(t, a, false)

	b := newRouter(t, "beta", []string{"eth0", "eth1"}, nil)
	bw := watching(t, b)
	bw.Store.Add(netdevices.Device{Name: "Goes away", Address: "192.168.1.77", Kind: netdevices.KindSNMP, Enabled: true, SNMP: &netdevices.SNMPAuth{Version: "2c", Community: "c"}})
	rep, err := b.svc.Inspect(data, pw)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Settings.Valid || rep.Settings.Watched != 2 {
		t.Fatalf("the report: %+v", rep.Settings)
	}
	// only with the settings: restoring something else leaves them
	if _, err := b.svc.Restore(rep.Token, Options{History: false, Admins: true}); err != nil {
		t.Fatal(err)
	}
	if l := bw.Store.List(); len(l) != 1 || l[0].Name != "Goes away" {
		t.Fatalf("restoring the administrators touched the devices: %+v", l)
	}
	rep, _ = b.svc.Inspect(data, pw)
	res, err := b.svc.Restore(rep.Token, Options{Settings: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(res.Done, " "); strings.Contains(got, "failed") {
		t.Fatal(got)
	}
	l := bw.Store.List()
	if len(l) != 2 || l[0].SNMP.Community != "s3cret" || l[1].AP.Token != token || l[1].AP.Fingerprint != print {
		t.Fatalf("%+v", l)
	}
	if fi, err := os.Stat(filepath.Join(b.dir, "network_devices.json")); err != nil || fi.Mode().Perm() != 0600 {
		t.Errorf("%v %v", err, fi)
	}

	// a backup of a router that never watched anything has no file, and leaves the devices alone
	c := newRouter(t, "gamma", []string{"eth0", "eth1"}, nil)
	rep, err = b.svc.Inspect(backupOf(t, c, false), pw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.svc.Restore(rep.Token, Options{Settings: true}); err != nil {
		t.Fatal(err)
	}
	if len(bw.Store.List()) != 2 {
		t.Errorf("%+v", bw.Store.List())
	}

	// a list that is not valid stops the settings from being restored, before anything changes
	os.WriteFile(filepath.Join(a.dir, "network_devices.json"), []byte(`{"devices":[{"id":"nd1","name":"x","address":"127.0.0.1","kind":"snmp"}]}`), 0600)
	rep, err = b.svc.Inspect(backupOf(t, a, false), pw)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Settings.Valid || len(rep.Settings.Problems) == 0 {
		t.Errorf("%+v", rep.Settings)
	}
	if _, err := b.svc.Restore(rep.Token, Options{Settings: true}); err == nil || len(bw.Store.List()) != 2 {
		t.Errorf("%v %+v", err, bw.Store.List())
	}
}
