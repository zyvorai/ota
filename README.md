<div align="center">

<img src="docs/assets/hero.svg" width="100%" alt="Zyvor OTA: signed device updates that roll back. RAUC A/B updates for Linux edge devices.">

[![CI](https://github.com/zyvorai/ota/actions/workflows/ci.yml/badge.svg)](https://github.com/zyvorai/ota/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zyvorai/ota?label=release&color=0071e3)](https://github.com/zyvorai/ota/releases)
[![License: Zyvor Production Licence v2.0](https://img.shields.io/badge/license-Zyvor_Production_Licence_v2.0-0071e3)](LICENSE)

[Quickstart](#quickstart) &nbsp;·&nbsp; [Tutorial](docs/TUTORIAL.md) &nbsp;·&nbsp; [User guide](docs/USER-GUIDE.md) &nbsp;·&nbsp; [Architecture](docs/ARCHITECTURE.md) &nbsp;·&nbsp; [Operations](docs/OPERATIONS.md)

</div>

<p align="center"><b>Ship a device update you can take back.</b></p>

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

<table>
<tr>
<td width="33%" valign="top">

**Signed releases**

Ed25519-signed envelopes, pinned device keys, expiry, a monotonic sequence and replay rejection.

</td>
<td width="33%" valign="top">

**A/B install with rollback**

Install to the inactive RAUC slot, run a health window, then mark good or roll back.

</td>
<td width="33%" valign="top">

**Crash-safe journal**

SQLite journal and event outbox, with a recovery interlock for ambiguous outcomes.

</td>
</tr>
<tr>
<td width="33%" valign="top">

**Constrained sites**

Resumable downloads, download windows, bandwidth caps, offline campaign media and a site relay.

</td>
<td width="33%" valign="top">

**Outbound only**

A Fleet contract over TLS or mTLS by polling; no inbound cloud port.

</td>
<td width="33%" valign="top">

**Operator CLI and metrics**

`otactl`, Prometheus metrics, optional OpenTelemetry spans and an append-only release log.

</td>
</tr>
</table>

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

## Licence

**Free** on up to 3 nodes for your own use, production included.\
**Free to evaluate** for 60 days on any number of nodes (not for production).\
**Anything else** needs a paid order: [pricing](https://zyvor.dev/pricing) · sales@zyvor.dev

Source-available under the [Zyvor Production Licence v2.0](LICENSE) with the
[Free Use Addendum](FREE-USE-ADDENDUM.md). Those files are the terms; this is a summary.
Earlier releases keep the licence they shipped with.
