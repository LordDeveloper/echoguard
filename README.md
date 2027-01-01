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

GitHub Actions runs tests on branch pushes and builds native AMD64/ARM64 release bundles on version tags. No build toolchain on the target. Release bundles contain the pinned upstream Tutu CLI and corresponding source. Existing tuctl is not overwritten. Current target: Ubuntu 24.04 and compatible Debian/Ubuntu hosts, kernel eBPF/WireGuard support required; other versions are not certified.

After a tested tagged release is published:
```sh
bash <(curl -fsSL https://raw.githubusercontent.com/LordDeveloper/echoguard/master/install.sh)
```

The optional kernel-specific checksum module is **not** prebuilt for all kernels. This release reports its availability; it does not modify NIC offloading, install DKMS or reboot. Diagnose checksum/capture before production deployment.

## Create and join

On A (Tutu client):
```sh
sudo echoguard tunnel add
# or noninteractive:
sudo echoguard tunnel add --name blu --local 192.0.2.10 --remote 198.51.100.20 --local-addr 172.24.2.1/30 --remote-addr 172.24.2.2/30 --uid 123 --port 52997
```
On B (Tutu server):
```sh
sudo echoguard join
```
Paste the displayed link into B's prompt. It contains B's private key/PSK and expires locally after 24 hours; no A private key. Keep it secret; offline expiry is not a distributed one-time-use guarantee. The CLI writes mode 0600 files. The daemon applies changes asynchronously; inspect `echoguard status` and `journalctl -u echoguard`. Choose fresh interface, subnet, UID and port; existing objects are not overwritten. A and B have independent YAML. Mapping ports live on the receiving side only.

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
echoguard status --json
echoguard
```

## Safety and scope

- Configuration: `/etc/echoguard/<name>.yaml`; daemon polls file metadata/content once per second, including touch and atomic replacement. Invalid files retain previous runtime; failed valid apply attempts restore the previous runtime. Valid edits restart that tunnel, interrupting its sessions. Existing unrelated routes, TC filters and peer UIDs are never deliberately replaced.
- Dedicated policy table per UDP port, full fwmark and destination match. No default route changes. Optional CIDR routes are checked for overlaps. Tutu may be initialized when absent and when both TC hook sites are clear; existing Tutu role conflicts are rejected.
- On orderly shutdown, owned resources are removed, shared Tutu programs and pre-existing mappings remain. If the daemon is killed or kernel cleanup fails, stale owned resources may require manual cleanup before restart. No broad flushes.
- Profiles are initial MTU/keepalive presets, not measured tuning; restricted profile is IPv4 only and may be unsuitable for some traffic. Test handshake and MTU before production.
- Current alpha: interactive terminal home, list/status/diagnose, offline link, port parser, TCP+UDP/PROXY relay, watcher and rollback attempt, installer and tag workflow. Automatic failover, full IPsec forwarding, advanced statistics, self-healing, hardened crash recovery, in-place upgrade and live network integration qualification are not complete.
- PROXY receiver must explicitly support the selected version. Only authorized destinations and clients should be exposed. A local firewall is still your responsibility.
