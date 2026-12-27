# Changelog

Every release of Frostline OS (the router, tags `v*`) and Frostline AP (the access point, tags `ap-v*`), newest first. Each entry
lists the commits between it and the previous release of the same product. The same text is at the top of each
[GitHub release](https://github.com/aj23-code/peakrouteos/releases).

This file is made from the commit history: `.github/scripts/changelog.sh --all > CHANGELOG.md` (run it after each release).

## Frostline AP v1.0.2-beta (2026-12-26)

Since v1.0.1-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/ap-v1.0.1-beta...ap-v1.0.2-beta)

### New

- **UI:** The Frostline icon: favicon, home-screen icon, sign-in and setup logo, sidebar badge and README (a8c0e2d)

### Under the hood

- **Go:** Go 1.27.5, which fixes six standard library vulnerabilities the release check found (net/http, http2, mime/multipart, encoding/json) (2483c02)

## Frostline OS v2.0.4-beta (2026-12-26)

Since v2.0.3-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v2.0.3-beta...v2.0.4-beta)

### New

- **UI:** The Frostline icon: favicon, home-screen icon, sign-in and setup logo, sidebar badge and README (a8c0e2d)

### Documentation

- **Readme:** Latest router and access point release buttons under the title (94a0bd8)
- Presentable README, docs index and contributor guide; release notes list what changed since the previous release (a06e6f0)
- HANDOFF.md for picking the project back up (091c194)

### Under the hood

- **Go:** Go 1.27.5, which fixes six standard library vulnerabilities the release check found (net/http, http2, mime/multipart, encoding/json) (2483c02)

## Frostline AP v1.0.1-beta (2026-12-04)

Since v1.0.0-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/ap-v1.0.0-beta...ap-v1.0.1-beta)

### New

- **Config:** Every build writes network.json version 2 (4bb20e8)
- **Networks:** The default network can be renamed and put on a VLAN; ports can carry no untagged network; ports nobody set up can carry nothing (984e520)
- **DNS:** Remote access servers can filter ads and trackers, and are listed on the DNS page (3bc7f4b)

## Frostline OS v2.0.3-beta (2026-12-04)

Since v2.0.2-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v2.0.2-beta...v2.0.3-beta)

### New

- **Config:** Every build writes network.json version 2 (4bb20e8)

## Frostline OS v2.0.2-beta (2026-12-04)

Since v2.0.1-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v2.0.1-beta...v2.0.2-beta)

### New

- **Networks:** The default network can be renamed and put on a VLAN; ports can carry no untagged network; ports nobody set up can carry nothing (984e520)

## Frostline OS v2.0.1-beta (2026-12-01)

Since v2.0.0-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v2.0.0-beta...v2.0.1-beta)

### New

- **DNS:** Remote access servers can filter ads and trackers, and are listed on the DNS page (3bc7f4b)

## Frostline AP v1.0.0-beta (2026-11-30)

Since v0.7.2-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/ap-v0.7.2-alpha...ap-v1.0.0-beta)

### New

- **Web:** Frostline's glass look, dark and light, and the menu reorganised into sections with tabs (d8b7848)

### Fixes

- **Web:** The product bugs a UI review found (81f4cec)

### Under the hood

- **Name:** The rest of what people see says Frostline (83ec869)
- **Name:** Server messages say Frostline and name the pages as the new menu does (8cb7c90)

## Frostline OS v2.0.0-beta (2026-11-30)

Since v1.9.5-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.9.5-beta...v2.0.0-beta)

### New

- **Web:** Frostline's glass look, dark and light, and the menu reorganised into sections with tabs (d8b7848)

### Fixes

- **Web:** The product bugs a UI review found (81f4cec)

### Under the hood

- **Name:** The rest of what people see says Frostline (83ec869)
- **Name:** Server messages say Frostline and name the pages as the new menu does (8cb7c90)

## Frostline AP v0.7.2-alpha (2026-11-29)

Since v0.7.1-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/ap-v0.7.1-alpha...ap-v0.7.2-alpha)

### New

- **Firewall:** Block a device from its page (68a1127)

### Fixes

- **Updates:** Add a newer image's system accounts at every start (a7b3863)

## Frostline OS v1.9.5-beta (2026-11-29)

Since v1.9.4-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.9.4-beta...v1.9.5-beta)

### Fixes

- **Updates:** Add a newer image's system accounts at every start (a7b3863)

## Frostline OS v1.9.4-beta (2026-11-29)

Since v1.9.3-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.9.3-beta...v1.9.4-beta)

### New

- **Firewall:** Block a device from its page (68a1127)

## Frostline AP v0.7.1-alpha (2026-11-29)

Since v0.7.0-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/ap-v0.7.0-alpha...ap-v0.7.1-alpha)

### New

- **Backup:** AdGuard Home's settings, the device and failover history, and the access point's monitoring token (ea7d6b8)
- **Backup:** The watched switches and access points are backed up and restored with the settings (041a764)
- **Devices:** The link speed of a device plugged straight into the router (aecc69a)
- **Devices:** Keep a Wi-Fi device's connection to its access point, network and band (6b986e4)

### Fixes

- **Devices:** A device on a watched access point is on Wi-Fi, not cable (b8c9a11)
- **LLDP:** Make the _lldpd user and group when an updated router lacks them (5b4cb35)

## Frostline OS v1.9.3-beta (2026-11-29)

Since v1.9.2-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.9.2-beta...v1.9.3-beta)

### New

- **Backup:** AdGuard Home's settings, the device and failover history, and the access point's monitoring token (ea7d6b8)
- **Backup:** The watched switches and access points are backed up and restored with the settings (041a764)

## Frostline OS v1.9.2-beta (2026-11-29)

Since v1.9.1-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.9.1-beta...v1.9.2-beta)

### New

- **Devices:** The link speed of a device plugged straight into the router (aecc69a)
- **Devices:** Keep a Wi-Fi device's connection to its access point, network and band (6b986e4)

### Fixes

- **Devices:** A device on a watched access point is on Wi-Fi, not cable (b8c9a11)

## Frostline OS v1.9.1-beta (2026-11-27)

Since v1.9.0-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.9.0-beta...v1.9.1-beta)

### Fixes

- **LLDP:** Make the _lldpd user and group when an updated router lacks them (5b4cb35)

### Under the hood

