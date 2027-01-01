#!/usr/bin/env bash
set -euo pipefail
umask 077
REPO=LordDeveloper/echoguard
RELEASE_VERSION="${ECHOGUARD_VERSION:-latest}"
[[ $EUID -eq 0 ]] || { echo "Run as root"; exit 1; }
case "$(uname -m)" in x86_64) arch=amd64;; aarch64|arm64) arch=arm64;; *) echo "Unsupported CPU"; exit 1;; esac
[[ "$RELEASE_VERSION" == latest || "$RELEASE_VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([.-][A-Za-z0-9.-]+)?$ ]] || { echo "Invalid version"; exit 1; }
command -v systemctl >/dev/null || { echo "systemd required";exit 1; }
command -v apt-get >/dev/null || { echo "This installer currently supports Debian/Ubuntu with apt.";exit 1; }
[[ -r /etc/os-release ]] || { echo "Missing distribution information"; exit 1; }
read -r os_id os_version_id < <(. /etc/os-release; printf '%s %s\n' "${ID:-unknown}" "${VERSION_ID:-unknown}")
case "$os_id:$os_version_id" in
 ubuntu:22.04) distro=ubuntu22.04;;
 ubuntu:24.04) distro=ubuntu24.04;;
 ubuntu:26.04) distro=ubuntu26.04;;
 debian:12) distro=debian12;;
 debian:13) distro=debian13;;
 *) echo "Unsupported distribution: $os_id $os_version_id. Available: Ubuntu 22.04/24.04/26.04, Debian 12/13."; exit 1;;
esac
# Use prebuilt binaries; build the kernel-specific checksum module locally via DKMS.# Never compile on the target server.

install_deps() {
 apt-get update
 DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates curl tar wireguard-tools iproute2 ethtool nftables iptables procps
}

install_checksum_fixup() (
 set -euo pipefail

 local kernel version source_dir module_dir backend
 kernel="$(uname -r)"

 echo "Installing Tutu checksum fixup for kernel $kernel..."

 # Install kernel-specific build dependencies.
 apt-get update || return 1

 DEBIAN_FRONTEND=noninteractive apt-get install -y \
  --no-install-recommends \
  build-essential dkms "linux-headers-$kernel" || return 1

 # Verify kernel headers.
 if [[ ! -d "/lib/modules/$kernel/build" ]];then
  echo "Missing kernel headers for $kernel" >&2
  return 1
 fi

 # Detect the bundled Tutu version.
 backend="$tmp/bundle/tuctl"

 version="$("$backend" version 2>&1 | \
  sed -nE 's/^tutuicmptunnel: ([0-9]+(\.[0-9]+)+).*/\1/p')"

 if [[ ! "$version" =~ ^[0-9]+(\.[0-9]+)+$ ]];then
  echo "Unable to detect Tutu version." >&2
  return 1
 fi

 # Extract the bundled Tutu source.
 source_dir="$tmp/checksum-source"
 mkdir -p "$source_dir" || return 1

 tar -xzf "$tmp/bundle/tutu-source.tar.gz" \
  -C "$source_dir" \
  --no-same-owner \
  --no-same-permissions || return 1

 module_dir="$source_dir/tutu/tutu_csum_fixup"

 if [[ ! -f "$module_dir/Makefile.in" ||
       ! -f "$module_dir/dkms.conf.in" ||
       ! -f "$module_dir/tutu_csum_fixup.c" ||
       ! -f "$module_dir/csum-hack.h" ]];then
  echo "Checksum module source is missing." >&2
  return 1
 fi

 cd "$module_dir" || return 1

 cp Makefile.in Makefile || return 1

 sed "s/@tutuicmptunnel_VERSION@/$version/g" \
  dkms.conf.in > dkms.conf || return 1

 # Register the module only when necessary.
 if [[ ! -d "/var/lib/dkms/tutu_csum_fixup/$version" ]];then
  dkms add . || return 1
 fi

 # Build and install for the running kernel.
 if ! dkms status -m tutu_csum_fixup \
  -v "$version" -k "$kernel" | grep -q ': installed';then

  dkms build -m tutu_csum_fixup \
   -v "$version" -k "$kernel" || return 1

  dkms install -m tutu_csum_fixup \
   -v "$version" -k "$kernel" || return 1
 fi

 depmod -a "$kernel" || return 1

 # Load the module without restarting Tutu.
 if [[ ! -d /sys/module/tutu_csum_fixup ]];then
  modprobe tutu_csum_fixup force_sw_checksum=1 || return 1
 fi

 # Repair the runtime parameter without unloading the module.
 if [[ -w /sys/module/tutu_csum_fixup/parameters/force_sw_checksum ]];then
  echo 1 > /sys/module/tutu_csum_fixup/parameters/force_sw_checksum || return 1
 fi

 # Verify the runtime configuration.
 if [[ "$(cat /sys/module/tutu_csum_fixup/parameters/force_sw_checksum 2>/dev/null)" != 1 ]];then
  echo "Checksum fixup runtime verification failed." >&2
  return 1
 fi

 # Configure boot persistence.
 mkdir -p /etc/modules-load.d /etc/modprobe.d || return 1

 printf '%s\n' 'tutu_csum_fixup' \
  > /etc/modules-load.d/echoguard-checksum.conf || return 1

 printf '%s\n' 'options tutu_csum_fixup force_sw_checksum=1' \
  > /etc/modprobe.d/echoguard-checksum.conf || return 1

 echo "Tutu checksum fixup installed and loaded successfully."
)

