package config

import "testing"

func TestPortNetsOfAPortWithNoEntry(t *testing.T) {
	c := twoPorts(validNet())
	if pn := c.PortNets("eth1"); pn.NativeID() != DefaultNetworkID || len(pn.Tagged) != 0 {
		t.Fatalf("a port with no setting must carry the default network as it always did: %+v", pn)
	}
	c.LanUnsetPorts = UnsetPortsNone
	if pn := c.PortNets("eth1"); pn.NativeID() != NativeNone || len(pn.Tagged) != 0 {
		t.Fatalf("a port with no setting must carry nothing: %+v", pn)
	}
	// a port that has an entry is not affected by the setting
	c.PortNetworks = map[string]PortNetworks{"eth1": {Native: "", Tagged: nil}}
	if pn := c.PortNets("eth1"); pn.NativeID() != DefaultNetworkID {
		t.Fatalf("an entry that says default carries the default network: %+v", pn)
	}
}

func TestUnsetPortsSettingValues(t *testing.T) {
	for _, v := range []string{"", UnsetPortsDefault, UnsetPortsNone} {
		c := twoPorts(validNet())
		c.LanUnsetPorts = v
		if err := c.Validate(); err != nil {
			t.Errorf("%q refused: %v", v, err)
		}
	}
	c := twoPorts(validNet())
	c.LanUnsetPorts = "everything"
	if ve := fieldsOf(t, c.Validate()); !ve.Has("lan_unset_ports") {
		t.Fatalf("errors were %v, want one on lan_unset_ports", ve)
	}
}

// the plain router is built as it always was; only the setting changes how
func TestUnsetPortsCarryNothingIsOptIn(t *testing.T) {
	c := twoPorts(validNet())
	if c.Bridged() || c.requiredSchema() != 1 {
		t.Fatal("a router that has not chosen anything changed")
	}
	c.LanUnsetPorts = UnsetPortsNone
	if !c.Bridged() || c.requiredSchema() != 2 {
		t.Fatalf("bridged %v, schema %d", c.Bridged(), c.requiredSchema())
	}
	if got := c.NativeNonePorts(); len(got) != 2 {
		t.Fatalf("both ports carry nothing: %v", got)
	}
}

func TestUnsetPortsNoneKeepsExplicitPorts(t *testing.T) {
	c := twoPorts(withNets(validNet(), guest()))
	c.LanUnsetPorts = UnsetPortsNone
	c.PortNetworks = map[string]PortNetworks{"eth1": {Native: ""}, "eth2": {Native: "guest"}}
	if got := c.NativeNonePorts(); len(got) != 0 {
		t.Fatalf("every port is set up: %v", got)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
