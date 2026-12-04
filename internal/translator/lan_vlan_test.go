package translator

import (
	"strings"
	"testing"

	"peakroute/internal/config"
)

// a trunk: eth1 carries nothing untagged, the default network (VLAN 10) and the guest network (VLAN 20) tagged;
// eth2 is a plain port on the guest network
func trunkCfg() config.NetworkConfig {
	cfg := netsCfg(guestNet())
	cfg.LanName, cfg.LanVLAN = "Trusted", 10
	cfg.PortNetworks = map[string]config.PortNetworks{
		"eth1": {Native: config.NativeNone, Tagged: []string{"lan", "guest"}},
		"eth2": {Native: "guest"},
	}
	return cfg
}

func TestTheDefaultNetworkTaggedOnATrunk(t *testing.T) {
	cfg := trunkCfg()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	want := `auto lo
iface lo inet loopback

auto eth0
iface eth0 inet manual
` + dhcpUp("") + dhcpDown + `
auto eth1
iface eth1 inet manual

auto eth1.10
iface eth1.10 inet manual
    vlan-raw-device eth1

auto eth1.20
iface eth1.20 inet manual
    vlan-raw-device eth1

auto br0
iface br0 inet static
    address 192.168.1.1
    netmask 255.255.255.0
    bridge_ports eth1.10

auto br20
iface br20 inet static
    address 10.20.0.1
    netmask 255.255.255.0
    bridge_ports eth2 eth1.20
`
	if got := content(t, cfg, PathInterfaces); got != want {
		t.Errorf("interfaces:\n%s\nwant:\n%s", got, want)
	}
	// the default network is on the bridge, never on the VLAN interface itself
	if got := LanTarget(cfg); got != "br0" {
		t.Errorf("LanTarget = %q", got)
	}
}

func TestAPortWithNoUntaggedNetworkIsInNoBridge(t *testing.T) {
	cfg := trunkCfg()
	for _, a := range mustRender(t, cfg).Artifacts {
		if a.Path != PathInterfaces {
			continue
		}
		for _, line := range strings.Split(string(a.Content), "\n") {
			if strings.HasPrefix(line, "    bridge_ports") && strings.Fields(line)[1] == "eth1" {
				t.Errorf("the trunk port itself was bridged: %q", line)
			}
			for _, f := range strings.Fields(line) {
				if f == "eth1" && strings.HasPrefix(line, "    bridge_ports") {
					t.Errorf("the trunk port itself was bridged: %q", line)
				}
			}
		}
	}
}

func TestDefaultNetworkOnAVLANStillGetsItsDHCPAndFirewall(t *testing.T) {
	cfg := trunkCfg()
	dns := content(t, cfg, PathDnsmasqDHCP)
	if !strings.Contains(dns, "interface=br0") || !strings.Contains(dns, "dhcp-range=set:lan,192.168.1.100") {
		t.Errorf("the default network's DHCP server is gone:\n%s", dns)
	}
	nft := content(t, cfg, PathNftables)
	if !strings.Contains(nft, `"br0"`) {
		t.Errorf("the firewall does not know br0:\n%s", nft)
	}
}

func TestOnlyTheDefaultNetworkOnAVLANTagsItsPort(t *testing.T) {
	// the default network tagged on eth2 as well as untagged on eth1: eth1 stays the single untagged port, but the bridge is needed
	cfg := routerCfg()
	cfg.LanInterfaces = []string{"eth1", "eth2"}
	cfg.LanVLAN = 10
	cfg.PortNetworks = map[string]config.PortNetworks{"eth2": {Native: config.NativeNone, Tagged: []string{"lan"}}}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := LanTarget(cfg); got != "br0" {
		t.Fatalf("LanTarget = %q", got)
	}
	if got := content(t, cfg, PathInterfaces); !strings.Contains(got, "bridge_ports eth1 eth2.10\n") {
		t.Errorf("interfaces:\n%s", got)
	}
}

func TestMovingTheDefaultNetworksVLANRestartsNetworking(t *testing.T) {
	root := RootFS(t.TempDir())
	install(t, string(root), mustRender(t, trunkCfg()))
	moved := trunkCfg()
	moved.LanVLAN = 11
	plan, _ := PlanChanges(root, mustRender(t, moved))
	if plan.Empty() {
		t.Fatal("moving the default network to another VLAN changed nothing on the system")
	}
	if got := content(t, moved, PathInterfaces); !strings.Contains(got, "eth1.11") || strings.Contains(got, "eth1.10") {
		t.Errorf("interfaces:\n%s", got)
	}
}

