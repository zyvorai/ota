<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/social/ota-banner-dark.png">
  <img src="docs/social/ota-banner-light.png" width="840" alt="Zyvor OTA: signed device updates that roll back. RAUC A/B updates for Linux edge devices.">
</picture>

[![CI](https://github.com/zyvorai/ota/actions/workflows/ci.yml/badge.svg)](https://github.com/zyvorai/ota/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zyvorai/ota?label=release&color=0071e3)](https://github.com/zyvorai/ota/releases)
[![License: Zyvor Production Licence v2.0](https://img.shields.io/badge/license-Zyvor_Production_Licence_v2.0-0071e3)](LICENSE)

[Quickstart](#quickstart) &nbsp;·&nbsp; [Tutorial](docs/TUTORIAL.md) &nbsp;·&nbsp; [User guide](docs/USER-GUIDE.md) &nbsp;·&nbsp; [Architecture](docs/ARCHITECTURE.md) &nbsp;·&nbsp; [Operations](docs/OPERATIONS.md)

</div>

![Fleet assigns a signed release; the agent verifies it, installs to the inactive A/B slot, reboots, checks health, then commits or rolls back.](docs/assets/readme/ota-lifecycle.svg)

Fleet decides **which devices and when**. OTA verifies and installs a device OS release. RAUC writes the inactive slot and integrates with the board bootloader.

<a id="run-the-complete-simulator-demonstration"></a>

## Quickstart

Requirements: Linux, Go 1.27.1 or a newer supported patch, Python 3 for the demo, GCC for race tests, and `dbus-daemon` for protocol tests.

```sh
git clone https://github.com/zyvorai/ota.git
cd ota
make build
make demo
```

The demo generates temporary signing keys, starts a local artifact server and the real daemon and CLI, installs two simulated releases, commits the first, rolls back the unhealthy second, rejects replay and cleans the cache. It never writes disks, reboots the system or contacts a Fleet deployment. For a guided run see the [15-minute trial](docs/TUTORIAL.md).

## What you get

| Feature | What it does |
|---|---|
| **Signed releases** | Ed25519-signed envelopes, pinned device keys, expiry, a monotonic sequence and replay rejection. |
| **A/B install with rollback** | Install to the inactive RAUC slot, run a health window, then mark good or roll back. |
| **Crash-safe journal** | SQLite journal and event outbox, with a recovery interlock for ambiguous outcomes. |
| **Constrained sites** | Resumable downloads, download windows, bandwidth caps, offline campaign media and a site relay. |
| **Outbound only** | A Fleet contract over TLS or mTLS by polling; no inbound cloud port. |
| **Operator CLI and metrics** | `otactl`, Prometheus metrics, optional OpenTelemetry spans and an append-only release log. |

SWUpdate `.swu`, MCU firmware, bootloader updates and a TPM driver are not implemented. Full [support matrix](docs/OVERVIEW.md#scope-and-support-matrix).

## Documentation

| Topic | Pages |
|---|---|
| Start | [Overview](docs/OVERVIEW.md) · [Tutorial](docs/TUTORIAL.md) · [FAQ](docs/FAQ.md) |
| Devices | [Device integration](docs/DEVICE-INTEGRATION.md) · [Qualification](docs/QUALIFICATION.md) · [HIL](docs/HIL.md) |
| Operate | [Operations](docs/OPERATIONS.md) · [Fleet contract](docs/FLEET.md) · [Troubleshooting](docs/TROUBLESHOOTING.md) |
| Project | [Changelog](CHANGELOG.md) · [Roadmap](docs/ROADMAP.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md) |

## Maturity

**Maturity, stated honestly**: **engineering preview** — working agent,
CLI, RAUC adapter, simulator, CI, and **generic QEMU RAUC lab HIL**
([docs/HIL.md](docs/HIL.md) Track A). **Minewing GW1 r1 silicon** is still
unsigned ([docs/PRODUCTION.md](docs/PRODUCTION.md)). Not claimed: physical Minewing
RAUC/power-loss qualification, Uptane conformance, a TPM driver, SWUpdate `.swu`, MCU firmware
and bootloader updates. Evidence: [docs/TEST-REPORT.md](docs/TEST-REPORT.md) ·
[roadmap](docs/ROADMAP.md) · [FAQ](docs/FAQ.md).

## Support

Under the [Free Use Addendum](FREE-USE-ADDENDUM.md), evaluation is free for 60 days on any number of nodes (no production use), and use on up to 3 nodes for your own internal operations, production included, is free; beyond that a paid Order is needed. If it helps you, you can donate any amount you like: <https://rzp.io/rzp/utwdYh3>. A donation is voluntary and supports development and maintenance. It is not a purchase: it buys no support, SLA, features, priority or license, and it is not tax-deductible (Zyvor AI Labs Private Limited is a company, not a charity). Zyvor Enterprise (supported releases, SLAs, a named contact and enterprise features) is separate: [sales@zyvor.dev](mailto:sales@zyvor.dev).

## License

**Free, with no order** ([OTA Free Use Addendum](FREE-USE-ADDENDUM.md)): evaluate on any number of nodes for 60 days (no production use), or run up to 3 nodes, production included. This applies where other text here says a paid order is needed.

Zyvor OTA is source-available under the **[Zyvor Production Licence v2.0](LICENSE)** (SPDX `LicenseRef-Zyvor-Production-2.0`, also in [LICENSES/](LICENSES/LicenseRef-Zyvor-Production-2.0.txt); see [NOTICE](NOTICE)). Under the [Free Use Addendum](FREE-USE-ADDENDUM.md), evaluation is free for 60 days on any number of nodes (no production use), and use on up to 3 nodes for your own internal operations, production included, is free; beyond that a paid Order is needed. Buy: [zyvor.dev/buy](https://zyvor.dev/buy).

**Zyvor Enterprise** adds what production teams ask for: supported releases, deployment and upgrade guidance, priority incident triage, a named technical contact and 24x7 critical intake. Customers pay for operational leverage, not for rollback or signature checks.
Those stay in the OTA agent. Enterprise is the Fleet dashboard, SSO and
approvals, site relay, compliance evidence, certified board enablement, and
support. See the [FAQ](docs/FAQ.md#what-is-included-and-what-enterprise-adds). Plans and terms: [docs/SUBSCRIPTION-MODEL.md](docs/SUBSCRIPTION-MODEL.md) · [Pricing](https://zyvor.dev/pricing?utm_source=github&utm_medium=ota&utm_campaign=readme_license) · [sales@zyvor.dev](mailto:sales@zyvor.dev). Support from USD 8-18 per device per year (INR 793-1,784 incl. GST in India), USD 5,000 (INR 495,600) annual minimum; buy / get a quote at [zyvor.dev/buy](https://zyvor.dev/buy).
