# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## v0.1.26

### Changed
- **Dependency updates** — `prometheus/common` 0.75.0 and `pandatix/go-abnf` 0.6.0 (both indirect).

## v0.1.25

### Changed
- **Dependency updates** — `klauspost/compress` 1.21.0, `moby/moby/api` 1.57.1, `moby/moby/client` 0.6.4, `moby/sys/sequential` 0.8.0, `x/crypto` 0.62.0 and `x/sys` 0.51.0 (all indirect).

## v0.1.24

### Fixed
- **Environment variables** — an invalid value in an `APT_EXPORTER_*` variable (for example `APT_EXPORTER_APT_REFRESH_INTERVAL=1x`) now stops the exporter with an error naming the variable. Since v0.1.23 it was silently ignored and the default was used.

### Changed
- **Container image** — Debian packages are upgraded at build time, so security fixes published after the `debian:trixie-slim` base image are included.
- **Dependency updates** — `otel` 1.48.0, `otelhttp` 0.73.0, `x/crypto` 0.60.0, `magiconair/properties` 1.19.0, `Azure/go-ansiterm` and `lufia/plan9stats` (all indirect).

## v0.1.23

### Changed
- **Command line parsing** — `kingpin` is replaced by the Go standard library `flag` package. Global flags such as `--log.level` are no longer accepted after `hook` or `service` commands, and help output has a new format.
- **Environment variables** — an invalid value in an `APT_EXPORTER_*` variable for a duration flag is now ignored instead of stopping with an error.
- **Dependency updates** — `gopsutil/v4` 4.26.11 (indirect). `alecthomas/kingpin/v2`, `alecthomas/units` and `xhit/go-str2duration/v2` are no longer needed.

### Removed
- **`help` command and extra help flags** — use `-h` or `--help`. `--help-long` and `--help-man` are gone.

## v0.1.22

### Changed
- **Dependency updates** — `klauspost/compress` 1.20.5, `moby/sys/user` 0.5.1 and `go.opentelemetry.io/auto/sdk` 1.2.2 (all indirect).

## v0.1.21

### Changed
- **Dependency updates** — `moby/moby/api` 1.57.0, `moby/moby/client` 0.6.3 and `magiconair/properties` 1.18.13 (all indirect).

## v0.1.20

### Changed
- **Dependency updates** — `testcontainers-go` 0.45.0, `prometheus/common` 0.74.0, `klauspost/compress` 1.20.4, `x/crypto` 0.59.0 and `x/sys` 0.50.0.

## v0.1.19

### Changed
- **Dependency updates** — `ebitengine/purego` 0.11.3, `prometheus/common` 0.73.1 and `pandatix/go-abnf` 0.5.5. The indirect module `hashicorp/go-uuid` is no longer needed.

## v0.1.18

### Changed
- **Dependency updates** — `prometheus/common` 0.73.0, `prometheus/procfs` 0.23.0, `gopsutil/v4` 4.26.10, `moby/sys/user` 0.5.0 and `go.yaml.in/yaml/v3` 3.0.6. New indirect modules: `hashicorp/go-uuid` 1.0.3 and `pandatix/go-abnf` 0.5.1.

## v0.1.17

### Changed
- **Dependency updates** — `ebitengine/purego` 0.11.2.

## v0.1.16

### Changed
- **Go 1.27** — `go.mod` now requires Go 1.27.
- **Dependency updates** — `x/crypto` 0.58.0, `x/sys` 0.49.0, `prometheus/common` 0.72.1, `klauspost/compress` 1.20.3, `moby/moby/client` 0.6.2 and `go-winio` 0.6.4.

### Security
- **govulncheck before release** — `release.yml` runs `govulncheck` first; the image and `.deb` builds only start if it passes. `make vuln` runs the same check locally.

## v0.1.15

### Security
- **CVE-2026-111497 (Brotli decoder)** — container image rebuilt so it ships the fixed `libbrotli1` 1.1.0-2+deb13u1 from trixie-security (pulled in by `curl`; v0.1.14 had 1.1.0-2+b7). The Go binary and the `.deb` do not use Brotli and are unchanged.

## v0.1.14

### Changed
- **Base images** — Dockerfile and Dockerfile.deb now build on `golang:1.27-trixie` and run/package on `debian:trixie-slim` (were `golang:1.26`/`1.27-bookworm` and `debian:bookworm-slim`). The `.deb` built on trixie was checked to install on Ubuntu 22.04 and Debian bookworm.
- **Dependency updates** — all Go modules, including indirect and integration-test dependencies, were updated (e.g. `client_golang` 1.25.0, OpenTelemetry 1.47, `x/crypto` 0.57, `testcontainers-go` 0.44).
- **Dependabot** — Go module updates now include indirect dependencies.
- **golangci-lint v2** — `.golangci.yml` converted to the v2 format with the same linters (`gosimple` is now part of `staticcheck`).

### Fixed
- **Signal context on server error** — the signal context is now cancelled explicitly before `os.Exit(1)` when the HTTP server fails, instead of via a `defer` that never ran.

## v0.1.13