if [[ -z "${ECHOGUARD_UPDATE_FROM:-}" ]];then install_deps;fi
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
name="echoguard-linux-$distro-$arch.tar.gz"
if [[ "$RELEASE_VERSION" == latest ]];then base="https://github.com/$REPO/releases/latest/download";else base="https://github.com/$REPO/releases/download/$RELEASE_VERSION";fi
# Prefer a native package. For 26.04, a previous release can supply the
# statically linked EchoGuard binary if the host already has its own Tutu.
# Do not install an older native Tutu binary on the newer OS automatically.
if http="$(curl -fLS --retry 3 -w '%{http_code}' "$base/$name" -o "$tmp/$name")"; then
 :
elif [[ "$http" == 404 && "$distro" == ubuntu26.04 ]] && command -v tuctl >/dev/null; then
 echo "Native Ubuntu 26.04 package not in this release yet. Using the Ubuntu 24.04 EchoGuard bundle with your existing tuctl (compatibility mode)." >&2
 name="echoguard-linux-ubuntu24.04-$arch.tar.gz"
 curl -fLS --retry 3 "$base/$name" -o "$tmp/$name"
else
 echo "Release asset unavailable ($http): $name. Check the release status." >&2
 exit 1
fi
curl -fLS --retry 3 "$base/$name.sha256" -o "$tmp/$name.sha256"
(cd "$tmp";sha256sum --strict -c "$name.sha256")
mkdir "$tmp/bundle"
tar -xzf "$tmp/$name" -C "$tmp/bundle" --no-same-owner --no-same-permissions
candidate="$("$tmp/bundle/echoguard" --version)"
echo "$candidate"
if [[ -n "${ECHOGUARD_UPDATE_FROM:-}" ]];then
 current="$ECHOGUARD_UPDATE_FROM"
 next="${candidate#echoguard }"
 [[ "$next" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([.-][A-Za-z0-9.-]+)?$ ]] || { echo "Invalid release binary version: $candidate";exit 1; }
 if [[ "$current" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([.-][A-Za-z0-9.-]+)?$ ]] && dpkg --compare-versions "${next#v}" le "${current#v}";then
  echo "No newer release available (installed $current, latest $next). No changes made."
  exit 0
 fi
 install_deps
fi
# The native patched backend is private to EchoGuard. Never overwrite an
# existing system tuctl or replace an externally loaded BPF program.
private_backend=/usr/local/libexec/echoguard/tuctl
backend_changed=0
backend_previous=0
install_native_backend() {
 local deps
 [[ -x "$tmp/bundle/tuctl" ]] || { echo "Missing native tuctl binary"; return 1; }
 deps="$(ldd "$tmp/bundle/tuctl" 2>&1 || true)"
 if grep -q 'not found' <<< "$deps"; then
  echo "Backend library/ABI mismatch; install compatible upstream tuctl before proceeding."
  return 1
 fi
}
install_private=0
if [[ "$name" == "echoguard-linux-$distro-$arch.tar.gz" && -f "$tmp/bundle/TUTU-PATCHES" ]];then
 if [[ -x "$private_backend" ]] || ! command -v tuctl >/dev/null;then
  install_private=1
 else
  # Only adopt the managed backend when the shared backend is clearly unloaded.
  # A loaded or indeterminate external backend remains untouched.
  if ! shared_status="$(tuctl status 2>&1)";then
   if grep -qi 'not loaded' <<< "$shared_status";then install_private=1;fi
  fi
 fi
