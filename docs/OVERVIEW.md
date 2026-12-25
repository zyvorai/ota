# Zyvor OTA overview

What the engine does, what is and is not implemented, how to deploy it to a device and where things are in the repository.

[Back to the README](https://github.com/zyvorai/ota#readme)

## What's new

**Engineering preview** ([changelog](https://github.com/zyvorai/ota/blob/main/CHANGELOG.md)):

| Area | What shipped |
|---|---|
| Crash-safe journal | SQLite journal with terminal-job archive, `otactl backup` and `otactl archive`; a legacy `state.json` is imported once |
| Schema 2 targets | `os.rauc`, `container.oci`, `config.bundle` and `model.oci` commit or roll back as one set; no shell handlers |
| Offline and constrained sites | Offline campaign export/import, local media, download window, bandwidth cap, jitter and a site relay client |
| Optional trust metadata | `trust_dir`: threshold root, delegated target types, snapshot and timestamp binding, signed SBOM, reject list and an append-only release log (no conformance claim, no TPM driver) |
| Operator CLI | `otactl` is the primary CLI; `zyvor-ota` stays a byte-identical alias |
| Lab HIL | Generic QEMU RAUC lab HIL complete (install, power-loss, reboots); Minewing silicon still unsigned |

## Why Zyvor OTA

| When this happens… | Zyvor OTA gives you… |
|---|---|
| An update image could be tampered with or replayed | Ed25519-signed exact-byte release envelopes, pinned device trust keys, expiry, a monotonic release sequence, and replay rejection |
| A bad update bricks devices in the field | Install to the inactive RAUC A/B slot, a local health window, then mark-good or automatic rollback |
| The agent crashes mid-install and nobody knows the outcome | A durable SQLite (WAL) journal and an explicit `NeedsRecovery` interlock for ambiguous outcomes |
| Sites have slow, metered or no WAN | Resumable HTTPS downloads, download windows, bandwidth caps, offline campaign media and a site relay |
| Security won't accept an inbound management port | An outbound-only Fleet contract over TLS or mTLS, polling with ordered event acknowledgment |
| An auditor asks what was installed and when | Prometheus metrics, optional OpenTelemetry spans, a signed SBOM check and an append-only release log |

![Capabilities at a glance: Verify, Install, Survive, Operate](ux/readme-capabilities.jpg)

---

## Is this for you?

**Zyvor OTA** is the source-available (Zyvor Production Licence v2.0) runtime that makes a Linux edge update
safe to ship: a signed release, an inactive A/B slot, health-gated commit, and
automatic rollback, including when the WAN is down. Zyvor Fleet decides which
devices and when. This repository does not ship a second rollout controller.
The outcome to look for is a signed update that either commits or returns to
the previous boot — with evidence. Start with the [15-minute trial](TUTORIAL.md).

<img src="assets/readme/ota-lifecycle.svg" alt="Fleet assigns a signed release; the agent verifies it, installs to the inactive A/B slot, reboots, checks health, then commits or rolls back automatically." width="880"/>

**Maturity, stated honestly**: **v0.2.0 engineering preview** — working agent,
CLI, RAUC adapter, simulator, CI, and **generic QEMU RAUC lab HIL**
([docs/HIL.md](HIL.md) Track A). **Minewing GW1 r1 silicon** is still
unsigned ([docs/PRODUCTION.md](PRODUCTION.md)). If you need Minewing
board-qualified OTA today, evaluate accordingly.

New here? [`docs/FAQ.md`](FAQ.md) covers licensing, support, and
production-readiness questions; [`docs/TROUBLESHOOTING.md`](TROUBLESHOOTING.md)
covers real operational issues with their documented fix.

---

## How it fits together

![Fleet picks the devices; OTA makes the update safe](ux/readme-how-it-works.jpg)

Fleet decides **which devices and when**. OTA verifies and installs a device OS
release. RAUC writes the inactive slot and integrates with the board bootloader.
There is intentionally no second fleet dashboard or competing application rollout
controller in this repository. Detail: [architecture](ARCHITECTURE.md) ·
[Fleet contract](FLEET.md) · [lab stack](LAB.md).

---

## Implemented

- Ed25519-signed exact-byte release envelopes; pinned device trust keys.
- SHA-256 and signed artifact sizes, exact board/backend compatibility, expiry,
  monotonic release sequence, job idempotency, and maintenance windows.
- HTTPS downloads with host allowlists, safe redirect checks, bounded size,
  disk reserve, resumable ranges, full digest verification, and cache cleanup.
- Durable single-writer SQLite journal (WAL) and event outbox. Terminal jobs
  archive instead of bricking the agent; unacknowledged events are not dropped.
- RAUC `InstallBundle`, `Completed`, `GetSlotStatus`, `GetPrimary`, and `Mark`
  over D-Bus. No shell commands or arbitrary update scripts are accepted by OTA.
- A/B install, controlled reboot, local health window, mark-good and rollback.
- Recovery interlock when an installation's outcome is ambiguous after a crash.
- Health confirmation on later normal boots of known installed versions.
- File, systemd-service and loopback HTTP health probes.
- Unix-socket operator API, CLI, and Prometheus text metrics. Optional OpenTelemetry spans when `otlp_endpoint` is set.
- Outbound Fleet contract with TLS, optional custom CA/mTLS, token-file auth,
  ordered event acknowledgment, retry by polling, and no inbound cloud port.
- Schema 2 typed targets, offline campaign export/import, local media, download
  window, bandwidth cap, jitter, and a site relay client.
- Optional threshold root, delegated target types, snapshot and timestamp
  binding, signed SBOM, and an append-only release log. No TPM driver.
- systemd and policy examples, API schema, CI, release build/SBOM/Cosign workflow.

## Scope and support matrix

| Capability | Status |
|---|---|
| Simulator install/reboot/rollback | Implemented and software tested |
| RAUC D-Bus wire protocol | Implemented; tested against a test service on a real private bus |
| Real signed RAUC bundles on physical devices | Adapter implemented; board qualification required |
| Kernel/rootfs/device tree/BSP | Delivered together through a board-built RAUC OS bundle |
| Schema 2 side payloads (`container.oci`, `config.bundle`, `model.oci`) | Implemented as verified file copies with the previous digest kept for rollback. No shell handler |
| SWUpdate `.swu` | Not implemented |
| MCU firmware | Not implemented. No script handler is accepted |
| Bootloader update | Not enabled by this project; requires a qualified board recovery design |
| Fleet integration | Contract and transport implemented; Zyvor Fleet serves the matching endpoints |
| Site relay and offline campaign | Implemented. Digest check is the same as HTTPS |
| Optional trust metadata | Implemented when `trust_dir` is set. Not a conformance claim. No TPM driver |
| QEMU bootable image | Build recipe in [docs/QEMU-LAB.md](QEMU-LAB.md). Generic lab HIL is signed. A disk copy lives at `$HOME/zyvor-qemu-lab/disk.img`. It is not a GitHub release asset |
| Hardware power-loss testing | Generic QEMU lab signed 2026-09-14. Minewing GW1 r1 is unsigned |

## Device deployment

Read [device integration](DEVICE-INTEGRATION.md) before using the RAUC backend.
The initial image must already provide redundant slots, a working bootloader
fallback policy, a shared persistent OTA state directory, RAUC trust anchors,
and a recovery method. This project does not repartition existing devices.

1. Build a board image and real `.raucb` with the BSP's image build system
   (Minewing GW1 r1 profile: `boards/minewing-gw1-r1/`).
2. Give the RAUC bundle and signed OTA release the same unique version.
3. Provision the pinned Ed25519 public key and the RAUC X.509 trust anchor.
4. Configure `boards/minewing-gw1-r1/agent.json` (or `examples/agent.rauc.json`) for the board and artifact host.
5. Bake binaries/unit/D-Bus/polkit with `scripts/bake-rootfs-overlay.sh`, or install equivalently.
6. Start the agent and submit a signed assignment through its Unix socket or Fleet (`zyvor-fleet-ref` for lab).
7. Qualify reboot, rollback and power interruption per `docs/QUALIFICATION.md`.

The daemon defaults to the configured backend; the example development flow
explicitly uses `simulator`. RAUC requires `allow_device_writes: true` and at least
one local health check. Simulator releases cannot be installed by the RAUC backend.

```sh
otactl keygen ./release-keys
# Fill examples/release.json with the actual artifact URL, SHA-256, size and expiry.
otactl sign release.json release-keys/release.key production-1 envelope.json
# Embed envelope.json as the release field in assignment.json.
otactl -socket /run/zyvor-ota/agent.sock submit assignment.json
otactl campaign-export assignment.json ./artifacts /media/usb/campaign
otactl campaign-import /media/usb/campaign /var/lib/zyvor-ota/media
otactl -socket /run/zyvor-ota/agent.sock job job-001
otactl -socket /run/zyvor-ota/agent.sock reboot
```

`zyvor-ota` is the same binary as `otactl` (compat alias in `bin/`, packages, and baked rootfs).

Keep the signing private key off the device. Examples contain placeholders,
not working production credentials or pre-signed firmware.

## Remote smoke-deploy

`scripts/deploy-remote.sh` pushes a build to an arbitrary Linux host over SSH,
runs `make check && make demo` there, and installs it as a systemd service
running the simulator backend, then drives one real signed install/reboot/
commit job cycle against that live daemon. It never touches RAUC, D-Bus, or
real disks, and it does **not** replace the device deployment steps above —
see [`deploy/README.md`](https://github.com/zyvorai/ota/blob/main/deploy/README.md) for what it does and does not do.

```sh
scripts/deploy-remote.sh HOST USER --key
make deploy-remote H=HOST U=USER
```

## Repository guide

| Directory | Purpose |
|---|---|
| `cmd/` | Operator CLI and device daemon |
| `internal/ota/` | Engine, journal, verification, downloader, backends, API, Fleet |
| `api/` | OpenAPI and release JSON schema |
| `examples/` | Config/release/assignment templates |
| `boards/minewing-gw1-r1/` | Selected production SKU profile (Minewing GW1 r1), bake inputs |
| `boards/reference/` | Generic RAUC templates, not a certified image |
| `packaging/` | systemd, D-Bus and polkit policy examples |
| `deploy/` | Remote smoke-deploy tooling (simulator backend, not board deployment) |
| `scripts/` | Daemon E2E, qualify matrix, bake/render, checksums, remote deploy |
| `docs/` | Architecture, security, recovery, device qualification and test evidence |

See [architecture](ARCHITECTURE.md), [Fleet contract](FLEET.md),
[lab stack](LAB.md), [operations](OPERATIONS.md), the
[tutorial](TUTORIAL.md), and the [user guide](USER-GUIDE.md). There
is intentionally no second fleet dashboard or competing application rollout
controller in this repository.

---

## Part of the Zyvor stack

| Product | Role next to Zyvor OTA |
|---|---|
| **Zyvor OTA** | Signed, health-gated A/B device OS updates with automatic rollback |
| **[Fleet](https://github.com/zyvorai/zyvorai-fleet)** | Decides which devices and when; serves the `/v1/devices` and `/api/v1/ota` endpoints of the Fleet contract |
| **[Zyvor Device Agent](https://github.com/zyvorai/zyvor-device-agent)** | Hardware inventory on the same gateway; part of the Fleet + OTA + Device Agent [lab stack](LAB.md) |
| **[Yard](https://github.com/zyvorai/yard)** | Asset registry; its OTA connector lists campaigns while execution stays in OTA |
| **[Nodra](https://github.com/zyvorai/nodra)** | Offline-first edge runtime; runs next to OTA in the lab topology |

→ [zyvor.dev](https://zyvor.dev)

---