- **AP:** The access point's releases list their Debian packages and are covered by the weekly Debian check (c54cabd)

## Frostline AP v0.7.0-alpha (2026-11-27)

Since v0.6.2-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/ap-v0.6.2-alpha...ap-v0.7.0-alpha)

### New

- **Devices:** What a device asked DNS for and what the firewall says about it (c92e043)
- **Devices:** PeakRoute access points watched through their status API with a read-only token (phase 3b) (c70c424)
- **Devices:** Watched switches read over SNMP, and the switch port a device is behind (phase 3a) (62a17f7)
- **Devices:** Neighbour discovery on the LAN ports with LLDP, and the port a wired device is behind (phase 2) (239fa11)
- **Devices:** A page for each device with its usage history, when it was here and what it is doing now (phase 1) (e657bd9)
- **WAN:** Switch the traffic to a connection by hand, keep the last failover changes in a file, warn about metered connections (fc9735e)
- **WAN:** Services follow a failover: names update at once, WireGuard and OpenVPN tunnels start again through the new connection (8dd6631)
- **WAN:** Share the traffic between two connections by weight, and answer what arrives on a line through it (phase 4) (31d85fa)
- **WAN:** Each internet connection is shaped to its own speeds, and the Overview follows the active one (phase 5) (922db3f)
- **WAN:** Both connections' resolvers are used, and DDNS follows the connection that carries the traffic (5b4e7c0)
- **WAN:** Failover between two internet connections (phase 3) (55aaace)
- **WAN:** Each internet connection is watched through itself (phase 2 of failover) (8746e52)
- **WAN:** A second internet connection, routed by metric (phase 1 of failover) (9c8a41f)
- **Security:** Signed releases, vulnerability checks, Go 1.27.4 (c2771c9)
- **SQM:** Each network can have a priority and limits on the shaped internet line (49cf34b)
- **SQM:** Enter the plan's speeds or measure them, and choose what share of the line to shape to (85263ee)
- **SQM:** Smart queue management shapes the internet connection with cake against bufferbloat (f433aa5)

### Fixes

- **Security:** Code scanning findings: bounded frequency conversion, read-only permissions for the checks workflow (bd858d3)
- **Daemon:** Background work that ended with the shutdown is not started again (657cfc7)

### Under the hood

- **AP:** The access point's releases list their Debian packages and are covered by the weekly Debian check (c54cabd)
- The new kernel tests skip where user namespaces are not allowed (GitHub's runners) (a03f223)
- **Timeserver:** Wait for the port to be freed instead of 150 ms (89dc5e9)

## Frostline OS v1.9.0-beta (2026-11-27)

Since v1.8.1-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.8.1-beta...v1.9.0-beta)

### New

- **Devices:** What a device asked DNS for and what the firewall says about it (c92e043)
- **Devices:** PeakRoute access points watched through their status API with a read-only token (phase 3b) (c70c424)
- **Devices:** Watched switches read over SNMP, and the switch port a device is behind (phase 3a) (62a17f7)
- **Devices:** Neighbour discovery on the LAN ports with LLDP, and the port a wired device is behind (phase 2) (239fa11)
- **Devices:** A page for each device with its usage history, when it was here and what it is doing now (phase 1) (e657bd9)

### Documentation

- **Devices:** One watched-device record, API drivers for PeakRoute devices and SNMP for the rest (bf686bc)
- **Devices:** PeakRoute AP in the device page plan (0c6f0a5)
- **Devices:** The plan for device pages, history, LLDP and SNMP (70be301)

## Frostline OS v1.8.1-beta (2026-11-27)

Since v1.8.0-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.8.0-beta...v1.8.1-beta)

### New

- **Security:** The release workflow scans the AdGuard Home program for known vulnerabilities (report only) (a8bcaf5)
- **Security:** CPU microcode in the image, and a weekly check of what Debian has published since the newest release (4a0431a)

## Frostline OS v1.8.0-beta (2026-11-27)

Since v1.7.0-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.7.0-beta...v1.8.0-beta)

### New

- **WAN:** Switch the traffic to a connection by hand, keep the last failover changes in a file, warn about metered connections (fc9735e)
- **WAN:** Services follow a failover: names update at once, WireGuard and OpenVPN tunnels start again through the new connection (8dd6631)
- **WAN:** Share the traffic between two connections by weight, and answer what arrives on a line through it (phase 4) (31d85fa)
- **WAN:** Each internet connection is shaped to its own speeds, and the Overview follows the active one (phase 5) (922db3f)
- **WAN:** Both connections' resolvers are used, and DDNS follows the connection that carries the traffic (5b4e7c0)
- **WAN:** Failover between two internet connections (phase 3) (55aaace)
- **WAN:** Each internet connection is watched through itself (phase 2 of failover) (8746e52)
- **WAN:** A second internet connection, routed by metric (phase 1 of failover) (9c8a41f)

### Documentation

- **WAN:** The plan for a second internet connection, failover and load balancing (35d6953)

### Under the hood

- The new kernel tests skip where user namespaces are not allowed (GitHub's runners) (a03f223)
- **Timeserver:** Wait for the port to be freed instead of 150 ms (89dc5e9)

## Frostline OS v1.7.0-beta (2026-11-27)

Since v1.6.1-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.6.1-beta...v1.7.0-beta)

### New

- **Security:** Signed releases, vulnerability checks, Go 1.27.4 (c2771c9)

### Fixes

- **Ci:** The signing step names were not valid YAML (50067f0)
- **Security:** Code scanning findings: bounded frequency conversion, read-only permissions for the checks workflow (bd858d3)

## Frostline OS v1.6.1-beta (2026-11-27)

Since v1.6.0-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.6.0-beta...v1.6.1-beta)

### Fixes

- **Daemon:** Background work that ended with the shutdown is not started again (657cfc7)

## Frostline OS v1.6.0-beta (2026-11-26)

Since v1.4.1-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.4.1-beta...v1.6.0-beta)

### New

- **SQM:** Each network can have a priority and limits on the shaped internet line (49cf34b)
- **SQM:** Enter the plan's speeds or measure them, and choose what share of the line to shape to (85263ee)
- **SQM:** Smart queue management shapes the internet connection with cake against bufferbloat (f433aa5)

### Documentation

- **IPV6:** The maintainer's answers to the open questions (d3d4c66)
- **IPV6:** The plan for IPv6, with what exists, the design, the phases and the open questions (6691783)

