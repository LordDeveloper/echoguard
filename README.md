# EchoGuard

**Development alpha — do not deploy on production hosts without testing.**

Linux IPv4 tunnel manager for WireGuard + Tutu eBPF. Public UDP packets are converted to ICMP by upstream Tutu. EchoGuard manages separate WireGuard devices, isolated source-address routing policy, local port relays and YAML configuration. Tutu has a host-global role; one host may manage multiple tunnels with the same role, not mix client and server roles.

## Build and installation

Go 1.24, Linux:
```sh
go mod tidy
go test ./...
go build -o echoguard ./cmd/echoguard
```

GitHub Actions runs tests on branch pushes and builds native release bundles on version tags or a change to `VERSION`. Ubuntu 22.04/24.04/26.04 and Debian 12/13 each have AMD64/ARM64 packages. The release job creates the tag and uploads all ten archives plus SHA256 files after the build matrix succeeds. Existing tuctl is not overwritten. No target-side compiler is required.

After a release is published:
```sh
bash <(curl -fsSL https://raw.githubusercontent.com/LordDeveloper/echoguard/master/install.sh)
```

If a previous release lacks the Ubuntu 26.04 package, the installer may use its statically linked Ubuntu 24.04 EchoGuard binary only when the host already has tuctl; it does not install an older Tutu backend automatically.

WireGuard configuration is staged in a mode-0600 temporary file under `/etc/wireguard` for compatibility with the Ubuntu WireGuard AppArmor profile, and removed after application. EchoGuard does not disable AppArmor or overwrite existing WireGuard configs.

The optional kernel-specific checksum module is not prebuilt for all kernels. EchoGuard reports its availability; it does not modify NIC offloading or install DKMS.

## Create and join

Run `echoguard` as root. On A select **Create tunnel**. The wizard suggests a fresh random name, /30, UID and UDP port; pressing Enter accepts each suggestion. Enter just the tunnel subnet (for example 10.250.98.0/30); A receives .1/30 and B receives .2/30 automatically. The full-screen wizard uses arrow-key selection for the local physical interface, assigned source IPv4, optimization profile and Internet exit. Server B endpoint and physical interface are supplied by the operator. On B open EchoGuard and select **Join tunnel**, then paste the private invitation (new format: `echoguard://<payload>`; legacy `echoguard://join/<payload>` links remain accepted). The selected tunnel name is also its Linux interface name and YAML filename. On B, the Join operation detects the actual active physical interface that owns the invited public IPv4 and verifies the source route to A before saving. The interface from the link is a hint only. The public endpoint is not silently changed: if the invited IPv4 is absent, select **Change B endpoint** on A and select the identical B address on B for an existing tunnel (or join the newly refreshed Setup Link for a new tunnel). Existing keys and subnet are preserved. The compact offline invitation uses a versioned binary format; old JSON invitations still work. Update both peers before using new links. Press C in SetUp Link to copy the entire link using terminal OSC 52 (if accepted by the terminal), or scroll horizontally. The CLI join-link command prints one complete line. Existing B configs with just an incorrect interface can be corrected via **Repair B interface** or `echoguard tunnel repair-interface NAME`; only the interface is changed and the watcher reapplies that tunnel.

To get or refresh an invitation: **Tunnel management → select tunnel → SetUp Link** on A. The private link contains B's private key/PSK and is valid for 24 hours. Do not share it publicly. Offline expiry is not a distributed one-time-use guarantee.

## Status and updates

Internal forms, Setup Link, service and port actions, and diagnostics remain inside the TUI; commands run without releasing the terminal. The external text editor still requires a terminal handoff, and a successful update reopens the installed binary.

**Tunnel management → select tunnel → Status** displays the current status, actual daemon error, last recorded error and timestamp, endpoint details, last handshake, and byte counters. It refreshes automatically and can be scrolled. Running tunnels are green, waiting/stale/error/not-applied are red, and explicitly stopped tunnels are orange. Error history is retained in the root-owned state directory until tunnel deletion. The list shows runtime state, not just whether a config is enabled.

Delete, Stop, Restart and Update actions require explicit confirmation (default No); use left/right to select Cancel or Confirm, then Enter. Use `echoguard tunnel status blu` for JSON details or `echoguard status` for the overall list.

