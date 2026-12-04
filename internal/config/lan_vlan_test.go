package config

import "testing"

func lanTagged() NetworkConfig {
	c := twoPorts(withNets(validNet(), guest()))
	c.LanName, c.LanVLAN = "Trusted", 10
	// eth1 is a trunk: nothing untagged, the default and the guest network tagged
	c.PortNetworks = map[string]PortNetworks{"eth1": {Native: NativeNone, Tagged: []string{"lan", "guest"}}}
	return c
}

func TestLanNameAndVLANDefaults(t *testing.T) {
	var c NetworkConfig
	if c.LanDisplayName() != "LAN" || c.LanVLANID() != 1 {
		t.Fatalf("defaults changed: %q %d", c.LanDisplayName(), c.LanVLANID())
	}
	c.LanName, c.LanVLAN = " Trusted ", 10
	if c.LanDisplayName() != "Trusted" || c.LanVLANID() != 10 {
		t.Fatalf("set values lost: %q %d", c.LanDisplayName(), c.LanVLANID())
	}
}

func TestLanTaggedTrunkIsValid(t *testing.T) {
	if err := lanTagged().Validate(); err != nil {
		t.Fatalf("a trunk with the default network tagged was refused: %v", err)
	}
}

func TestLanTaggedMakesTheLANBridged(t *testing.T) {
	if validNet().Bridged() {
		t.Fatal("a plain router must not count as bridged")
	}
	c := twoPorts(validNet())
	c.PortNetworks = map[string]PortNetworks{"eth1": {Native: NativeNone, Tagged: []string{"lan"}}}
	if !c.Bridged() {
		t.Fatal("a router that carries the default network tagged builds the networks way")
	}
	c = twoPorts(validNet())
	c.PortNetworks = map[string]PortNetworks{"eth1": {Native: NativeNone, Tagged: []string{"lan"}}, "eth2": {Tagged: []string{"lan"}}}
	if got := c.DefaultTaggedPorts(); len(got) != 2 {
		t.Fatalf("tagged ports = %v", got)
	}
}

func TestLanNameAndVLANValidation(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(*NetworkConfig)
		field string
	}{
		{"VLAN 0 is not 'unset' once typed as 4095", func(c *NetworkConfig) { c.LanVLAN = 4095 }, "lan_vlan"},
		{"negative VLAN", func(c *NetworkConfig) { c.LanVLAN = -3 }, "lan_vlan"},
		{"name with a newline", func(c *NetworkConfig) { c.LanName = "a\nb" }, "lan_name"},
		{"name too long", func(c *NetworkConfig) { c.LanName = "abcdefghijklmnopqrstuvwxyzabcdefghij" }, "lan_name"},
		{"reserved name", func(c *NetworkConfig) { c.LanName = "default" }, "lan_name"},
		{"same VLAN as another network", func(c *NetworkConfig) { c.LanVLAN = c.Networks[0].VLAN }, "lan_vlan"},
		{"another network takes the default's name", func(c *NetworkConfig) { c.LanName = c.Networks[0].Name }, "networks[0].name"},
		{"another network on the default's VLAN", func(c *NetworkConfig) { c.LanVLAN = 20; c.Networks[0].VLAN = 20 }, "networks[0].vlan"},
		{"VLAN 1 for another network", func(c *NetworkConfig) { c.Networks[0].VLAN = 1 }, "networks[0].vlan"},
	}
	for _, tc := range cases {
		c := twoPorts(withNets(validNet(), guest()))
		tc.edit(&c)
		err := c.Validate()
		if err == nil {
			t.Errorf("%s: accepted, want an error on %s", tc.name, tc.field)
			continue
		}
		if ve := fieldsOf(t, err); !ve.Has(tc.field) {
			t.Errorf("%s: errors were %v, want one on %s", tc.name, ve, tc.field)
		}
	}
}

func TestLanTaggedNeedsDHCPSetUp(t *testing.T) {
	c := lanTagged()
	c.Networks, c.DHCP = nil, nil
	c.PortNetworks = map[string]PortNetworks{"eth1": {Native: NativeNone, Tagged: []string{"lan"}}}
	if ve := fieldsOf(t, c.Validate()); !ve.Has("dhcp_enabled") {
		t.Fatalf("errors were %v, want one on dhcp_enabled", ve)
	}
}

func TestLanFieldsRoundTripAndClone(t *testing.T) {
	c := lanTagged()
	cl := c.clone()
	if cl.LanName != "Trusted" || cl.LanVLAN != 10 || cl.PortNetworks["eth1"].Native != NativeNone {
		t.Fatalf("clone lost the default network's name or VLAN: %+v", cl)
	}
	cl.PortNetworks["eth1"] = PortNetworks{}
	if c.PortNetworks["eth1"].Native != NativeNone {
		t.Fatal("clone shares the port map")
	}
}