## Frostline AP v0.6.2-alpha (2026-11-24)

Since v0.6.1-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/ap-v0.6.1-alpha...ap-v0.6.2-alpha)

### New

- **Image:** Watchdogs: the daemon is restarted when its web server stops answering, and the machine when it hangs (9fe6782)
- **Clients:** Removing a device also takes its DHCP reservation out of the draft (33b7214)
- **Clients:** A device that is gone can be removed from the Clients list (fee8a73)
- **Filtering:** The nicknames given on the Clients page become named clients in AdGuard Home (7ca5018)
- **DNS:** A network can have its DNS filtered by AdGuard Home, which runs on the router (d7c72b2)

### Fixes

- **Clients:** A nickname replaces the device's own name on the Clients page (a738fa7)
- **DNS:** AdGuard Home may use netlink, and the filtering choice moves to the DNS page (1a06f11)

## Frostline OS v1.4.1-beta (2026-11-24)

Since v1.4.0-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.4.0-beta...v1.4.1-beta)

### New

- **Image:** Watchdogs: the daemon is restarted when its web server stops answering, and the machine when it hangs (9fe6782)

## Frostline OS v1.4.0-beta (2026-11-24)

Since v1.2.1-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.2.1-beta...v1.4.0-beta)

### New

- **Clients:** Removing a device also takes its DHCP reservation out of the draft (33b7214)
- **Clients:** A device that is gone can be removed from the Clients list (fee8a73)
- **Filtering:** The nicknames given on the Clients page become named clients in AdGuard Home (7ca5018)

### Fixes

- **Clients:** A nickname replaces the device's own name on the Clients page (a738fa7)

## Frostline OS v1.2.1-beta (2026-11-24)

Since v1.2.0-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.2.0-beta...v1.2.1-beta)

### Fixes

- **DNS:** AdGuard Home may use netlink, and the filtering choice moves to the DNS page (1a06f11)

## Frostline OS v1.2.0-beta (2026-11-24)

Since v1.0.4-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.0.4-beta...v1.2.0-beta)

### New

- **DNS:** A network can have its DNS filtered by AdGuard Home, which runs on the router (d7c72b2)

## Frostline AP v0.6.1-alpha (2026-11-24)

Since v0.6.0-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/ap-v0.6.0-alpha...ap-v0.6.1-alpha)

### New

- **Time:** A network can be served the time, the default server is real, and a machine with no clock chip is warned (002e2f4)
- **Networks:** A network can share mDNS with the others that have it on (6dd4d61)

### Fixes

- **Networks:** A bridge the new configuration no longer names is removed after networking restarts (2b212a9)

### Under the hood

- **Image:** Every build adds trixie-security and trixie-updates and upgrades all packages (6f8690d)
- **Wanhealth:** The tests' clock follows today instead of a fixed October date (8aa597a)

## Frostline OS v1.0.4-beta (2026-11-24)

Since v1.0.3-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.0.3-beta...v1.0.4-beta)

### Under the hood

- **Image:** Every build adds trixie-security and trixie-updates and upgrades all packages (6f8690d)

## Frostline OS v1.0.3-beta (2026-11-23)

Since v1.0.1-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.0.1-beta...v1.0.3-beta)

### New

- **Time:** A network can be served the time, the default server is real, and a machine with no clock chip is warned (002e2f4)
- **Networks:** A network can share mDNS with the others that have it on (6dd4d61)

### Fixes

- **Image:** Dbus is installed with avahi-daemon, whose bus dependency debootstrap cannot resolve (bc15186)

### Under the hood

- Checkout and setup-go move to v7, which run on Node 24 (04d3eb6)

## Frostline OS v1.0.1-beta (2026-11-10)

Since v1.0.0-beta. [Commits](https://github.com/aj23-code/peakrouteos/compare/v1.0.0-beta...v1.0.1-beta)

### New

- **U6+:** Install.sh update puts a new build into slot b, on trial (6e3afd0)
- **Update:** The U6+ installs updates itself, through U-Boot, on trial (0cf90f0)

### Fixes

- **Networks:** A bridge the new configuration no longer names is removed after networking restarts (2b212a9)
- **Release ap:** Install the qemu package the runner has (Ubuntu 26.04 has no qemu-user-static of its own) (51c6f34)

### Documentation

- **Notes:** The first router and PeakRoute AP releases, and why release-ap's first run failed (cc3a519)

### Under the hood

- **Wanhealth:** The tests' clock follows today instead of a fixed October date (8aa597a)

## Frostline AP v0.6.0-alpha (2026-10-31)

Since v0.5.1-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/ap-v0.5.1-alpha...ap-v0.6.0-alpha)

### New

- **U6+:** Install.sh update puts a new build into slot b, on trial (6e3afd0)
- **Update:** The U6+ installs updates itself, through U-Boot, on trial (0cf90f0)

## Frostline AP v0.5.1-alpha (2026-10-31)

### New