**Update EchoGuard** in the main menu checks the latest published release with the installer, verifies the release checksum and avoids installing the same or an older version. Installing a newer release restarts the EchoGuard service and briefly interrupts its managed tunnels. Existing config files and Tutu are retained. The installed menu reopens automatically in interactive terminals after installation or update. Set `ECHOGUARD_NO_MENU=1` for unattended installs.

New and rewritten YAML files use two-space indentation and blank lines between sections. To explicitly format an existing configuration, run `echoguard tunnel format blu`. This rewrites the YAML from its validated settings (custom comments are not retained) and triggers the normal watcher reapply only if the file changed. Existing files are not mass-rewritten during upgrades.

## Routing

The default WireGuard AllowedIPs is now `0.0.0.0/0` for the one authenticated peer in each interface. EchoGuard uses raw WireGuard configuration and does not add a default route. Routing is explicitly controlled by Linux or the optional YAML routes list, so adding a host route to a named tunnel is enough to authorize WireGuard encryption for that destination.

For Internet egress on the far host, the wizard offers scoped SNAT plus IPv4 forwarding. Existing configurations can opt in via **Tunnel management → Internet Exit / SNAT** (or YAML `exit: true`). This changes the shared IPv4 forwarding setting only on the opt-in exit host, and creates a per-tunnel nftables NAT table scoped to ingress tunnel and selected physical egress interface. The global forwarding setting is never automatically turned off. Existing firewall forward-drop rules must separately allow the traffic; EchoGuard does not bypass them. Optional `allowed_ips` can restrict peer traffic (the inner peer and configured routes are also included); the default trusts the authenticated peer to route IPv4.

## Port syntax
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
Ranges map sequentially (e.g. 8000→9000, 8001→9001). TCP is default; pp defaults to PROXY v2, pp1 and pp2 explicit. The optional prefix `tcp://192.0.2.10:443=8443` binds a specific assigned address. Destination always uses the peer tunnel IP. Standard mappings are bounded userspace TCP/UDP relays, **not DNAT**, and the backend sees the tunnel source unless it supports PROXY. `l2tp` currently expands UDP 500/4500/1701 only; end-to-end L2TP/IPsec/NAT-T and raw ESP have not been qualified; full IPsec NAT support is future work. Do not expose ports you do not need.

```sh
echoguard port add blu "udp://27015=27016"
echoguard port edit blu "udp://27015=27016" "udp://27015"
echoguard port remove blu "udp://27015"
echoguard port list blu
echoguard tunnel restart blu
echoguard tunnel diagnose blu
# Explicitly update B endpoint on A and, if already configured, on B:
echoguard tunnel endpoint blu 198.51.100.9
echoguard tunnel join-link blu # A only
echoguard status --json
echoguard
```

## Safety and scope

- Configuration: `/etc/echoguard/<name>.yaml`; daemon polls file metadata/content once per second, including touch and atomic replacement. Invalid files retain previous runtime; failed valid apply attempts restore the previous runtime. Valid edits restart that tunnel, interrupting its sessions. Existing unrelated routes, TC filters and peer UIDs are never deliberately replaced.
- Dedicated policy table per UDP port, full fwmark and destination match. No default route changes. Optional CIDR routes are checked for overlaps. Tutu may be initialized when absent and when both TC hook sites are clear; existing Tutu role conflicts are rejected.
- On orderly shutdown, owned resources are removed, shared Tutu programs and pre-existing mappings remain. If the daemon is killed or kernel cleanup fails, stale owned resources may require manual cleanup before restart. No broad flushes.
- Profiles are initial MTU/keepalive presets, not measured tuning; restricted profile is IPv4 only and may be unsuitable for some traffic. Test handshake and MTU before production.
- Current alpha: interactive terminal home, list/status/diagnose, offline link, port parser, TCP+UDP/PROXY relay, watcher and rollback attempt, installer and tag workflow. Automatic failover, full IPsec forwarding, advanced statistics, self-healing, hardened crash recovery, zero-downtime upgrade and live network integration qualification are not complete.
- PROXY receiver must explicitly support the selected version. Only authorized destinations and clients should be exposed. A local firewall is still your responsibility.
