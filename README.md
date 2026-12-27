<p align="center">
  <img src="web/static/img/frostline.svg" width="96" alt="Frostline">
</p>

<h1 align="center">Frostline</h1>

<p align="center">
  A router operating system for x86-64 PCs, and the access point that goes with it.<br>
  Debian 13 underneath, one Go program on top, everything set up from the browser.
</p>

<p align="center">
  <a href="https://github.com/aj23-code/peakrouteos/releases?q=Frostline+OS&expanded=true"><img alt="Latest router release" src="https://img.shields.io/github/v/release/aj23-code/peakrouteos?include_prereleases&filter=%21ap-*&label=router&style=for-the-badge"></a>
  <a href="https://github.com/aj23-code/peakrouteos/releases?q=Frostline+AP&expanded=true"><img alt="Latest access point release" src="https://img.shields.io/github/v/release/aj23-code/peakrouteos?include_prereleases&filter=ap-v*&label=access%20point&style=for-the-badge"></a>
  <br>
  <a href="CHANGELOG.md"><img alt="Changelog" src="https://img.shields.io/badge/changelog-every%20release-blue"></a>
</p>

> [!WARNING]
> Frostline is in **beta**. It runs a real home network, but some features (a second internet line, power cuts during an update)
> have not been tried on hardware yet. Keep a backup and a way back.

## Two products, one repository

| Product | Runs on | Releases | What it is |
|---|---|---|---|
| **Frostline OS** | any x86-64 PC, ideally with two or more network ports | tags `v*` (e.g. `v2.0.3-beta`) | the router: internet connection, local networks, firewall, DNS, VPN |
| **Frostline AP** | Ubiquiti UniFi 6 Plus (U6+) | tags `ap-v*` (e.g. `ap-v1.0.1-beta`) | an access point: the same web interface, only what an access point does |

Both are built from the same code and use the same update system. Inside the code and on the device the project is still called
**PeakRoute** (`peakroute` program, paths, service and update names) so that routers already running it keep updating.

## What's inside

- **Set up in the browser.** Write the image, plug a computer into any port, open the welcome page. There is no installer and no
  console wizard; the administrator you make there is the only login (root is locked).
- **Review before it happens.** Network changes are saved as a draft, shown in plain words, committed together. A change to the network
  that is not confirmed within 60 seconds (because it cut you off) is undone by itself.
- **Networks and VLANs.** Several local networks, each with its own addresses, DHCP server, reserved addresses, internet access and
  isolation; ports and VLANs assigned per port. [DHCP](docs/dhcp.md)
- **Firewall.** Default drop, rules written as *from → to* per interface, port forwarding, live connections and logging, with guards
  against locking yourself out. [Firewall](docs/firewall.md)
- **DNS and ad blocking.** The router's own DNS with local names, per-network ad and tracker blocking through AdGuard Home, and dynamic
  DNS. [DNS](docs/dns.md) · [Filtering](docs/dns-filtering.md) · [Dynamic DNS](docs/ddns.md)
- **VPN.** WireGuard and OpenVPN, site to site and remote access, with client files to download. [VPN](docs/vpn.md)
- **Internet connection.** A second line for failover or load balancing, and smart queue management against bufferbloat.
  [Failover](docs/wan-failover.md) · [SQM](docs/sqm.md)
- **Devices and clients.** Who is on the network, how much each device uses, traffic history, LLDP neighbours and SNMP-watched
  switches. [Device pages](docs/device-pages.md)
- **Updates you can undo.** Two system slots: a new version is written beside the running one, started once on trial and kept only
  when you press Keep. Releases are signed; settings live on their own partition. [Updates](docs/updates.md)
- **Backup and restore.** One encrypted file with everything needed to set the router up again. [Backup](docs/backup.md)

## Install

Downloads are on the [Releases page](https://github.com/aj23-code/peakrouteos/releases). Each release lists what changed since the
previous one and which file to take. Releases with `-alpha` or `-beta` in the name are pre-releases.

**Frostline OS (router).** Take `peakroute-os-amd64-generic-<version>.img.gz`, unpack it and write it to a disk of at least 8 GB:

```bash
gunzip -k peakroute-os-amd64-generic-<version>.img.gz
sudo dd if=peakroute-os-amd64-generic-<version>.img of=/dev/sdX bs=4M conv=fsync status=progress
```

Boot the PC from that disk, plug a computer into any port and open `https://192.168.77.1`. Everything else is set up there
([First-run setup](docs/setup.md)). The image is about 6.6 GB unpacked for about 1.1 GB of system: two update slots and a data
partition, mostly empty space ([why](docs/image.md)).

**Frostline AP (U6+).** Installed over OpenWrt with `image/boards/ubnt-u6plus/install.sh`; Ubiquiti's boot loader and OpenWrt stay as
the fallback. Read [Frostline AP on the U6+](docs/u6plus.md) first.

**Updating.** System → Updates. A device with updates on finds new releases by itself, or you can upload the `.update` file.

## Documentation

| | |
|---|---|
| [First-run setup](docs/setup.md) | The setup network, the welcome page, router or access point |
| [Updates](docs/updates.md) | A/B slots, trial and keep, signed releases, building a release |
| [Firewall](docs/firewall.md) | Rules, port forwarding, connections, logging, recipes |
| [Security](docs/security.md) | What can reach the router, and the checks that watch over it |
| [All documentation](docs/README.md) | Every page, by topic |
| [Working on Frostline](docs/development.md) | Repository layout, running it locally, checks, building, releasing |
| [Changelog](CHANGELOG.md) | What changed in every release |

## Build it yourself

Needs Go (version in `go.mod`) and, for the image, Linux with `sudo`, `debootstrap` and a few disk tools ([docs/image.md](docs/image.md)).

```bash
go run . -dev          # the router's web interface on https://localhost:8443, state in ./dev-data, changes nothing on this machine
./check.sh             # gofmt, vet and every test
./full_build.sh        # the disk image and the update bundle
```

More in [Working on Frostline](docs/development.md).
