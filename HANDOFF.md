# Handoff: picking this project back up

Written 2026-12-13, updated 2026-12-26, for whoever continues (a later Claude session or another AI). Read this first, then
`NOTES.md` (the knowledge: architecture, decisions with reasons, gotchas) and `TODO.md` (the work list).
Per-feature docs are in `docs/`. If this file and the code disagree, the code wins: check before trusting it.

## What this is

**Frostline** (the visible name; internally still **PeakRoute**) is a router OS written in Go, built by one
person (Alec) as a long project. Two products come from one repo:

| Product | Build | Release tags | Notes |
|---|---|---|---|
| Frostline OS (router) | `main.go` | `v*` (e.g. `v2.0.4-beta`) | Debian-based flashable disk image, A/B update slots |
| Frostline AP | `cmd/peakroute-ap` | `ap-v*` (e.g. `ap-v1.0.2-beta`) | Ubiquiti U6+ access point, 256 MB RAM so keep it lean |

Shared code is in `internal/`. The web UI is in `web/` (plain JS/CSS served from disk in dev).
Internal names stay `peakroute` on purpose (paths, service, binary, update product, certificates) so the
live router can still update itself. Only visible names say Frostline (NOTES.md 7b2).

## Current state (2026-12-26)

- `master` is clean and equal to `origin/master` (`github.com/aj23-code/peakrouteos`). All tags are pushed.
- Latest releases (both pre-releases, published 2026-12-26): router `v2.0.4-beta`, AP `ap-v1.0.2-beta`. They add the
  Frostline icon and move to **Go 1.27.5** (six standard library vulnerabilities; the release check refused 1.27.4).
