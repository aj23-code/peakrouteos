package devices

import (
	"testing"

	"peakroute/internal/lldp"
	"peakroute/internal/network"
)

func TestTheRouterPortsSpeedIsGivenOnlyForADeviceThatIsPluggedStraightIn(t *testing.T) {
	pc, other := "a8:bb:cc:00:00:01", "a8:bb:cc:00:00:02"
	speed := func(string) int { return 1000 }
	alone := map[string]network.Attachment{pc: {Port: "eth1", Bridge: "br0"}, other: {Port: "eth2", Bridge: "br0"}}
	w := RouterPort("A8:BB:CC:00:00:01", alone, nil, speed)
	if w == nil || w.Port != "eth1" || !w.Direct || w.SpeedMbps != 1000 {
		t.Fatalf("%+v", w)
	}
	if RouterPort("a8:bb:cc:00:00:09", alone, nil, speed) != nil {
		t.Error("a device the bridge has not learned was placed")
	}
	// another address on the same port (also through a VLAN of it): there is a switch in between
	for _, port := range []string{"eth1", "eth1.20"} {
		shared := map[string]network.Attachment{pc: {Port: "eth1"}, other: {Port: port}}
		if w = RouterPort(pc, shared, nil, speed); w.Direct || w.SpeedMbps != 0 {
			t.Errorf("%s: %+v", port, w)
		}
	}
	// a switch that announces itself on the port, though only this device has been heard
	sw := []lldp.Neighbour{{LocalPort: "eth1", Name: "hall", ChassisID: "aa:aa:aa:aa:aa:aa", Capabilities: []string{"Bridge"}}}
	if w = RouterPort(pc, alone, sw, speed); w.Direct || w.SpeedMbps != 0 || w.Neighbour == nil || w.Neighbour.Name != "hall" {
		t.Errorf("%+v", w)
	}
	// the neighbour is the device itself (a server that speaks LLDP and forwards): still straight in; so is one that only is a station
	for _, n := range []lldp.Neighbour{
		{LocalPort: "eth1", ChassisID: "A8:BB:CC:00:00:01", Capabilities: []string{"Bridge", "Router"}},
		{LocalPort: "eth1", ChassisID: "bb:bb:bb:bb:bb:bb", Capabilities: []string{"Station"}},
		{LocalPort: "eth2", ChassisID: "cc:cc:cc:cc:cc:cc", Capabilities: []string{"Bridge"}},
	} {
		if w = RouterPort(pc, alone, []lldp.Neighbour{n}, speed); !w.Direct || w.SpeedMbps != 1000 {
			t.Errorf("%+v: %+v", n, w)
		}
	}
	if w = RouterPort(pc, alone, nil, nil); !w.Direct || w.SpeedMbps != 0 {
		t.Errorf("%+v", w)
	}
}
