package devices

import (
	"strings"

	"peakroute/internal/lldp"
	"peakroute/internal/network"
)

// RouterPort says which of the router's own ports a device is behind, from what its bridge has learned (fdb), what is plugged into that port
// (LLDP neighbours, nil when not listened for), and, when the device appears to be plugged straight into the port, how fast the link is
// (speed, in Mbit/s; 0: not known). nil: the bridge has not learned the device.
//
// Behind a switch the router's port speed is the switch's link, not the device's, so it is given only when no other address has been learned on
// the port and no switch or access point announces itself there. A switch that says nothing and has only this device talking looks the same
// as no switch.
func RouterPort(mac string, fdb map[string]network.Attachment, neighbours []lldp.Neighbour, speed func(port string) int) *Where {
	mac = strings.ToLower(mac)
	att, ok := fdb[mac]
	if !ok {
		return nil
	}
	w := &Where{Port: att.Port, Bridge: att.Bridge, VLAN: att.VLAN}
	physical := func(port string) string { p, _, _ := strings.Cut(port, "."); return p } // eth1.20 is a VLAN on eth1
	direct := true
	for other, a := range fdb {
		if other != mac && physical(a.Port) == physical(att.Port) {
			direct = false
		}
	}
	for _, n := range neighbours {
		if physical(n.LocalPort) != physical(att.Port) {
			continue
		}
		if w.Neighbour == nil {
			n := n
			w.Neighbour = &n
		}
		if forwards(n) && !strings.EqualFold(n.ChassisID, mac) {
			direct = false
		}
	}
	if direct {
		w.Direct = true
		if speed != nil {
			w.SpeedMbps = speed(att.Port)
		}
	}
	return w
}

// forwards says whether a neighbour passes traffic on for others, so that devices may be behind it.
func forwards(n lldp.Neighbour) bool {
	for _, c := range n.Capabilities {
		switch strings.ToLower(c) {
		case "bridge", "router", "wlan", "wlan ap":
			return true
		}
	}
	return false
}
