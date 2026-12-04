package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func savedVersion(t *testing.T, cfg NetworkConfig) int {
	t.Helper()
	path := filepath.Join(t.TempDir(), "network.json")
	if err := SaveNetworkConfig(path, &cfg); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	var v networkVersion
	if err := json.Unmarshal(data, &v); err != nil || v.Version == 0 {
		t.Fatalf("no version in the file (%v):\n%s", err, data)
	}
	return v.Version
}

// A config that uses nothing new is written as version 1, so every build reads it.
func TestPlainConfigIsWrittenAsVersion1(t *testing.T) {
	if got := savedVersion(t, NetworkConfig{Hostname: "gw"}); got != 1 {
		t.Fatalf("version = %d", got)
	}
	if got := savedVersion(t, twoPorts(withNets(validNet(), guest()))); got != 1 {
		t.Fatalf("version = %d", got)
	}
}

// What version 1 cannot say makes the file version 2.
func TestNewFeaturesMakeTheFileVersion2(t *testing.T) {
	cases := map[string]func(*NetworkConfig){
		"default name": func(c *NetworkConfig) { c.LanName = "Trusted" },
		"default VLAN": func(c *NetworkConfig) { c.LanVLAN = 10 },
		"no untagged": func(c *NetworkConfig) {
			c.PortNetworks = map[string]PortNetworks{"eth1": {Native: NativeNone, Tagged: []string{"guest"}}}
		},
		"default tagged": func(c *NetworkConfig) {
			c.PortNetworks = map[string]PortNetworks{"eth1": {Native: "guest", Tagged: []string{"lan"}}}
		},
	}
	for name, edit := range cases {
		c := twoPorts(withNets(validNet(), guest()))
		edit(&c)
		if got := savedVersion(t, c); got != 2 {
			t.Errorf("%s: version = %d, want 2", name, got)
		}
	}
}

func TestSaveNetworkConfigWritesVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "network.json")
	if err := SaveNetworkConfig(path, &NetworkConfig{Hostname: "gw"}); err != nil {
		t.Fatal(err)
	}
	got, err := LoadNetworkConfig(path)
	if err != nil || got.Hostname != "gw" {
		t.Fatalf("round trip lost the settings: %+v, %v", got, err)
	}
}

func TestSaveNetworkConfigEmptyConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "network.json")
	if err := SaveNetworkConfig(path, &NetworkConfig{}); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadNetworkConfig(path); err != nil {
		t.Fatalf("an empty config did not load back: %v", err)
	}
}

// A file from before the field existed has no version and loads as it did.
func TestLoadNetworkConfigWithoutVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "network.json")
	os.WriteFile(path, []byte(`{"hostname":"old","lan_ip":"192.168.1.1"}`), 0600)
	got, err := LoadNetworkConfig(path)
	if err != nil || got.Hostname != "old" || got.LanIP != "192.168.1.1" {
		t.Fatalf("old file: %+v, %v", got, err)
	}
}

// A file from a newer build is refused, never half-read.
func TestLoadNetworkConfigRefusesNewerVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "network.json")
	os.WriteFile(path, []byte(`{"version":99,"hostname":"future"}`), 0600) // newer than any build here
	got, err := LoadNetworkConfig(path)
	if !errors.Is(err, ErrNewerNetworkFile) || got != nil {
		t.Fatalf("a newer file was accepted: %+v, %v", got, err)
	}
	if !strings.Contains(err.Error(), "99") {
		t.Fatalf("the error should name the version: %v", err)
	}
}

// The version is not part of NetworkConfig, so it never shows up as a difference.
func TestVersionDoesNotAffectComparison(t *testing.T) {
	path := filepath.Join(t.TempDir(), "network.json")
	want := NetworkConfig{Hostname: "gw", LanIP: "10.0.0.1", LanSubnet: "255.255.255.0"}
	if err := SaveNetworkConfig(path, &want); err != nil {
		t.Fatal(err)
	}
	got, _ := LoadNetworkConfig(path)
	if !reflect.DeepEqual(*got, want) || len(DiffNetwork(*got, want)) != 0 {
		t.Fatalf("saved and loaded differ: %+v", *got)
	}
}

// Version 2 files, which this build writes, load.
func TestLoadNetworkConfigReadsVersion2(t *testing.T) {
	path := filepath.Join(t.TempDir(), "network.json")
	c := lanTagged()
	if err := SaveNetworkConfig(path, &c); err != nil {
		t.Fatal(err)
	}
	got, err := LoadNetworkConfig(path)
	if err != nil || got.LanName != "Trusted" || got.LanVLAN != 10 || got.PortNetworks["eth1"].Native != NativeNone {
		t.Fatalf("version 2 file: %+v, %v", got, err)
	}
}