- Work of 2026-12-26 (NOTES.md has an entry for each):
  - **Docs:** `README.md` rewritten (after the owner's Brasa OS repo), `docs/README.md` is the docs index,
    `docs/development.md` the contributor guide, `CHANGELOG.md` every release.
  - **Release notes are a changelog:** `.github/scripts/changelog.sh <tag>` lists the commits since the previous
    release of the same product, grouped by Conventional Commit kind, then `package-changes.sh` lists the Debian
    packages that changed, then the static "which file" text. All 36 older releases had their notes rewritten
    this way. After each release run `.github/scripts/changelog.sh --all > CHANGELOG.md` and commit it.
  - **Weekly security rebuilds:** `debian-security.yml` (Mondays) calls `debian-check.yml` per product; when
    Debian has security updates for the newest release, it calls `release.yml` / `release-ap.yml` to build that
    release's commit again as the next patch version. Run by hand once (nothing to rebuild); **a real rebuild has
    not happened yet**: check the first one. Non-security updates only open an issue (one is open for the AP).
  - **Icon:** `web/static/img/frostline.svg` (favicon, sign-in/setup logo, README) and `apple-touch-icon.png`;
    the sidebar draws the mark inline (`logo-frostline` in `nav.html`). Change both files together.
- Still from 2026-12-13: **`network.json` schema version 2** (renamable default network on a VLAN, ports with no
  untagged network, `lan_unset_ports`), verified in the preview sandbox only, **not on hardware**. I do not know
  whether the user has installed v2.0.x on the live router yet: ask.
- Rollback warning: builds older than `v2.0.2-beta` do not check the schema version. If the new features are
  in use, do not roll back to them. A file with a newer version than the build understands makes the manager
  start with an empty network config (`ErrNewerNetworkFile`). Restoring the pre-update config on rollback is
  not built.
- Not built (not asked for): a warning when a change moves the admin session's own network; AP and switch
  network lists; a switch schema; the AP management VLAN and a black-holed native VLAN; making the default's
  internet access optional.

## What the user cares about (priorities)

1. **Stability first.** Bug fixes only until the user calls it stable. Then a few weeks of soak, then they pick
   the stable version number.
2. **Software before image.** Daemon and UI first; ISO/image/installer work last. Do not propose image
   rebuilds or QEMU boots unless a change needs one.
3. **Standalone mode only.** An SDN controller is a "much later" idea. Prefer SDN-friendly shapes where free
   (declarative JSON config, object-style models, API-shaped operations) but build no controller features.
4. **Nice-to-haves wait until stable:** IPv6, UPnP/NAT-PMP, per-device routing, certificate improvements
   (ACME against their own step-ca), automatic updates, scheduled backups, firewall extras, device blocking
   schedules and alerts, 2FA/SSO, user guides.
5. **Keep it simple.** They dislike overdone UI. For UI/style work keep verification proportionate and say
   up front how long it will take.
6. **Keep `NOTES.md` updated** in every commit that changes behaviour, an endpoint, a file format or a
   decision, so documentation can be written later.

## Remaining path to stable

- Hardware tests not yet done: update from an older version; backup, factory reset, restore; power cut
  during an update; AP signed update; AdGuard Home settings restore; WAN failover; an SNMP switch (if the gear
  exists).
- Two GitHub code-scanning alerts stay open, by the user's choice (2026-12-26: fixed two, did not dismiss these):
  `go/request-forgery` and `go/disabled-certificate-check` in `netdevices/ap.go`, judged by design (NOTES.md, "Code
  scanning alerts"). Do not dismiss them without asking.
- Known product bugs from a UI review, unfixed (reports in `dev-data/ui-preview/design/review.md`, which is
  gitignored and local to the laptop): a see-through commit banner, focus lost on auto refresh, offline
  devices counted as connected, the failover form ignoring bad input. Other tabs than Internet still drop
  typed edits.
- UI items not yet checked: the first-run wizard in a browser, parts of the light/phone/AP views, real
  draft/commit/trial states.

## Parked ideas (do not start unprompted)

- **SDN controller with vendor "modules":** the controller holds vendor-neutral desired state (the v2
  `network.json` shape) and per-vendor modules translate it to what each switch speaks (SSH CLI, NETCONF,
  REST, SNMP). Modules declare capabilities. The router and AP are built-in modules. Possible first step
  later: a read-only module for the user's Brocade ICX 7250 (`show vlan`, `show interface brief`). Nothing
  is written down yet.
- **Installing Frostline on the Brocade ICX 7250 was ruled out:** the switch ASIC has no open Linux driver.
  Manage FastIron from the controller instead.

## How to work here

- **Releases:** commit locally, then ask "tag vX and push?". On yes, create an annotated tag and push `master`
  with it. Never tag or push unasked. Router tags start with `v`, AP tags with `ap-v`; the workflows `release`
  and `release-ap` build from them and make no release if their checks fail. A tag with a published release is never moved:
  use a new version. A tag whose build failed (so no release exists) was deleted and pushed again on the fix,
  with the user's OK, so the changelog does not compare against a version that has no release. Releases are
  pre-releases (devices need "include pre-releases" on). Commit subjects become the release notes: write them
  for the person who runs the router (`docs/development.md`, Commits).
- **Git identity** is not set globally: commit with `git -c user.name=... -c user.email=...` using the
  repo owner's details. `gh` is logged in as `aj23-code`.
- **Checks:** `./check.sh` runs the full suite (translator tests take about 80 s). Two tests have failed once
  under load and passed alone (`TestRealOpenVPNTunnelsWorkThroughTheGeneratedFiles`, and a translator test);
  the cause is unconfirmed.
- **Looking at the UI:** `preview_start` with the name `router-ui` (config in `.claude/launch.json`, which is
  gitignored and may need recreating) runs `dev-data/ui-preview/run.sh`: a `-dev` daemon on :8443 and a
  plain-HTTP proxy on http://localhost:8080, inside an `unshare -Urnm` sandbox with a made-up home network.
  CSS/JS refresh from disk; template or Go changes need a restart. The throwaway login is in
  `dev-data/ui-preview/login.txt`. This directory is gitignored, so on a fresh clone it must be rebuilt
  (see NOTES.md "Looking at the pages in a browser"). There is no `node` binary, so JS is not syntax-checked.
- **Image builds** need sudo, which the assistant does not have: the user runs them in their own terminal
  (`./full_build.sh`; for the AP, `REUSE_ROOTFS=1 DEV_SSH_KEY=$PWD/out/dev-ssh.pub ./buildImageU6Plus.sh`).
  AP install and update details are in `docs/u6plus.md` and NOTES.md section 7w.
- **Code rules that bit us:** use `NetworkConfig.PortNets(port)`, never read the `PortNetworks` map directly
  (it applies the unset-ports setting). Use `LanDisplayName()` and `LanVLANID()` for the default network
  instead of the literal "LAN" and VLAN 1. After a mutation check, never `git checkout` a file that holds
  real uncommitted work.
- **Safety:** this runs the user's real home network. Prefer the safe, reversible option and say what was and
  was not tested on hardware. A bad networking, firewall or update change can take the network down.

## What is not in git (lost if the laptop is wiped)

`out/` (build outputs and the dev SSH key `out/dev-ssh`), `dev-data/` (the preview sandbox and reports),
`peakroute-os.img`, `.claude/`, and the assistant's own memory notes (`~/.claude/`). The router's own state
lives on the router: use the Backup feature for it.