- **Release:** PeakRoute AP releases on ap-v* tags, with an update bundle for the U6+ (eaae6d4)
- **Release:** Release files are named for their product, processors and board (27847e5)
- **U6+:** PeakRoute AP on the UniFi 6 Plus; 5 GHz on an automatic channel works (12b12d5)
- **Wizard:** An access point asks for its Wi-Fi network straight away (392553e)
- **Update:** A bundle names its product, board and processors, and goes only onto the same (28e5387)
- **AP:** PeakRoute AP is its own build; access point mode uses less memory (5db7828)
- **Backup:** Nicknames and device history are in the backup; the backup is audited end to end (10fa104)
- **Clients:** Nicknames for devices in the client list (70b705f)
- **Clients:** Devices with an address of their own are listed as Static (3960c2d)
- **Usage:** Per-device usage counted by the kernel instead of a packet capture (TODO #22) (dc66041)
- **DHCP:** Reserved addresses, a fixed address for a device set on the router (e55012a)
- **Settings:** A factory reset button (1984df2)
- **Updates:** A/B root slots, a data partition and update bundles (b829d23)
- **Setup:** Welcome asks new or restore, then what the device is (97bea31)
- **AP:** A home page for access point mode, VLANs on Wi-Fi, extender and link choices (fde3cb3)
- **Image:** A flashable disk image replaces the ISO, the installer and the console setup (cc031bb)
- **Wireless:** Collapsible sections, outdoor-link behaviour apart from normal Wi-Fi (008e8aa)
- **Wireless:** Scan for Wi-Fi networks to join (99d1fb3)
- **AP:** Access point mode, Wi-Fi in the wizard, the kernel's regulatory country (e67620f)
- **Wireless:** Wi-Fi client adapters, the internet over Wi-Fi and point-to-point links (dcee9f7)
- **Bootstrap:** A setup network so the welcome page can be reached (38a6d2b)
- **Setup:** The wizard administrator is the console login too (71ec471)
- **Setup:** First-run wizard with new-router and restore paths (d70c56f)
- **Backup:** Backup and restore (572a6e8)
- **Diagnostics:** Ping, traceroute and a connection test (e479f95)
- **Certificates:** The Certificates page (75867e3)
- **VPN:** A QR code for a WireGuard device's file (212b619)
- **VPN:** The OpenVPN half of the VPN page, and the documentation (00fb250)
- **VPN:** The OpenVPN API (3f5e541)
- **VPN:** OpenVPN files, device files, the start script and the .ovpn files (e34965b)
- **VPN:** The OpenVPN model: authority, remote access, site tunnels (0bbdb4f)
- **VPN:** The built-in certificate authority for OpenVPN (d91c9a3)
- **VPN:** The VPN page with Site to site and Client VPN tabs (1fa041e)
- **VPN:** WireGuard model, firewall zones and translator (1ea68cc)
- **DDNS:** Dynamic DNS (4f6340f)
- **Settings:** Restart and power off, and the page regrouped (d949e69)
- **Settings:** Syslog forwarding, and a syslog test on Diagnostics (c8a9afb)
- **Settings:** Time zone and time servers (3745d57)
- **Settings:** The host name becomes the machine's name (cfb9120)
- **Admins:** The Administrators page, with administrator and read-only roles (7e3c145)
- **Logs:** The Logs page becomes System logs, and the journal gets a size limit (2788d72)
- **Firewall:** A Firewall, Logs page for the firewall log (c01565c)
- **Firewall:** A log store of its own for the packets that rules with logging matched (788ed2b)
- **Diagnostics:** The DNS lookup becomes a described tool on a new Diagnostics page (873dce8)
- **DNS:** Name the two cards Upstream DNS and Local DNS (3594f10)
- **Settings:** The router's host name moves to Settings; Settings and DNS cards get room (847681b)
- **DNS:** Lookup test on the DNS page (f654dd5)
- **DNS:** The DNS page, the local domain on Settings, and the Internet page pointing to it (f09311c)
- **DNS:** API for the upstream servers, per-network DNS, local names, forwarded domains and the local domain (b6b275b)
- **DNS:** Write each network's DNS servers, the local domain, local names and forwarded domains for dnsmasq (5c86e20)
- **DNS:** Model, validation and review lines for the domain, local names, domain forwarding and per-network DNS servers (8202946)
- **Firewall:** Every default line that comes from a Local Networks switch says so (b3503ef)
- **Firewall:** One default line for the other Local Networks that can be reached, naming them (2ddb32b)
- **Firewall:** Lay the Rules page out in the order it is applied: system rules, your rules, defaults (c83ddf9)
- **Firewall:** Number the user's rules by priority and move the locked built-in rules below them (171b453)
- **Firewall:** Logging - rules with log on, read back as a Logged traffic card on the Rules page (23e538f)
- **Firewall:** Connections page (connection table with names, NAT, data and filters) (586af6f)
- **Firewall:** Port forwarding page (5288d40)
- **Firewall:** Rules page with fixed lines, add/edit/reorder/switch/delete and hit counts (3b9a83b)
- **Firewall:** API for rules, port forwards, ordering, fixed policy lines and hit counters (5c98af8)
- **Firewall:** Write rules and port forwards into the nftables ruleset (f29d738)
- **Firewall:** Rule and port-forward model with validation, review lines and shadow detection (f4df671)
- **WAN:** Uplink API and the complete Internet connection card (2501ff7)
- **WAN:** Render the WAN's VLAN, MAC, MTU, host name and PPPoE login; firewall follows the WAN device; MSS clamp (d9df099)
- **WAN:** Model, validation and review lines for PPPoE, VLAN, MTU, MAC clone and DHCP host name (aef9391)
- **Settings:** The country is a router setting (System, Settings); Wi-Fi uses it. Connected devices leave the Wireless page (5e6add3)
- **Clients:** Online/offline status and last seen for every lease (30ab9b6)
- **Clients:** The Connection column is a Wi-Fi or Ethernet icon (497f3a9)
- **Wifi:** Connected devices on the Wireless page; leases say whether a device is on Wi-Fi or wired (b2e5aef)
- **Wifi:** Wireless page edits the country, each adapter's access point settings and the Wi-Fi networks (with band steering) (4460de0)
- **Wifi:** API for the country, adapter radio settings and Wi-Fi networks; a Local Network in use by Wi-Fi cannot be deleted (5d8a9a8)
- **Wifi:** Render hostapd configurations and run them from one wifi service (bfea067)
- **Wifi:** Config model, validation, channel rules and review lines for Wi-Fi networks (5478dd9)
- **Ports:** Wi-Fi adapters are not ports (e9baffd)
- **Wireless:** Wireless page that finds Wi-Fi adapters and what they can do; wireless packages in the image (ddae1c9)
- **UI:** Draw the Internet chart in the Traffic chart's style (9371cd1)
- **UI:** Show the VLAN ID next to each network name on the Ports page (9c99be7)
- **UI:** Choose a network from a dropdown on the Local Networks page (e6ed728)
- **UI:** Add networks and VLANs on the Local Networks page, native and tagged networks on Ports (9h) (b0b8ad4)
- **API:** Create, edit and delete networks; native and tagged networks on ports (d660078)
- **Networks:** Build networks the standard Debian way and add bridge-utils and vlan to the image (6a4e13b)
- **Networks:** Render several networks as a VLAN-aware bridge with per-network firewall rules (21a8e66)
- **Networks:** Config model, validation and diff for additional local networks (e8d8ec1)
- **UI:** Routes page with the static routes editor and the live routing table (9g) (9d5ef1d)
- **Routes:** Static routes in the config, validated and applied by the translator (6ca0a47)
- **UI:** Capitalize Local Networks in the menu, page title and Overview card (3161c50)
- **UI:** WAN facts move into the Overview's Internet card; Networks becomes Local networks (3191a29)
- **UI:** Device card as one card with a vertical list of specs (29daf35)
- **UI:** Drop the status badge from the Overview header (decdf2e)
- **UI:** Device card at the top of the Overview (7d6c20d)
- **UI:** Redesign the Overview around internet health and the network (19b5d0f)
- **UI:** WAN usage on the Internet page (6be8fa5)
- **WAN:** Uptime percentages and an outage list on the Internet page (6f92f13)
- **WAN:** Measure the gateway too and say where the connection breaks (3333538)
- **UI:** Internet page shows the latency chart below the connection settings (f6ff517)
- **UI:** Internet page with WAN settings and latency health chart (9f) (28144a4)
- **UI:** Ports and Networks editor pages (9e) (53efe83)
- **API:** Endpoints to edit port roles and the LAN network (9e backend) (0559d94)
- **UI:** Responsive layout, one site for desktop, tablet and phone (271943f)
- **UI:** Reorganize the sidebar (OPNsense-style groups, two levels, search) (ebe0455)
- **UI:** Uncommitted-changes banner, review dialog and confirm countdown (9d) (40ea130)
- **API:** Config endpoints for review/commit/confirm/revert/discard (9c) (c375651)
- **Pipeline:** Review/commit/confirm/revert service with a 60s safety net (9c) (951f29b)
- Apply snapshots, Restore and Manager.RevertNetwork (9c) (56704b8)
- **Translator:** Apply engine with pre-checks and rollback (9c) (216db69)
- **Config:** Router LAN defaults and DHCP import at startup (9c) (7400f30)
- **Security:** CSRF tokens for state-changing requests, POST-only logout (#19) (6c20137)
- **Translator:** Render system files from network.json and plan changes (9b) (edb4328)
- **Config:** Stage files come and go with real changes (ed228e4)
- **Config:** Network validation, DHCP model and change diff (9a) (62511f3)
- **Auth:** Configurable session timeout, expired-session janitor (8428a5a)
- **Setup:** Validate admin username/password and require confirmation (5fb8dde)
- Add Devices page and physical NIC discovery, add TODO worklist (0629965)
- **DHCP:** Implement active lease telemetry and standardize static asset structure (6ede107)
- Complete initial OS setup wizard, DHCP stack (530bc58)
- Finalize ISO installer build, EFI GRUB pathing, and cahnged to debian base (9aa53e5)
- Complete initial setup wizard, multi-user auth model, and session manager (66cb448)

### Fixes

- **U6+:** Install.sh writes U-Boot's settings in the form the device's fw_setenv reads (5f6af3f)
- **Wifi:** 5 GHz on an automatic channel stays off the radar channels (4be0247)
- **AP:** The link rates show the right way round; the certificate names the access point's address (2abbbb9)
- **Wifi:** Hostapd logs with -f (Debian's has no -s); U6+ leaves its crypto engine out (e75f38b)
- **Usage:** The counting table loads itself when it is missing (988f452)
- **VPN:** The check before a WireGuard commit fails when wg-quick does (c7d740c)
- **DHCP:** A network edit that would strand a reserved address is refused at once (12eddbc)
- **AP:** The access point's bridge no longer fails the change when its main router does not answer (47d0663)
- **Syslog:** Closing the journal follower from two places no longer hangs (c791c7a)
- **Overview:** Client table columns line up, and clients show their traffic (b7410dd)
- **Network:** A WAN without a lease no longer fails the apply (a7c90e5)
- **Version:** One source for the version, taken from git when not given (201f778)
- **Setup:** The extender is greyed out unless two different adapters can do it (75b3a5d)
- CPU temperature and memory, stale temp files, CSP, and the checks script (b3278a0)
- **Certificates:** The authority certificate is labelled and under the web interface card (a61c90f)
- **Certificates:** Uploading your own certificate is part of the web interface card (5f24a12)
- **Security:** Constant-time login and drop the username sanitizer (2d832b8)
- **Config:** Crash-safe atomic file writes via a shared fsutil helper (93a18ab)
- **Stats:** Sample /proc only in the background poller (832332b)
- **Security:** Escape lease, client and interface data rendered via innerHTML (4563e07)
- **Security:** Validate and atomically install uploaded TLS certs (0884898)
- **Network:** Finalize stateful forwarding rules and nat masquerade, set web app to port 443 for security (ab13667)

### Interface

- The disk card lists the root and the data partition (bb8d330)
- No line under the Clients count any more (9dba6ad)
- Fixes from looking at the pages in a browser (c8019a7)
- A refresh stays on the page, and Back goes to the last page (2e63684)
- Reserve scrolls to the new row on the DHCP page (d339f55)
- Reserve and Unreserve on the Clients page, with the draft said in brackets (ebbc943)
- Say under the Clients count that statically set devices are not listed (403cffc)
- The offline count is grey, not red (1a0a741)
- The Clients count is header-sized, green for online and red for offline (e0aaa6f)
- Clients table header without the redundant title (39ab0e8)
- The Clients page names each device's network (9994503)
- Clients under Network, DHCP under Services (783b2d8)
- A Clients menu with a DHCP page of its own (71ad448)
- Traffic is no longer a sidebar entry (11a6566)

### Faster

- **Traffic db:** Persist one averaged row per interface per minute (3da8dd6)
- **Traffic db:** Record physical NICs only, flush every 60s, fix retention/vacuum (c01c7fb)

### Under the hood

- Skip the namespace tests where user namespaces are forbidden (2b4eb76)
- Name the two results of sampleRules instead of a multi-line return (058c0c1)
- Lists instead of aligned maps in two tests; check.sh shows the gofmt diff (674aabf)
- Fix a test that aged out and one that depends on the network (0de4d68)
- Gofmt the diagnostics tests (987377b)
- **VPN:** From the OpenVPN mutation run (72b8e4d)
- **VPN:** Helpers of the VPN settings, render-time limits and optional lines (f0c7e2c)
- Read config from the Manager in memory instead of from disk (afbcd5e)
- **Config:** Make Manager the single, safe owner of configuration (699e5ae)
- Working meraki style traffic charts for WAN/LAN ints, implment basic log viewer (e746307)
- Release 0.6.7-alpha: add telemetry, flatten structure, and update JS parsing (ee70d28)
- Night 3: add LAN IP validation, refactor setup handler, and integrate LBU persistence (bc1cc10)
- Night 2 milestones: TLS management, security headers, rate limiting, and Alpine LBU persistence (d45d5f8)

## Frostline OS v1.0.0-beta (2026-10-31)

Since v0.9.9-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.9.9-alpha...v1.0.0-beta)

### New

- **Release:** PeakRoute AP releases on ap-v* tags, with an update bundle for the U6+ (eaae6d4)
- **Release:** Release files are named for their product, processors and board (27847e5)
- **U6+:** PeakRoute AP on the UniFi 6 Plus; 5 GHz on an automatic channel works (12b12d5)

### Fixes

- **U6+:** Install.sh writes U-Boot's settings in the form the device's fw_setenv reads (5f6af3f)
- **Wifi:** 5 GHz on an automatic channel stays off the radar channels (4be0247)
- **AP:** The link rates show the right way round; the certificate names the access point's address (2abbbb9)
- **Wifi:** Hostapd logs with -f (Debian's has no -s); U6+ leaves its crypto engine out (e75f38b)

## Frostline OS v0.9.9-alpha (2026-10-30)

Since v0.9.8-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.9.8-alpha...v0.9.9-alpha)

### New

- **Wizard:** An access point asks for its Wi-Fi network straight away (392553e)
- **Update:** A bundle names its product, board and processors, and goes only onto the same (28e5387)
- **AP:** PeakRoute AP is its own build; access point mode uses less memory (5db7828)

## Frostline OS v0.9.8-alpha (2026-10-22)

Since v0.9.5-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.9.5-alpha...v0.9.8-alpha)

### New

- **Backup:** Nicknames and device history are in the backup; the backup is audited end to end (10fa104)
- **Clients:** Nicknames for devices in the client list (70b705f)

### Fixes

- **Image:** The data partition grows to fill the disk (d711a5b)
- **Usage:** The counting table loads itself when it is missing (988f452)

### Documentation

- The smaller image is not pursued (a4d1154)

### Under the hood

- The checks workflow runs by hand only (e894df4)

## Frostline OS v0.9.5-alpha (2026-10-21)

Since v0.9.0-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.9.0-alpha...v0.9.5-alpha)