### Changed
- **ServiceMonitor scrape interval** — default `serviceMonitor.interval` is now empty so the Prometheus global `scrapeInterval` applies, matching `node_exporter` behaviour. The previous 60m default delayed alerts on `apt_upgrades_pending` / `node_reboot_required` for no real benefit. Override via `--set serviceMonitor.interval=…` if you want a custom value.

## v0.1.12

### Changed
- **Dependency updates** — bumped direct dependencies (`fsnotify` → v1.10.1, `testcontainers-go` → v0.42.0) and refreshed transitive dependencies via `go mod tidy`.

## v0.1.11

### Fixed
- **Triggered-package parsing** — packages auto-installed via a trigger (e.g. `libheif1` triggering `libheif-plugin-*`) include an extra `[trigger:arch]` field at the end of the apt-get output line. The parser previously misread this trigger token as the architecture, producing labels like `arch="libheif1:amd64"`. The arch is now extracted only from inside the parenthesised group.

### Changed
- **Go 1.26** — bumped Go toolchain in `go.mod` and both Dockerfiles to `1.26`.
- **Dependabot** — added `.github/dependabot.yml` with weekly updates for Go modules, GitHub Actions, and Docker base images.

## v0.1.10

### Added
- **Debian packages** — `.deb` packages for `amd64` and `arm64` are built on every release tag and attached as GitHub release artifacts. Installs the binary at `/usr/bin/apt_exporter` and a hardened systemd unit at `/lib/systemd/system/apt-exporter.service` (enabled and started on install). Build locally with `make deb`.

## v0.1.9

### Fixed
- **ServiceMonitor node metadata** — added `attachMetadata: node: true` so Prometheus can resolve pod node names for the `node` relabeling even without full pod list permissions.

## v0.1.8

### Fixed
- **Helm ServiceMonitor scrapes all nodes** — the Service is now headless (`clusterIP: None`) so Prometheus discovers and scrapes each DaemonSet pod individually instead of load-balancing to a random node. A `node` relabeling is added so metrics carry the Kubernetes node name.

## v0.1.7

### Fixed
- **Multi-origin package parsing** — packages available from multiple origins (e.g. `noble-updates, noble-security`) are now parsed correctly: origin uses the first entry and arch is extracted from the final `[arch]` field instead of being misidentified as a second origin.

## v0.1.6

### Fixed
- **GLIBC mismatch in containers** — when using `--apt.rootfs=/host`, the exporter now uses `chroot` into the host filesystem so the host's apt-get runs against the host's own libc, eliminating GLIBC/GLIBCXX version mismatch errors. Requires `SYS_CHROOT` capability (added to Helm chart and Docker examples).

## v0.1.5

### Fixed
- **GLIBC mismatch in Kubernetes** — when using `--apt.rootfs=/host`, apt now uses the container's own method binaries (`Dir::Bin::methods`) instead of the host's, preventing failures when the host's apt methods require a newer GLIBC than the container provides.

## v0.1.4

### Changed
- **Helm chart memory limits** — increased to 128Mi limit / 64Mi request to accommodate startup spike during initial APT scan

## v0.1.3

### Fixed
- **apt-get read-only /tmp** — systemd unit now uses `PrivateTmp=yes` so apt-get can write temp files under `ProtectSystem=strict`
- **Helm chart read-only /tmp** — added `emptyDir` volume at `/tmp` so apt-get works with `readOnlyRootFilesystem: true`

## v0.1.2

### Fixed
- **Docker image name** — release workflow now builds as `ghcr.io/<owner>/apt-exporter` (hyphen) instead of deriving from the underscore repo name, matching the Helm chart

## v0.1.1

### Added
- **dpkg inotify watching** — watcher now monitors `/var/lib/dpkg` in addition to `/var/lib/apt/lists`, catching package install/remove/upgrade events without requiring an APT hook
- **`service install` / `service uninstall`** subcommands — sets up a hardened systemd unit with `DynamicUser=yes`, no root required at runtime

### Fixed
- **APT hook curl timeout** — added `--connect-timeout 1 --max-time 5` so apt operations are never blocked if the exporter is down

### Changed
- **Helm chart** — removed `aptHook` option (no longer needed); inotify on both apt lists and dpkg directories provides the same coverage without any privilege escalation, hostNetwork, or sidecar containers

## v0.1.0

### Added
- **Prometheus metrics** — `apt_upgrades_pending` (by origin/arch), `apt_upgrade_package` (per-package details), `node_reboot_required`
- **HTTP server** with `/metrics`, `/-/reload` (localhost-only), and landing page
- **Three cache refresh triggers** — inotify on `/var/lib/apt/lists` (5s debounce), APT post-invoke hook, periodic timer (default 24h)
- **`hook install` / `hook uninstall`** subcommands for managing the APT post-invoke hook
- **Non-root operation** — uses `apt-get -o RootDir=` instead of chroot, runs as dedicated unprivileged user
- **Graceful sleep mode** when apt-get is not available (serves empty metrics, ready for future package manager support)
- **Multi-arch Docker image** (amd64/arm64) with dedicated non-root user
- **Helm chart** for DaemonSet deployment with optional APT hook init container, ServiceMonitor, and hardened securityContext
- **GitHub Actions** for Docker image and Helm chart releases on version tags
- Unit and integration tests (Ubuntu 22.04, Debian Bookworm via testcontainers-go)
