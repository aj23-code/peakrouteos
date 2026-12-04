package translator

import (
	"fmt"
	"sort"
	"strings"

	"peakroute/internal/config"
)

// How several networks are built (standard Debian ifupdown, with the bridge-utils and vlan packages):
//
//   - The default network is untagged, exactly as before: the LAN port itself, or the bridge br0 when
//     several ports carry it (and an empty br0 when none does).
//   - Every other network has its own bridge, br<vlan> (br20), which holds the ports that carry it
//     untagged and a VLAN interface (eth1.20) for each port that carries it tagged. The router's
//     address on the network sits on that bridge.
//
// Separate bridges keep the networks apart at layer 2; the firewall decides what crosses between them.

func vlanOf(cfg config.NetworkConfig, id string) int {
	if id == config.DefaultNetworkID {
		return cfg.LanVLANID()
	}
	if n, ok := cfg.FindNetwork(id); ok {
		return n.VLAN
	}
	return 0
}

func networkIface(n config.Network) string { return fmt.Sprintf("br%d", n.VLAN) }

// NetworkOfInterface names the local network an interface carries ("LAN" for the default network, the others by their names), or "" when
// the interface is none of their bridges or ports. It is how the Clients page tells that a device was seen on another network than its
// address says.
func NetworkOfInterface(cfg config.NetworkConfig, dev string) string {
	if dev == LanTarget(cfg) {
		return cfg.LanDisplayName()
	}
	for _, n := range cfg.Networks {
		if dev == networkIface(n) {
			return n.Name
		}
	}
	return ""
}

// InterfaceOfNetwork is the interface a network lives on, by the name the Clients list gives it ("LAN" or the network's name): the inverse
// of NetworkOfInterface. "" when there is no such network.
func InterfaceOfNetwork(cfg config.NetworkConfig, name string) string {
	if name == cfg.LanDisplayName() {
		return LanTarget(cfg)
	}
	for _, n := range cfg.Networks {
		if n.Name == name {
			return networkIface(n)
		}
	}
	return ""
}

// defaultPorts are the LAN ports whose untagged network is the default one, then the Wi-Fi links that join it.
func defaultPorts(cfg config.NetworkConfig) []string {
	var out []string
	for _, port := range cfg.LanInterfaces {
		if cfg.PortNets(port).NativeID() == config.DefaultNetworkID {
			out = append(out, port)
		}
	}
	for _, st := range cfg.BridgeStations(config.DefaultNetworkID) {
		out = append(out, st.Name)
	}
	return out
}

// defaultMembers is what is bridged into the default network: its untagged ports and Wi-Fi links, then its VLAN interface on each port
// that carries it tagged.
func defaultMembers(cfg config.NetworkConfig) []string {
	out := defaultPorts(cfg)
	for _, port := range cfg.DefaultTaggedPorts() {
		out = append(out, fmt.Sprintf("%s.%d", port, cfg.LanVLANID()))
	}
	return out
}

// networkMembers lists what is bridged into a network: its untagged ports, then its VLAN interfaces.
func networkMembers(cfg config.NetworkConfig, n config.Network) []string {
	var members []string
	for _, port := range cfg.LanInterfaces {
		if cfg.PortNets(port).NativeID() == n.ID {
			members = append(members, port)
		}
	}
	for _, st := range cfg.BridgeStations(n.ID) {
		members = append(members, st.Name)
	}
	for _, port := range cfg.LanInterfaces {
		for _, t := range cfg.PortNets(port).Tagged {
			if t == n.ID {
				members = append(members, fmt.Sprintf("%s.%d", port, n.VLAN))
			}
		}
	}
	return members
}

func anyNetworkDHCP(cfg config.NetworkConfig) bool {
	for _, n := range cfg.Networks {
		if n.DHCP != nil && n.DHCP.Enabled {
			return true
		}
	}
	return false
}

// carriedBy reports whether any LAN port or Wi-Fi network carries a network.
func carriedBy(cfg config.NetworkConfig, id string) bool {
	if wifiCarries(cfg, id) || len(cfg.BridgeStations(id)) > 0 {
		return true
	}
	for _, port := range cfg.LanInterfaces {
		pn := cfg.PortNets(port)
		if pn.NativeID() == id {
			return true
		}
		for _, t := range pn.Tagged {
			if t == id {
				return true
			}
		}
	}
	return false
}