func TestRenamingTheDefaultNetworkChangesNothingOnTheSystem(t *testing.T) {
	root := RootFS(t.TempDir())
	install(t, string(root), mustRender(t, trunkCfg()))
	renamed := trunkCfg()
	renamed.LanName = "Family"
	if plan, _ := PlanChanges(root, mustRender(t, renamed)); !plan.Empty() {
		t.Fatalf("%+v", plan)
	}
	for _, a := range mustRender(t, renamed).Artifacts {
		if strings.Contains(string(a.Content), "Family") {
			t.Errorf("%s contains the default network's name", a.Path)
		}
	}
}

// the default network's VLAN is only a label while it is untagged: a router that never carries it tagged renders as it always did
func TestTheDefaultNetworksVLANIsOnlyALabelWhileItIsUntagged(t *testing.T) {
	plain := netsCfg(guestNet())
	labelled := netsCfg(guestNet())
	labelled.LanVLAN, labelled.LanName = 10, "Trusted"
	a, b := mustRender(t, plain), mustRender(t, labelled)
	for i := range a.Artifacts {
		if string(a.Artifacts[i].Content) != string(b.Artifacts[i].Content) {
			t.Errorf("%s changed with the default network's label", a.Artifacts[i].Path)
		}
	}
}

func TestTheClientsListNamesTheDefaultNetworkByItsNewName(t *testing.T) {
	cfg := trunkCfg()
	if got := NetworkOfInterface(cfg, "br0"); got != "Trusted" {
		t.Errorf("NetworkOfInterface = %q", got)
	}
	if got := InterfaceOfNetwork(cfg, "Trusted"); got != "br0" {
		t.Errorf("InterfaceOfNetwork = %q", got)
	}
}

func TestADefaultNetworkOnAPortNameTooLongIsRefusedBeforeRendering(t *testing.T) {
	cfg := routerCfg()
	cfg.LanInterfaces = []string{"enp0s31f6abcdef", "eth2"}
	cfg.PortNetworks = map[string]config.PortNetworks{"enp0s31f6abcdef": {Native: config.NativeNone, Tagged: []string{"lan"}}}
	if err := cfg.Validate(); err == nil {
		t.Fatal("a 15 character port name cannot carry a VLAN interface")
	}
}

// ---- ports nobody set up --------------------------------------------------------------------------------

func TestPortsNobodySetUpCarryNothingWhenAsked(t *testing.T) {
	cfg := netsCfg(guestNet()) // eth1 and eth2, neither with an entry
	cfg.PortNetworks = map[string]config.PortNetworks{"eth1": {Native: ""}}
	cfg.LanUnsetPorts = config.UnsetPortsNone
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	got := content(t, cfg, PathInterfaces)
	// eth1 was set up as the default network's port and is the only one: the router's address is on it, as for any one-port LAN
	if !strings.Contains(got, "auto eth1\niface eth1 inet static\n    address 192.168.1.1\n") || strings.Contains(got, "eth2") {
		t.Errorf("eth2 has no setting and must be in no bridge and have no stanza:\n%s", got)
	}
	if LanTarget(cfg) != "eth1" {
		t.Errorf("LanTarget = %q", LanTarget(cfg))
	}
}

func TestPortsNobodySetUpStayDownAndNothingReachesThem(t *testing.T) {
	cfg := netsCfg(guestNet())
	cfg.LanUnsetPorts = config.UnsetPortsNone
	got := content(t, cfg, PathInterfaces)
	for _, port := range []string{"eth1", "eth2"} {
		if strings.Contains(got, port) {
			t.Errorf("%s carries nothing and must not appear in the interfaces file:\n%s", port, got)
		}
	}
	// no port carries the default network: an empty bridge keeps its address, and the plan says so
	if LanTarget(cfg) != "br0" {
		t.Errorf("LanTarget = %q", LanTarget(cfg))
	}
	notes := strings.Join(mustRender(t, cfg).Notes, " ")
	if !strings.Contains(notes, "No LAN port carries the default network") {
		t.Errorf("no warning that nothing reaches the router: %q", notes)
	}
}

func TestWithoutTheSettingPortsWithNoEntryCarryTheDefaultNetwork(t *testing.T) {
	cfg := netsCfg(guestNet())
	got := content(t, cfg, PathInterfaces)
	if !strings.Contains(got, "bridge_ports eth1 eth2\n") {
		t.Errorf("a router that never chose the option changed:\n%s", got)
	}
}

// a trunk port is still brought up, since its VLAN interfaces sit on it
func TestATrunkPortIsUpWhileAnUnsetPortStaysDown(t *testing.T) {
	cfg := netsCfg(guestNet())
	cfg.LanUnsetPorts = config.UnsetPortsNone
	cfg.PortNetworks = map[string]config.PortNetworks{"eth1": {Native: config.NativeNone, Tagged: []string{"guest"}}}
	got := content(t, cfg, PathInterfaces)
	if !strings.Contains(got, "auto eth1\niface eth1 inet manual\n") || !strings.Contains(got, "eth1.20") || strings.Contains(got, "eth2") {
		t.Errorf("interfaces:\n%s", got)
	}
}