### New

- **Image:** Limits on what the daemon service can do (TODO #21) (eb246fe)
- **Clients:** Devices with an address of their own are listed as Static (3960c2d)
- **Usage:** Per-device usage counted by the kernel instead of a packet capture (TODO #22) (dc66041)
- **DHCP:** Reserved addresses, a fixed address for a device set on the router (e55012a)
- **Settings:** A factory reset button (1984df2)

### Fixes

- **VPN:** The check before a WireGuard commit fails when wg-quick does (c7d740c)
- **DHCP:** A network edit that would strand a reserved address is refused at once (12eddbc)
- **AP:** The access point's bridge no longer fails the change when its main router does not answer (47d0663)
- **Syslog:** Closing the journal follower from two places no longer hangs (c791c7a)
- **Overview:** Client table columns line up, and clients show their traffic (b7410dd)
- **Network:** A WAN without a lease no longer fails the apply (a7c90e5)

### Interface

- The disk card lists the root and the data partition (bb8d330)
- No line under the Clients count any more (9dba6ad)
- Fixes from looking at the pages in a browser (c8019a7)
- A refresh stays on the page, and Back goes to the last page (2e63684)
- Reserve scrolls to the new row on the DHCP page (d339f55)
- Reserve and Unreserve on the Clients page, with the draft said in brackets (ebbc943)
- Say under the Clients count that statically set devices are not listed (403cffc)
- The offline count is grey, not red (1a0a741)
- The Clients count is header-sized, green for online and red for offline (e0aaa6f)
- Clients table header without the redundant title (39ab0e8)
- The Clients page names each device's network (9994503)
- Clients under Network, DHCP under Services (783b2d8)
- A Clients menu with a DHCP page of its own (71ad448)
- Traffic is no longer a sidebar entry (11a6566)

### Documentation

- Screenshots for DNS, DHCP and Clients; TODO 9k and 9 done (64a1bad)
- The notes say the offline count is grey (018744e)

### Under the hood

- Pretend most devices answer, so the Clients page shows online and offline (9494c79)
- Update README.md (ece8317)

## Frostline OS v0.9.0-alpha (2026-10-20)

Since v0.7.0-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.7.0-alpha...v0.9.0-alpha)

### New

- **Updates:** A/B root slots, a data partition and update bundles (b829d23)
- **Image:** Size the image to what is in it (bcf725a)
- **Setup:** Welcome asks new or restore, then what the device is (97bea31)
- **AP:** A home page for access point mode, VLANs on Wi-Fi, extender and link choices (fde3cb3)
- **Image:** A flashable disk image replaces the ISO, the installer and the console setup (cc031bb)
- **Wireless:** Collapsible sections, outdoor-link behaviour apart from normal Wi-Fi (008e8aa)
- **Wireless:** Scan for Wi-Fi networks to join (99d1fb3)
- **AP:** Access point mode, Wi-Fi in the wizard, the kernel's regulatory country (e67620f)
- **Wireless:** Wi-Fi client adapters, the internet over Wi-Fi and point-to-point links (dcee9f7)
- **Bootstrap:** A setup network so the welcome page can be reached (38a6d2b)
- **Setup:** The wizard administrator is the console login too (71ec471)
- **Setup:** First-run wizard with new-router and restore paths (d70c56f)
- **Backup:** Backup and restore (572a6e8)
- **Diagnostics:** Ping, traceroute and a connection test (e479f95)
- **Certificates:** The Certificates page (75867e3)
- **VPN:** A QR code for a WireGuard device's file (212b619)
- **VPN:** The OpenVPN half of the VPN page, and the documentation (00fb250)
- **VPN:** The OpenVPN API (3f5e541)
- **VPN:** OpenVPN files, device files, the start script and the .ovpn files (e34965b)
- **VPN:** The OpenVPN model: authority, remote access, site tunnels (0bbdb4f)
- **VPN:** The built-in certificate authority for OpenVPN (d91c9a3)
- **VPN:** The VPN page with Site to site and Client VPN tabs (1fa041e)
- **VPN:** WireGuard model, firewall zones and translator (1ea68cc)
- **DDNS:** Dynamic DNS (4f6340f)
- **Settings:** Restart and power off, and the page regrouped (d949e69)
- **Settings:** Syslog forwarding, and a syslog test on Diagnostics (c8a9afb)
- **Settings:** Time zone and time servers (3745d57)
- **Settings:** The host name becomes the machine's name (cfb9120)
- **Admins:** The Administrators page, with administrator and read-only roles (7e3c145)
- **Logs:** The Logs page becomes System logs, and the journal gets a size limit (2788d72)
- **Firewall:** A Firewall, Logs page for the firewall log (c01565c)
- **Firewall:** A log store of its own for the packets that rules with logging matched (788ed2b)
- **Diagnostics:** The DNS lookup becomes a described tool on a new Diagnostics page (873dce8)
- **DNS:** Name the two cards Upstream DNS and Local DNS (3594f10)
- **Settings:** The router's host name moves to Settings; Settings and DNS cards get room (847681b)
- **DNS:** Lookup test on the DNS page (f654dd5)
- **DNS:** The DNS page, the local domain on Settings, and the Internet page pointing to it (f09311c)
- **DNS:** API for the upstream servers, per-network DNS, local names, forwarded domains and the local domain (b6b275b)
- **DNS:** Write each network's DNS servers, the local domain, local names and forwarded domains for dnsmasq (5c86e20)
- **DNS:** Model, validation and review lines for the domain, local names, domain forwarding and per-network DNS servers (8202946)
- **Firewall:** Every default line that comes from a Local Networks switch says so (b3503ef)
- **Firewall:** One default line for the other Local Networks that can be reached, naming them (2ddb32b)
- **Firewall:** Lay the Rules page out in the order it is applied: system rules, your rules, defaults (c83ddf9)
- **Firewall:** Number the user's rules by priority and move the locked built-in rules below them (171b453)
- **Firewall:** Logging - rules with log on, read back as a Logged traffic card on the Rules page (23e538f)
- **Firewall:** Connections page (connection table with names, NAT, data and filters) (586af6f)
- **Firewall:** Port forwarding page (5288d40)
- **Firewall:** Rules page with fixed lines, add/edit/reorder/switch/delete and hit counts (3b9a83b)
- **Firewall:** API for rules, port forwards, ordering, fixed policy lines and hit counters (5c98af8)
- **Firewall:** Write rules and port forwards into the nftables ruleset (f29d738)
- **Firewall:** Rule and port-forward model with validation, review lines and shadow detection (f4df671)
- **WAN:** Uplink API and the complete Internet connection card (2501ff7)
- **WAN:** Render the WAN's VLAN, MAC, MTU, host name and PPPoE login; firewall follows the WAN device; MSS clamp (d9df099)
- **WAN:** Model, validation and review lines for PPPoE, VLAN, MTU, MAC clone and DHCP host name (aef9391)
- **Settings:** The country is a router setting (System, Settings); Wi-Fi uses it. Connected devices leave the Wireless page (5e6add3)
- **Clients:** Online/offline status and last seen for every lease (30ab9b6)
- **Clients:** The Connection column is a Wi-Fi or Ethernet icon (497f3a9)
- **Wifi:** Connected devices on the Wireless page; leases say whether a device is on Wi-Fi or wired (b2e5aef)
- **Wifi:** Wireless page edits the country, each adapter's access point settings and the Wi-Fi networks (with band steering) (4460de0)
- **Wifi:** API for the country, adapter radio settings and Wi-Fi networks; a Local Network in use by Wi-Fi cannot be deleted (5d8a9a8)
- **Wifi:** Render hostapd configurations and run them from one wifi service (bfea067)
- **Wifi:** Config model, validation, channel rules and review lines for Wi-Fi networks (5478dd9)
- **Ports:** Wi-Fi adapters are not ports (e9baffd)
- **Wireless:** Wireless page that finds Wi-Fi adapters and what they can do; wireless packages in the image (ddae1c9)
- **UI:** Draw the Internet chart in the Traffic chart's style (9371cd1)
- **UI:** Show the VLAN ID next to each network name on the Ports page (9c99be7)
- **UI:** Choose a network from a dropdown on the Local Networks page (e6ed728)
- **UI:** Add networks and VLANs on the Local Networks page, native and tagged networks on Ports (9h) (b0b8ad4)
- **API:** Create, edit and delete networks; native and tagged networks on ports (d660078)
- **Networks:** Build networks the standard Debian way and add bridge-utils and vlan to the image (6a4e13b)
- **Networks:** Render several networks as a VLAN-aware bridge with per-network firewall rules (21a8e66)
- **Networks:** Config model, validation and diff for additional local networks (e8d8ec1)
- **UI:** Routes page with the static routes editor and the live routing table (9g) (9d5ef1d)
- **Routes:** Static routes in the config, validated and applied by the translator (6ca0a47)
- **UI:** Capitalize Local Networks in the menu, page title and Overview card (3161c50)
- **UI:** WAN facts move into the Overview's Internet card; Networks becomes Local networks (3191a29)
- **UI:** Device card as one card with a vertical list of specs (29daf35)
- **UI:** Drop the status badge from the Overview header (decdf2e)
- **UI:** Device card at the top of the Overview (7d6c20d)
- **UI:** Redesign the Overview around internet health and the network (19b5d0f)
- **UI:** WAN usage on the Internet page (6be8fa5)
- **WAN:** Uptime percentages and an outage list on the Internet page (6f92f13)
- **WAN:** Measure the gateway too and say where the connection breaks (3333538)
- **UI:** Internet page shows the latency chart below the connection settings (f6ff517)
- **UI:** Internet page with WAN settings and latency health chart (9f) (28144a4)
- **UI:** Ports and Networks editor pages (9e) (53efe83)
- **API:** Endpoints to edit port roles and the LAN network (9e backend) (0559d94)
- **UI:** Responsive layout, one site for desktop, tablet and phone (271943f)
- **UI:** Reorganize the sidebar (OPNsense-style groups, two levels, search) (ebe0455)
- **UI:** Uncommitted-changes banner, review dialog and confirm countdown (9d) (40ea130)
- **API:** Config endpoints for review/commit/confirm/revert/discard (9c) (c375651)
- **Pipeline:** Review/commit/confirm/revert service with a 60s safety net (9c) (951f29b)
- Apply snapshots, Restore and Manager.RevertNetwork (9c) (56704b8)
- **Translator:** Apply engine with pre-checks and rollback (9c) (216db69)
- **Config:** Router LAN defaults and DHCP import at startup (9c) (7400f30)
- **Security:** CSRF tokens for state-changing requests, POST-only logout (#19) (6c20137)
- **Translator:** Render system files from network.json and plan changes (9b) (edb4328)
- **Config:** Stage files come and go with real changes (ed228e4)
- **Config:** Network validation, DHCP model and change diff (9a) (62511f3)
- **Auth:** Configurable session timeout, expired-session janitor (8428a5a)
- **Setup:** Validate admin username/password and require confirmation (5fb8dde)
- **Installer:** Auto-start peakroute-install on the live ISO (1193a68)
- Add Devices page and physical NIC discovery, add TODO worklist (0629965)

### Fixes

- **Image:** The initramfs check failed on a pipe, not on the script (b05a9a3)
- **Version:** One source for the version, taken from git when not given (201f778)
- **Image:** Build where debootstrap can work, and stop at the first error (887876b)
- **Setup:** The extender is greyed out unless two different adapters can do it (75b3a5d)
- CPU temperature and memory, stale temp files, CSP, and the checks script (b3278a0)
- **Certificates:** The authority certificate is labelled and under the web interface card (a61c90f)
- **Certificates:** Uploading your own certificate is part of the web interface card (5f24a12)
- **Security:** Constant-time login and drop the username sanitizer (2d832b8)
- **Config:** Crash-safe atomic file writes via a shared fsutil helper (93a18ab)
- **Stats:** Sample /proc only in the background poller (832332b)
- **Security:** Escape lease, client and interface data rendered via innerHTML (4563e07)
- **Security:** Validate and atomically install uploaded TLS certs (0884898)
- **Security:** Require a session for /api/v1/cert/upload, add requireAuth (fe158ec)
- **Dev:** Keep -dev runtime state in ./dev-data instead of the repo root (0bb012b)

### Faster

- **Traffic db:** Persist one averaged row per interface per minute (3da8dd6)
- **Traffic db:** Record physical NICs only, flush every 60s, fix retention/vacuum (c01c7fb)

### Documentation

- Say why the disk image is about 6.6 GB, in the docs, the notes, the release text and a README (bb978e3)
- Root is locked, not passwordless; say the known limits (f8495dc)
- The root grow and routing work on real hardware (9a3857a)
- The image booted to the welcome page on real hardware (717bef6)
- **Todo:** Backup and restore goes second to last, before the image (4829930)
- **Todo:** The log plan (firewall log store, system logs, syslog forwarding) (10abf9c)
- **DNS:** Design for the router's DNS server, per-network DNS and local names (6f73a8a)
- **Firewall:** Design for per-interface rules, port forwarding and connections (92de187)
- Start NOTES.md, the living notes for the eventual documentation (d9adb20)
- **Todo:** Fold #12 leftovers into #23 (0d99b19)

### Under the hood

- Skip the namespace tests where user namespaces are forbidden (2b4eb76)
- Name the two results of sampleRules instead of a multi-line return (058c0c1)
- Lists instead of aligned maps in two tests; check.sh shows the gofmt diff (674aabf)
- Fix a test that aged out and one that depends on the network (0de4d68)
- Ignore built update bundles (bfba67b)
- Updates come from aj23-code/peakrouteos by default (d639c07)
- Gofmt the diagnostics tests (987377b)
- **VPN:** From the OpenVPN mutation run (72b8e4d)
- **VPN:** Helpers of the VPN settings, render-time limits and optional lines (f0c7e2c)
- Read config from the Manager in memory instead of from disk (afbcd5e)
- **Config:** Make Manager the single, safe owner of configuration (699e5ae)
- Run debootstrap natively on Ubuntu instead of in a container (6b2ac81)
- Add .gitignore, record repo cleanup in TODO (a98a496)

## Frostline OS v0.7.0-alpha (2026-09-29)

Since v0.6.5-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.6.5-alpha...v0.7.0-alpha)

### Under the hood

- Working meraki style traffic charts for WAN/LAN ints, implment basic log viewer (e746307)
- Release 0.6.7-alpha: add telemetry, flatten structure, and update JS parsing (ee70d28)

## Frostline OS v0.6.7-alpha (2026-09-28)

Since v0.6.5-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.6.5-alpha...v0.6.7-alpha)