// networkNotes tells the person about networks that cannot work yet, shown with the plan.
func networkNotes(cfg config.NetworkConfig) []string {
	var notes []string
	if cfg.NTPDisabled && len(cfg.NTPAddrs()) > 0 {
		notes = append(notes, "A network serves the time, but this router's own clock follows no time server (Settings, Time): devices that ask are told the clock is not set.")
	}
	if !cfg.Bridged() {
		return notes
	}
	if !carriedBy(cfg, config.DefaultNetworkID) {
		notes = append(notes, "No LAN port carries the default network, so nothing can reach this router's web interface from it.")
	}
	for _, n := range cfg.Networks {
		if !carriedBy(cfg, n.ID) {
			notes = append(notes, fmt.Sprintf("Network %s is not carried by any port yet, so nothing can connect to it.", strings.TrimSpace(n.Name)))
		}
	}
	return notes
}

// renderInterfacesNetworks writes /etc/network/interfaces when there are several networks.
func renderInterfacesNetworks(cfg config.NetworkConfig, lan string) string {
	var b strings.Builder
	b.WriteString("auto lo\niface lo inet loopback\n\n")
	writeWanStanzas(&b, cfg)
	writeStationStanzas(&b, cfg)

	// a port that carries nothing untagged is in no bridge: bring it up itself when it carries tagged networks (their VLAN interfaces
	// sit on it); one that carries nothing at all stays down
	for _, port := range cfg.NativeNonePorts() {
		if len(cfg.PortNets(port).Tagged) == 0 {
			continue
		}
		fmt.Fprintf(&b, "auto %s\niface %s inet manual\n\n", port, port)
	}

	// a VLAN interface for every port that carries a network tagged
	for _, port := range cfg.LanInterfaces {
		tagged := append([]string(nil), cfg.PortNets(port).Tagged...)
		sort.Slice(tagged, func(i, j int) bool { return vlanOf(cfg, tagged[i]) < vlanOf(cfg, tagged[j]) })
		for _, id := range tagged {
			name := fmt.Sprintf("%s.%d", port, vlanOf(cfg, id))
			fmt.Fprintf(&b, "auto %s\niface %s inet manual\n    vlan-raw-device %s\n\n", name, name, port)
		}
	}

	// the default network
	fmt.Fprintf(&b, "auto %s\n", lan)
	fmt.Fprintf(&b, "iface %s inet static\n", lan)
	fmt.Fprintf(&b, "    address %s\n", cfg.LanIP)
	fmt.Fprintf(&b, "    netmask %s\n", cfg.LanSubnet)
	if lan == "br0" {
		fmt.Fprintf(&b, "    bridge_ports %s\n", portList(defaultMembers(cfg)))
	}

	for _, n := range cfg.Networks {
		iface := networkIface(n)
		fmt.Fprintf(&b, "\nauto %s\n", iface)
		fmt.Fprintf(&b, "iface %s inet static\n", iface)
		fmt.Fprintf(&b, "    address %s\n", n.IP)
		fmt.Fprintf(&b, "    netmask %s\n", n.Netmask)
		fmt.Fprintf(&b, "    bridge_ports %s\n", portList(networkMembers(cfg, n)))
	}
	return b.String()
}

// portList is a bridge's member list; an empty bridge says so.
func portList(ports []string) string {
	if len(ports) == 0 {
		return "none"
	}
	return strings.Join(ports, " ")
}

