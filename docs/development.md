# Working on Frostline

How the repository is laid out, how to run and check it, and how a release is made. The reasons behind the design are in
[NOTES.md](../NOTES.md); this page is the short version.

## Layout

```
main.go                  the router build (Frostline OS): the router's parts on top of internal/daemon
cmd/peakroute-ap/        the access point build (Frostline AP): internal/daemon and nothing of the router
cmd/peakroute-sign/      signs and checks release files (docs/updates.md, "Signed releases")
internal/daemon/         what every build runs: flags, config manager, pipeline, sign-in, Wi-Fi, backup, updates, wizard, web server
internal/config/         the configuration model (network.json), validation, diff
internal/translator/     renders the system's files (nftables, dnsmasq, hostapd, ...) from the configuration
internal/...             one package per feature: firewall, vpn, wanhealth, filtering, backup, cert, ...
web/                     HTML templates, CSS and JavaScript (no framework; one module per page)
image/                   the disk image: overlay (its files), grub, boards/ubnt-u6plus (the U6+), run-qemu.sh
buildImage.sh            the router's disk image and update bundle (full_build.sh runs it)
buildImageU6Plus.sh      Frostline AP for the U6+
.github/workflows/       release.yml (router, tags v*), release-ap.yml (AP, tags ap-v*), checks, security scans
docs/                    one page per feature (index: docs/README.md)
```

Inside the code everything is still named `peakroute` (the program, `/etc/peakroute`, the service, the update product, the
certificates): routers already in use look for those names to update. Only what people see says Frostline.

## Running it locally

```bash
go run . -dev                       # the router, https://localhost:8443 (self-signed certificate)
go run ./cmd/peakroute-ap -dev      # the access point build
```

`-dev` keeps all state in `./dev-data/` and never changes the machine it runs on: the files it would write go to a sandbox folder
and the commands it would run are only logged. The first visit shows the setup page. Linux only (it reads `/proc` and `/sys`).

## Checks

```bash
./check.sh
```

gofmt, `go vet`, every test, and a check that the access point build pulls in none of the router's packages. Tests that need real
tools (WireGuard, OpenVPN, nftables, user namespaces) skip themselves when the machine lacks them; the *checks* workflow (run by hand
on GitHub) runs them with the tools installed. The release workflows run `./check.sh` and `govulncheck` before they build anything.

## Building

```bash
./full_build.sh                     # peakroute-os.img and peakroute-os-amd64-generic-<version>.update
image/run-qemu.sh                   # boot the image in a virtual machine; https://localhost:9443 is the welcome page
./buildImageU6Plus.sh               # Frostline AP for the U6+, in out/ubnt-u6plus/
```

The image build needs `sudo`, `debootstrap` and a few disk tools; the U6+ build also needs `qemu-user-static`. Details in
[The disk image](image.md) and [Frostline AP on the U6+](u6plus.md). `VERSION=v1.2.3` names a build; otherwise the name comes from git.

## Commits

Commit subjects follow [Conventional Commits](https://www.conventionalcommits.org): `kind(scope): what changed, in plain words`,
for example `feat(dns): remote access servers can filter ads and trackers`. The release notes and [CHANGELOG.md](../CHANGELOG.md)
are made from these subjects, so write them for the person who runs the router:

| Kind | Listed under |
|---|---|
| `feat` | New |
| `fix` | Fixes |
| `ui` | Interface |
| `perf` | Faster |
| `docs` | Documentation |
| anything else (`refactor`, `test`, `build`, `ci`, `chore`) | Under the hood |

A commit that changes behaviour, an endpoint, a file format or a decision also updates [NOTES.md](../NOTES.md) and the feature's
page in `docs/`.

## Releasing

1. Run `./check.sh`.
2. Tag and push: `git tag v2.1.0-beta && git push origin v2.1.0-beta` for the router, `ap-v1.1.0-beta` for the access point. A tag
   with a hyphen is a pre-release; devices offer those only when *Include pre-releases* is on.
3. Bring the changelog up to date: `.github/scripts/changelog.sh --all > CHANGELOG.md`, then commit it.

Every Monday the *debian-security* workflow checks the newest release of each product against Debian. When Debian has security
updates for it, the workflow builds that release again from the same commit as the next patch version (`v2.0.4-beta` becomes
`v2.0.5-beta`) and publishes it like any release; other updates only open an issue.

The workflow builds, signs and publishes the release. Its notes are what changed since the previous release of the same product
(`.github/scripts/changelog.sh <tag>`), then the Debian packages that changed (`.github/scripts/package-changes.sh`), then which file to download (`.github/release-notes.md` or
`.github/release-notes-ap.md`). The release steps in full are in [Updates](updates.md), "Building releases" and "Signed releases".
