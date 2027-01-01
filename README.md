<div align="center">

<h1>EchoGuard</h1>

<strong>WireGuard over ICMP. Managed from one terminal.</strong>

A Linux tunnel manager built on WireGuard and Tutu eBPF, with named interfaces, offline invitations, flexible routing, and TCP/UDP port mapping.

[![Latest release](https://img.shields.io/github/v/release/LordDeveloper/echoguard?style=for-the-badge&color=06B6D4&label=Release&logo=github)](https://github.com/LordDeveloper/echoguard/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/LordDeveloper/echoguard/ci.yml?branch=master&style=for-the-badge&label=CI&logo=githubactions&logoColor=white)](https://github.com/LordDeveloper/echoguard/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=for-the-badge&logo=go&logoColor=white)](#build-from-source)
[![Linux](https://img.shields.io/badge/Linux-amd64%20%7C%20arm64-FCC624?style=for-the-badge&logo=linux&logoColor=black)](#supported-platforms)

[**Explore features**](#features) · [**Create a tunnel**](#create-and-join) · [**Install EchoGuard**](#installation) · [**Support the project**](#buy-me-a-coffee)

</div>

> [!IMPORTANT]
> EchoGuard is a development alpha. Test it on a non-production host before deployment. An ICMP transport must actually pass traffic in both directions; EchoGuard cannot guarantee reachability or throughput on every network.

## Table of contents

- [Overview](#overview)
- [Features](#features)
- [Statistics](#statistics)
- [Terminal interface](#terminal-interface)
- [Create and join](#create-and-join)
- [Optimization profiles](#optimization-profiles)
- [Configuration and routing](#configuration-and-routing)
- [Port mapping](#port-mapping)
- [Diagnostics and management](#diagnostics-and-management)
- [Safety and limitations](#safety-and-limitations)
- [Supported platforms](#supported-platforms)
- [Buy me a coffee](#buy-me-a-coffee)
- [Credits](#credits)
- [Installation](#installation)
- [Build from source](#build-from-source)

## Overview

EchoGuard combines the encrypted WireGuard data plane with the ICMP transport provided by [Tutu ICMP Tunnel](https://github.com/hrimfaxi/tutuicmptunnel). Tutu's eBPF programs convert public UDP packets to ICMP on the wire and perform the inverse conversion on the receiving host.

EchoGuard manages the tunnel lifecycle, per-tunnel routing, local relays, configuration, and troubleshooting. It does not replace WireGuard's encryption or implement a new cryptographic protocol.

```mermaid
flowchart LR
    subgraph A["Server A · Client"]
        AppA["Applications / routes"]
        WGA["WireGuard interface"]
        EBPF_A["Tutu eBPF"]
        AppA <--> WGA <--> EBPF_A
    end
    subgraph B["Server B · Server"]
        EBPF_B["Tutu eBPF"]
        WGB["WireGuard interface"]
        AppB["Applications / optional egress"]
        EBPF_B <--> WGB <--> AppB
    end
    EBPF_A <-->|"ICMP on public network"| EBPF_B
```

The example topology is point-to-point. Multiple named tunnels can coexist on a host when they use the same Tutu role and do not conflict with existing interfaces, ports, UIDs, or routes.

## Features

| Transport & networking | Management & operations |
| :--- | :--- |
| WireGuard encryption with Tutu eBPF transport | Full-screen terminal UI with a persistent dashboard |
| Multiple named IPv4 tunnel interfaces | Create/Join wizards and offline Setup Links |
| Custom /30 or /31 tunnel subnet | Random conflict-aware configuration suggestions |
| Selected public source IPv4 and physical interface | Configuration file watcher and systemd service |
| Per-tunnel policy routing, optional exit SNAT | Status, error history, and live traffic counters |
| TCP/UDP port and range mapping | Start, stop, restart, edit, and delete tunnels |
| PROXY protocol v1/v2 for TCP relays | Built-in updater and structured diagnostics |

## Statistics

<div align="center">

[![Stars](https://img.shields.io/github/stars/LordDeveloper/echoguard?style=flat-square&logo=github&color=FBBF24&label=Stars)](https://github.com/LordDeveloper/echoguard/stargazers)
[![Forks](https://img.shields.io/github/forks/LordDeveloper/echoguard?style=flat-square&logo=github&color=818CF8&label=Forks)](https://github.com/LordDeveloper/echoguard/forks)
[![Downloads](https://img.shields.io/github/downloads/LordDeveloper/echoguard/total?style=flat-square&color=22C55E&label=Total%20downloads)](https://github.com/LordDeveloper/echoguard/releases)
[![Latest downloads](https://img.shields.io/github/downloads/LordDeveloper/echoguard/latest/total?style=flat-square&color=06B6D4&label=Latest%20downloads)](https://github.com/LordDeveloper/echoguard/releases/latest)

[![Open issues](https://img.shields.io/github/issues/LordDeveloper/echoguard?style=flat-square&color=F97316&label=Open%20issues)](https://github.com/LordDeveloper/echoguard/issues)
[![Last commit](https://img.shields.io/github/last-commit/LordDeveloper/echoguard/master?style=flat-square&color=64748B&label=Last%20commit)](https://github.com/LordDeveloper/echoguard/commits/master/)
[![Release builds](https://img.shields.io/github/actions/workflow/status/LordDeveloper/echoguard/release.yml?branch=master&style=flat-square&label=Release%20build)](https://github.com/LordDeveloper/echoguard/actions/workflows/release.yml)

</div>

These badges are generated from live GitHub repository and release data. Download counts include release assets, including checksum files; they are not unique installations or active users.

### Runtime statistics

The EchoGuard terminal dashboard reports the daemon state, number of running tunnels, current peer handshake status, and RX/TX byte counters. Use **Live statistics** for a per-tunnel overview or **Status** for detailed connection information.

## Terminal interface

Run `echoguard` as root to open the full-screen menu.

| Main menu | Purpose |
| :--- | :--- |
| Create tunnel / Join tunnel | Configure a new pair or accept an invitation |
| Tunnel management | Status, Setup Link, port mapping, endpoint repair, lifecycle and configuration |
| Live statistics | View runtime states and RX/TX counters |
| Diagnostics | Inspect dependencies, daemon and transport state |
| Configuration / service | Manage the EchoGuard systemd service |
| Update EchoGuard | Install the latest published release |

The logo, version, GitHub repository, daemon status and active tunnel count remain visible across internal screens. The UI adapts to terminal size, with a compact header on short terminals.

**Keyboard controls:** use arrow keys to select, Enter to confirm and Esc to return. Destructive actions use an explicit confirmation with Cancel selected by default. All text fields support Backspace, Delete, arrow keys, Home/End, Ctrl+A to select the entire value, and Ctrl+U to clear it. A selected value can be replaced by typing or pasting. In the invitation editor, paste the complete link; a new complete invitation replaces the previous one. Leave a field with a suggested default blank to use that default. Setup Link displays the entire invitation in wrapped, undecorated lines by default when it fits. Select and copy the link text manually, or press **P** to exit the menu and print the entire invitation as one logical line in the normal terminal. Scroll with the arrow keys if it is longer than the viewport. The optional **C** action depends on terminal OSC 52 support.

Internal actions remain inside the TUI; an external editor such as Nano requires a terminal handoff.

## Create and join

| Server A | Server B |
| :--- | :--- |
| 1. Open **Create tunnel**. | 1. Open **Join tunnel**. |
| 2. Choose a name and B's public IPv4. | 2. Paste the private Setup Link from A. |
| 3. Select A's source IPv4 and physical interface. | 3. Review the invitation and confirm optional Internet exit. |
| 4. Select a subnet, UID, UDP port and profile. | 4. Watch the validation and join progress. |
| 5. Confirm and copy the Setup Link. | 5. Check tunnel status and handshake. |

The wizard suggests a fresh random name, /30 subnet, UID and UDP port when possible. Accept a suggested default with Enter, or supply your own. The chosen name is also the Linux tunnel interface and YAML filename. The examples below use the tunnel name `eg`.

For example, the subnet `10.250.98.0/30` produces:

| Node | Tunnel address |
| :--- | :--- |
| A | `10.250.98.1/30` |
| B | `10.250.98.2/30` |

### Offline Setup Link

Retrieve or refresh the link on A from **Tunnel management → select tunnel → SetUp Link**, or use:

```bash
echoguard tunnel join-link eg
```

Compact invitations use a versioned binary format; older JSON invitations and the legacy `echoguard://join/…` prefix are still accepted by compatible versions. Update both peers before using a new format. The invitation expires after 24 hours and contains B's private key and PSK.

> [!CAUTION]
> Treat a Setup Link as a credential. Never publish it in an issue, screenshot, or public log. Offline expiry is not a distributed one-time-use guarantee.

On B, EchoGuard verifies that the invited public IPv4 belongs to an active interface and has a usable route to A. It discovers B's actual interface instead of blindly using A's interface hint.

If the endpoint is wrong, choose **Change B endpoint** on A, choose the same B IPv4 on an existing B tunnel, or refresh A's Setup Link and join on B if it has no configuration. Existing keys and subnet are preserved. **Repair B interface** corrects just the interface for the unchanged local IPv4.

## Optimization profiles

Ready-made profiles set MTU, keepalive and automatic IPv4 MSS (MTU minus 40) without extra wizard prompts. Choose **Custom** to enter MTU, keepalive and MSS manually. Existing configurations without an MSS setting continue to leave MSS unchanged.

| Profile | MTU | Keepalive | Intended starting point |
| :--- | ---: | ---: | :--- |
| Balanced | 1280 | 15 s | General-purpose configuration |
| Performance | 1420 | 15 s | Paths verified to carry larger packets |
| Low-resource | 1280 | 25 s | Less frequent keepalives |
| Restricted | 256 | 15 s | Highly constrained IPv4 paths |
| Gaming | 1200 | 10 s | Smaller MTU and more frequent keepalives |
| Custom | 1280 | 15 s | Manually tuned values |

These are presets, not measured speed or latency guarantees. In particular, a 256-byte MTU may be unsuitable for many workloads. Verify usable packet size and handshake in your own environment.

## Configuration and routing

Each tunnel has its own YAML configuration:

```text
/etc/echoguard/
├── eg.yaml
├── state/
└── backups/
```

The daemon monitors file changes, including touch and atomic replacement. A valid change reapplies only that tunnel and interrupts its current sessions. Invalid files retain the previous runtime; failed valid apply attempts try to restore it.

New files use two-space indentation and blank lines between sections. To reformat an existing file:

```bash
echoguard tunnel format eg
```

This rewrites the validated configuration and does not preserve custom YAML comments. Upgrades do not mass-rewrite tunnel files.

### TCP MSS clamping

Open **Tunnel management → TCP MSS** to select Auto, Disabled or a custom value. Auto clamps IPv4 TCP advertised MSS to the inner MTU minus 40; a manual value must be between 48 and MTU minus 40. Rules only match SYN/SYN-ACK packets with a higher existing MSS on the named tunnel interface (including local and forwarded traffic). They use a dedicated nftables table, removed on tunnel stop or rollback; other firewall tables are untouched.

```bash
echoguard tunnel mss eg auto
echoguard tunnel mss eg 1200
echoguard tunnel mss eg off
```

The optional YAML field is `mss: auto` (or `mss: off`, or a numeric value). Changes reapply the named tunnel. New Setup Links carry the creating peer's MSS setting; update both peers before using them. For an already joined tunnel, change MSS locally on each peer as needed.

### Selective routing

EchoGuard uses raw WireGuard configuration, not wg-quick default-route behavior. The default cryptokey AllowedIPs is `0.0.0.0/0` for the one authenticated peer on each interface, but EchoGuard does not install a system default route automatically. Specify destination routes using Linux routing or the YAML `routes` list.

If Internet exit is required, **Internet Exit / SNAT** can be enabled on the far host. This opt-in creates a per-tunnel nftables NAT table and enables IPv4 forwarding. Existing forward-drop firewall rules must separately allow the traffic. EchoGuard never automatically disables global IPv4 forwarding.

Optional `allowed_ips` can narrow the peer's authorized traffic; the inner peer and configured routes are also included. The default trusts the authenticated peer to route IPv4.

## Port mapping

Open **Tunnel management → eg → Port mapping** to manage the selected tunnel’s forwarding rules. Mappings can be configured from the terminal UI or directly in its YAML file; there is no separate port-mapping CLI command.

```yaml
ports:
  - "123=231"
  - "tcp://12345"
  - "8000-8100=9000"
  - "pp://1234=4321"
  - "pp1://444=8443"
  - "udp://27015"
  - "udp://5000=6000"
  - "both://443"
  - "l2tp"
```

| Expression | Behavior |
| :--- | :--- |
| `123` | TCP 123 → 123 |
| `123=231` | TCP 123 → 231 |
| `8000-8100=9000` | TCP range mapped sequentially |
| `pp://1234=4321` | TCP with PROXY protocol v2 |
| `pp1://444=8443` | TCP with PROXY protocol v1 |
| `udp://5000=6000` | UDP 5000 → 6000 |
| `both://443` | TCP and UDP 443 |
| `l2tp` | UDP 500, 4500 and 1701 |
| `tcp://192.0.2.10:443=8443` | Bind to a specific assigned IPv4 |

TCP is the default protocol. `pp2://` explicitly selects PROXY v2. The destination is always the peer tunnel IP. Standard mappings are bounded userspace TCP/UDP relays, not DNAT; the backend sees the tunnel source unless it supports and interprets PROXY headers.

The L2TP shortcut only expands the three UDP ports. Full L2TP/IPsec, NAT-T and raw ESP forwarding are not qualified.

### Manage mappings from the terminal UI

Select **Tunnel management → eg → Port mapping**. Saved rules appear immediately in a rounded, colour-coded table with protocol, bind IPv4, listening and target ports, and PROXY protocol version. Use Page Up / Page Down to browse longer lists. Narrow terminals show compact columns or the saved expression.

| Action | Purpose |
| :--- | :--- |
| Add | Enter a new expression, such as `udp://27015=27016` |
| Edit | Select an existing expression and enter its replacement |
| Remove | Select a rule or Remove all ports, then confirm |

Changes are validated and saved to `/etc/echoguard/eg.yaml`. The daemon reapplies only the selected tunnel.

## Diagnostics and management

Use **Tunnel management → select tunnel → Status** to view:

- Current runtime status and actual error, if any.
- Last recorded error and timestamp.
- Local and remote addresses, physical interface, UID, UDP port and MTU.
- Last WireGuard handshake and RX/TX totals.

The list uses green for running, orange for explicitly stopped, and red for error, waiting, stale or not-applied states. Error history remains in the root-owned state directory until tunnel deletion.

The **Diagnose** screen provides separate tables for configuration, endpoint preflight, WireGuard, Tutu, public routing, ingress/egress TC filters, NIC offload features, and a packet-capture command.

```bash
echoguard tunnel list
echoguard tunnel status eg
echoguard tunnel diagnose eg
echoguard tunnel restart eg
echoguard tunnel repair-interface eg   # B only
echoguard tunnel endpoint eg 198.51.100.9
echoguard status --json
echoguard doctor
```

### Updating

Select **Update EchoGuard** in the main menu. The installer checks the latest published release, verifies its checksum and avoids installing the same or an older version. A successful update reopens the installed terminal UI.

Upgrades preserve configuration and an existing shared Tutu installation. Native releases include a verifier-compatibility patch for the upstream Tutu session map: the former implicit padding is explicitly initialized, preserving the 16-byte map layout. When Tutu is not loaded, the installer provisions the patched backend at `/usr/local/libexec/echoguard/tuctl` for EchoGuard alone; an existing system-wide `tuctl` is not overwritten. If an external Tutu program is already loaded, the installer leaves it alone. A newer version restarts the EchoGuard service, briefly interrupting its managed tunnels.

If joining on Linux 5.15 fails with `invalid indirect read from stack` during `bpf_map_update_elem`, update EchoGuard and check the backend path using `echoguard doctor`. If the configuration was already saved, restart the existing tunnel instead of creating or joining it again. The patch addresses the diagnosed padding issue, not every possible verifier or kernel capability error.

### WireGuard input firewall

Tutu reconstructs UDP packets before the host's INPUT filter. On both peers EchoGuard installs a scoped IPv4 `iptables` ACCEPT rule before bringing up WireGuard: physical interface, configured peer source IPv4, configured local IPv4, UDP destination port, and its own unique `echoguard-managed:<name>` comment. This is equivalent to permitting only the expected peer to reach the authenticated WireGuard listener. The daemon checks for the exact rule before inserting it, and removes only its owned rule on stop, deletion or rollback. Existing manually installed rules are not removed.

Use **Diagnose → WireGuard input firewall** to check whether the rule is present. If a separate native nftables base chain, external policy, or firewall reload blocks traffic, a rule in iptables INPUT cannot override all such policies; apply the corresponding authorized exception there, or restart the tunnel if its managed rule was removed during a reload. Port-forwarded application listeners remain subject to the operator's firewall policy.

## Safety and limitations

- Dedicated policy table per UDP port, full fwmark and destination match. No default route changes. Optional CIDR routes are checked for overlaps.
- Tutu has a host-global role: client and server roles cannot be mixed on a single host. Initialization is only attempted when both TC hook sites are clear; conflicting existing peer UIDs and Tutu roles are rejected.
- Existing unrelated routes, firewall rules, TC filters and peer UIDs are never deliberately replaced. Orderly shutdown removes owned resources; pre-existing shared Tutu programs and mappings are retained.
- A killed daemon or kernel cleanup failure may leave stale resources requiring manual cleanup. No broad flushes are performed.
- WireGuard configuration is staged in a mode-0600 temporary file in `/etc/wireguard` to accommodate AppArmor and removed after application. EchoGuard does not disable AppArmor or overwrite existing WireGuard configurations.
- The Tutu checksum fixup is kernel-specific. The installer reuses a working module, prefers a CI-prebuilt module for the exact running kernel, and falls back to DKMS if needed. No NIC offloading settings are changed.
- The receiving service must explicitly support the selected PROXY protocol version. Expose only authorized ports and destinations; the local firewall remains the operator's responsibility.

**Not yet complete:** automatic failover, full IPsec forwarding, advanced statistics, self-healing, hardened crash recovery, zero-downtime upgrades and live network integration qualification.

## Supported platforms

Native GitHub release packages are built for the following Linux distributions:

| Distribution | AMD64 / x86-64 | ARM64 / AArch64 |
| :--- | :---: | :---: |
| Ubuntu 22.04 | ✓ | ✓ |
| Ubuntu 24.04 | ✓ | ✓ |
| Ubuntu 26.04 | ✓ | ✓ |
| Debian 12 | ✓ | ✓ |
| Debian 13 | ✓ | ✓ |

The installer requires root, systemd, apt, iptables, and a compatible Linux kernel with WireGuard and eBPF support. Check [Releases](https://github.com/LordDeveloper/echoguard/releases) for available assets; package availability is release-specific.

## Buy me a coffee

<div align="center">
<img src="https://img.shields.io/badge/Buy%20me%20a%20coffee-Support%20EchoGuard-FFDD00?style=for-the-badge&logo=buymeacoffee&logoColor=black" alt="Buy me a coffee">
</div>

If EchoGuard helps you, consider supporting its ongoing development. Contributions are optional and help keep the project maintained.

### <img src="https://raw.githubusercontent.com/trustwallet/assets/master/blockchains/smartchain/info/logo.png" width="26" height="26" alt="BNB Chain"> BNB Smart Chain · BEP-20

```text
0x15FB87F627299b8d61C80f8061aa7C66403b0Ce1
```

### <img src="https://raw.githubusercontent.com/trustwallet/assets/master/blockchains/ton/info/logo.png" width="26" height="26" alt="TON"> TON · Gram

```text
UQDDpoBdQy-z46JVqllMfAoPGuRvYMk2sZNkV765cjW57Fwh
```

### <img src="https://raw.githubusercontent.com/trustwallet/assets/master/blockchains/tron/info/logo.png" width="26" height="26" alt="TRON"> TRON · TRC-20

```text
TRyQjjQNB9jcQTQNzgy5dtf2Bez81arVWp
```

> [!NOTE]
> Verify the destination address, network and supported asset in your wallet before sending. Blockchain transfers may be irreversible; network standards do not by themselves identify a particular token.

You can also help by starring the repository, opening a reproducible issue, or contributing improvements.

## Credits

- [WireGuard](https://www.wireguard.com/) — encrypted tunnel data plane.
- [Tutu ICMP Tunnel](https://github.com/hrimfaxi/tutuicmptunnel) — upstream ICMP/eBPF transport.
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) — terminal interface framework.
- [Trust Wallet Assets](https://github.com/trustwallet/assets) — network logos used in the support section.

## Installation

The smart installer detects the distribution and architecture, installs prerequisites, downloads the native release bundle, verifies SHA256, and configures the systemd service. **No Go compiler or Tutu user-space source build is needed on the target server.** Existing tuctl is not overwritten.

The release includes checksum modules for available exact kernel ABIs built by CI. When a matching module is unavailable or cannot load, the installer may build it locally via DKMS (with matching headers). Set `ECHOGUARD_NO_DKMS=1` to skip local compilation; the installer warns if the module could not be verified. Existing working modules are reused without installing build dependencies. Unsigned prebuilt modules may be rejected by Secure Boot. After a kernel upgrade, rerun the installer if the module is missing for the new kernel.

Run as root, after a release is published:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/LordDeveloper/echoguard/master/install.sh)
```

The menu opens automatically in an interactive terminal. To open it again later:

```bash
echoguard
```

Set `ECHOGUARD_NO_MENU=1` for unattended installs, or set `ECHOGUARD_VERSION` to a specific published tag to select a version. If an earlier release lacks Ubuntu 26.04, the installer may use its statically linked Ubuntu 24.04 EchoGuard binary only when the host already has tuctl; it does not automatically install an older backend.

### Uninstall

Review the [uninstaller](https://github.com/LordDeveloper/echoguard/blob/master/uninstall.sh) before running as root:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/LordDeveloper/echoguard/master/uninstall.sh)
```

Uninstallation stops and removes the EchoGuard service and binaries. Configuration in `/etc/echoguard` and the shared Tutu installation are intentionally retained.

## Build from source

This section is for development only. Production installation uses the prebuilt release assets above.

### Local development

Requires Linux and Go 1.24:

```bash
git clone https://github.com/LordDeveloper/echoguard.git
cd echoguard
go mod tidy
go test ./...
go build -o echoguard ./cmd/echoguard
```

### CI and release pipeline

GitHub Actions runs tests on branch pushes. A version-tag push or change to `VERSION` triggers the native release matrix. Five distributions across two architectures produce ten packages, each with a SHA256 checksum. CI also attempts to build kernel-specific checksum modules using the matching distribution's packaged headers, then includes successful modules in the native archive. Unavailable or incompatible kernel headers are reported as warnings rather than preventing user-space releases. Release publication creates the tag and uploads all archives and checksum files after the build matrix succeeds.

[View workflow runs](https://github.com/LordDeveloper/echoguard/actions) · [View releases](https://github.com/LordDeveloper/echoguard/releases)