// renderDnsmasqDHCPNetworks writes the DHCP server's file for several networks. Every network's
// interface is listed (a network without DHCP still gets DNS), and each range and its options are
// tagged with the network so that a client never receives another network's router or DNS server.
func renderDnsmasqDHCPNetworks(cfg config.NetworkConfig, lan string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "interface=%s\n", lan)
	for _, n := range cfg.Networks {
		fmt.Fprintf(&b, "interface=%s\n", networkIface(n))
	}
	if cfg.FilterOn() {
		b.WriteString("interface=lo\n") // AdGuard Home asks this server over the loopback
	}
	scope := func(tag, routerIP, mask string, servers []string, d *config.DHCPConfig, ntp bool) {
		if d == nil || !d.Enabled {
			return
		}
		fmt.Fprintf(&b, "dhcp-range=set:%s,%s,%s,%s,%s\n", tag, d.RangeStart, d.RangeEnd, mask, d.LeaseTime)
		fmt.Fprintf(&b, "dhcp-option=tag:%s,option:router,%s\n", tag, routerIP)
		fmt.Fprintf(&b, "dhcp-option=tag:%s,option:dns-server,%s\n", tag, dnsServerOption(servers, routerIP))
		if ntp {
			fmt.Fprintf(&b, "dhcp-option=tag:%s,option:ntp-server,%s\n", tag, routerIP)
		}
	}
	scope(config.DefaultNetworkID, cfg.LanIP, cfg.LanSubnet, cfg.LanDNSServers, cfg.DHCP, cfg.LanNTP)
	for _, n := range cfg.Networks {
		scope(n.ID, n.IP, n.Netmask, n.DNSServers, n.DHCP, n.NTP)
	}
	writeReservations(&b, cfg)
	return b.String()
}

// nftablesNetworkRules returns the extra lines for the input and forward chains. Without further
// networks it returns nothing, which leaves the rules exactly as they always were.
//
//   - The default network keeps full access to the router, as before. Another network may only use
//     the router's DHCP, DNS and ping: no web interface, no ssh.
//   - A network reaches the internet only if its Internet switch is on. There is no other rule for it.
//   - Two networks may talk to each other only if neither is isolated, in both directions.
func nftablesNetworkRules(cfg config.NetworkConfig, lan string) (input, forward string) {
	vpnIn, vpnFw, vpnMembers := nftVPNRules(cfg, lan)
	if !cfg.Bridged() && len(vpnMembers) == 0 {
		return "", ""
	}
	var in, fw strings.Builder
	for _, n := range cfg.Networks {
		iface := networkIface(n)
		fmt.Fprintf(&in, "        iifname \"%s\" udp dport { 53, 67 } accept\n", iface)
		fmt.Fprintf(&in, "        iifname \"%s\" tcp dport 53 accept\n", iface)
		fmt.Fprintf(&in, "        iifname \"%s\" icmp type echo-request accept\n", iface)
		if n.MDNS {
			fmt.Fprintf(&in, "        iifname \"%s\" udp dport 5353 accept\n", iface)
		}
		if n.NTP {
			fmt.Fprintf(&in, "        iifname \"%s\" udp dport 123 accept\n", iface)
		}
		if n.Filter { // the questions arrive here after the redirect
			fmt.Fprintf(&in, "        iifname \"%s\" udp dport %d accept\n", iface, DNSFilterPort)
			fmt.Fprintf(&in, "        iifname \"%s\" tcp dport %d accept\n", iface, DNSFilterPort)
		}
		if n.Internet {
			fmt.Fprintf(&fw, "        iifname \"%s\" oifname %s accept\n", iface, wanMatch(cfg))
		}
	}
	in.WriteString(vpnIn)
	fw.WriteString(vpnFw)

	members := []policyMember{{lan, !cfg.LanIsolated}}
	for _, n := range cfg.Networks {
		members = append(members, policyMember{networkIface(n), !n.Isolated})
	}
	members = append(members, vpnMembers...)
	for i := 0; i < len(members); i++ {
		for j := i + 1; j < len(members); j++ {
			if members[i].open && members[j].open {
				fmt.Fprintf(&fw, "        iifname \"%s\" oifname \"%s\" accept\n", members[i].iface, members[j].iface)
				fmt.Fprintf(&fw, "        iifname \"%s\" oifname \"%s\" accept\n", members[j].iface, members[i].iface)
			}
		}
	}
	return in.String(), fw.String()
}

// InternetIfaces are the interfaces of the networks that are let through to the internet: the default network, the networks that have
// internet access and the VPN zones that do. They are what a router with two internet connections shares between the connections.
func InternetIfaces(cfg config.NetworkConfig) []string {
	seen := map[string]bool{}
	var out []string
	add := func(iface string) {
		if iface != "" && !seen[iface] {
			seen[iface] = true
			out = append(out, iface)
		}
	}
	add(LanTarget(cfg))
	for _, n := range cfg.Networks {
		if n.Internet {
			add(networkIface(n))
		}
	}
	for _, z := range cfg.VPNZones() {
		if z.Internet {
			add(z.Iface)
		}
	}
	return out
}
