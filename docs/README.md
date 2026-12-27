# Frostline documentation

Each page describes one part as it is built, and is kept up to date by the commits that change it. Inside the code the project is
still called PeakRoute, and so are some of these pages.

## Getting started

- [First-run setup](setup.md): the setup network, the welcome page, router or access point
- [The disk image](image.md): what is on the disk and why it is the size it is, building it, trying it in a virtual machine
- [Updates](updates.md): A/B slots, trial and keep, signed releases, building and publishing a release
- [Backup and restore](backup.md): the encrypted backup file and what it holds

## The router

- [DHCP and reserved addresses](dhcp.md)
- [DNS](dns.md): the router's resolver, local names, upstream servers
- [DNS filtering](dns-filtering.md): ad and tracker blocking per network with AdGuard Home
- [Dynamic DNS](ddns.md)
- [Firewall](firewall.md): rules, port forwarding, connections, logging, recipes
- [VPN](vpn.md): WireGuard and OpenVPN, site to site and remote access
- [Failover and load balancing](wan-failover.md): a second internet connection
- [Smart queue management](sqm.md): keeping a full connection responsive
- [Device pages](device-pages.md): devices, history, LLDP and SNMP

## The system

- [Settings](settings.md): host name, time, logging, restart and factory reset
- [Administrators](administrators.md): accounts, roles, sessions
- [Certificates](certificates.md): the web interface's certificate and the OpenVPN ones
- [Diagnostics](diagnostics.md): ping, traceroute, connection test and the other tools
- [Security](security.md): what can reach the router, and the checks that watch over it

## Frostline AP

- [Access point mode](access-point.md): what an access point does and doesn't
- [Frostline AP on the U6+](u6plus.md): the UniFi 6 Plus, installing, and going back to OpenWrt

## Plans

- [IPv6](ipv6.md): the plan; nothing of it is built yet

## Working on Frostline

- [Working on Frostline](development.md): repository layout, running it locally, checks, building, releasing
- [Changelog](../CHANGELOG.md): what changed in every release
- [NOTES.md](../NOTES.md): the engineering notes: architecture, decisions and their reasons, gotchas
- [TODO.md](../TODO.md): the work list
- [HANDOFF.md](../HANDOFF.md): where things stand, for picking the project back up