### Under the hood

- Release 0.6.5-alpha: flatten telemetry stats structure and update JS parser (fa9acf4)

## Frostline OS v0.6.5-alpha (2026-09-23)

Since v0.6.0-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.6.0-alpha...v0.6.5-alpha)

### New

- **DHCP:** Implement active lease telemetry and standardize static asset structure (6ede107)

## Frostline OS v0.6.0-alpha (2026-09-22)

Since v0.5.0-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.5.0-alpha...v0.6.0-alpha)

### Fixes

- **Network:** Finalize stateful forwarding rules and nat masquerade, set web app to port 443 for security (ab13667)

## Frostline OS v0.5.0-alpha (2026-09-22)

Since v0.4-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.4-alpha...v0.5.0-alpha)

### New

- Complete initial OS setup wizard, DHCP stack (530bc58)

## Frostline OS v0.4-alpha (2026-09-22)

Since v0.2.5-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.2.5-alpha...v0.4-alpha)

### New

- Finalize ISO installer build, EFI GRUB pathing, and cahnged to debian base (9aa53e5)

## Frostline OS v0.2.5-alpha (2026-09-18)

Since v0.2.0-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.2.0-alpha...v0.2.5-alpha)

### Under the hood

- Night 3: add LAN IP validation, refactor setup handler, and integrate LBU persistence (bc1cc10)

## Frostline OS v0.2.0-alpha (2026-09-18)

Since v0.1.0-alpha. [Commits](https://github.com/aj23-code/peakrouteos/compare/v0.1.0-alpha...v0.2.0-alpha)

### Under the hood

- Night 2 milestones: TLS management, security headers, rate limiting, and Alpine LBU persistence (d45d5f8)

## Frostline OS v0.1.0-alpha (2026-09-16)

### New

- Complete initial setup wizard, multi-user auth model, and session manager (66cb448)