fi
if [[ "$install_private" == 1 ]];then
 install_native_backend
 install -d -m 755 "$(dirname "$private_backend")"
 if [[ -f "$private_backend" ]];then
  install -m 755 "$private_backend" "$tmp/tuctl.previous"
  backend_previous=1
 fi
 install -m 755 "$tmp/bundle/tuctl" "$private_backend.new"
 mv -f "$private_backend.new" "$private_backend"
 backend_changed=1
 echo "Installed EchoGuard-managed Tutu verifier compatibility fix."
elif command -v tuctl >/dev/null;then
 echo "Existing shared Tutu backend retained."
fi
if ! command -v tuctl >/dev/null;then
 install_native_backend
 install -m 755 "$tmp/bundle/tuctl" /usr/local/sbin/tuctl
fi
install -d -m 700 /etc/echoguard /etc/echoguard/state /etc/echoguard/backups
if [[ -f /usr/local/sbin/echoguard ]];then
 install -m 755 /usr/local/sbin/echoguard /usr/local/sbin/echoguard.previous
fi
install -m 755 "$tmp/bundle/echoguard" /usr/local/sbin/echoguard.new
mv -f /usr/local/sbin/echoguard.new /usr/local/sbin/echoguard
install -m 644 "$tmp/bundle/echoguard.service" /etc/systemd/system/echoguard.service
install -d -m 755 /usr/local/share/echoguard
install -m 644 "$tmp/bundle/TUTU-LICENSE" "$tmp/bundle/TUTU-REVISION" /usr/local/share/echoguard/
install -m 644 "$tmp/bundle/tutu-source.tar.gz" /usr/local/share/echoguard/

if [[ -f "$tmp/bundle/TUTU-PATCHES" ]];then install -m 644 "$tmp/bundle/TUTU-PATCHES" /usr/local/share/echoguard/;fi

# Install and repair the kernel-specific checksum module.
checksum_fixup_ok=0

if [[ "$install_private" == 1 ]];then
 if install_checksum_fixup;then
  checksum_fixup_ok=1
 else
  echo "WARNING: Tutu checksum fixup installation failed." >&2
  echo "ICMP tunnels may experience checksum errors." >&2
 fi
else
 echo "External Tutu backend retained; checksum module left unchanged."
fi

systemctl daemon-reload

systemctl enable echoguard.service
if ! systemctl restart echoguard.service;then
 if [[ "$backend_changed" == 1 ]];then
  if [[ "$backend_previous" == 1 ]];then install -m 755 "$tmp/tuctl.previous" "$private_backend";else rm -f "$private_backend";fi
 fi
 if [[ -f /usr/local/sbin/echoguard.previous ]];then mv -f /usr/local/sbin/echoguard.previous /usr/local/sbin/echoguard;systemctl restart echoguard.service || true;fi
 echo "Service failed; inspect journalctl -u echoguard.service";exit 1
fi
echo "Installed successfif [[ "$checksum_fixup_ok" == 1 ]];then
 echo "Checksum fixup: installed and active."
else
 echo "Checksum fixup: not verified; run echoguard doctor."
fi

echo "The daemon manages scoped per-tunnel UDP INPUT rules; no firewall rules are flushed, and no offloading or default route settings are changed by the installer."ully."
echo "Checksum fixup is kernel-specific; run echoguard doctor. The daemon manages scoped per-tunnel UDP INPUT rules; no firewall rules are flushed, and no offloading or default route settings are changed by the installer."


# New TUI updater re-executes the binary itself once its terminal is restored.
# Direct installations and pre-handoff updaters open the installed menu here.
if [[ "${ECHOGUARD_MENU_HANDOFF:-}" != parent && "${ECHOGUARD_NO_MENU:-}" != 1 && -t 0 && -t 1 ]];then
 rm -rf "$tmp"
 trap - EXIT
 exec /usr/local/sbin/echoguard
fi
echo "Run: echoguard"
