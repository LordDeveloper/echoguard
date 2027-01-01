#!/usr/bin/env bash
# Build optional modules against exact packaged kernel headers, not CI's uname.
set -euo pipefail

OUT="$(realpath -m "$1")"
DISTRO="$2"
ARCH="$3"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
tar -xzf "$OUT/tutu-source.tar.gz" -C "$TMP" tutu/tutu_csum_fixup
SRC="$TMP/tutu/tutu_csum_fixup"
cp "$SRC/Makefile.in" "$SRC/Makefile"
mkdir -p "$OUT/checksum-modules"

case "$DISTRO:$ARCH" in
 ubuntu*:amd64|ubuntu*:arm64) flavor=generic ;;
 debian*:amd64) flavor=amd64 ;;
 debian*:arm64) flavor=arm64 ;;
 *) echo "Unsupported module build target: $DISTRO:$ARCH"; exit 1 ;;
esac

# Pick the newest available exact ABI for each major.minor line (up to 4),
# plus the explicitly requested Ubuntu ABI when its headers are still in apt.
mapfile -t kernels < <(
 apt-cache pkgnames linux-headers- | sed -nE "s/^linux-headers-([0-9]+\.[0-9]+\.[0-9]+[0-9A-Za-z.+_-]*-$flavor)$/\1/p" |
 sort -Vu | awk -F. '{latest[$1 "." $2]=$0} END {for (v in latest) print latest[v]}' |
 sort -V | tail -n 4
)
if [[ "$DISTRO" == ubuntu* ]]; then
 kernels+=(6.8.0-111-generic)
fi
mapfile -t kernels < <(printf '%s\n' "${kernels[@]}" | sed '/^$/d' | sort -Vu)

build_one() (
 local_kernel="$1"
 package="linux-headers-$local_kernel"
 apt-cache show "$package" >/dev/null 2>&1 || return 1
 DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends "$package" || return 1
 [[ -d "/lib/modules/$local_kernel/build" ]] || return 1
 make -C "/lib/modules/$local_kernel/build" M="$SRC" clean || return 1
 make -j2 -C "/lib/modules/$local_kernel/build" M="$SRC" modules || return 1
 module="$SRC/tutu_csum_fixup.ko"
 [[ -f "$module" ]] || return 1
 magic="$(modinfo -F vermagic "$module")" || return 1
 [[ "${magic%% *}" == "$local_kernel" ]] || return 1
 install -D -m 644 "$module" "$OUT/checksum-modules/$local_kernel/tutu_csum_fixup.ko" || return 1
 echo "Prebuilt checksum module: $local_kernel"
)

DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends kmod
for kernel in "${kernels[@]}"; do
 if ! build_one "$kernel"; then
  echo "::warning::Could not build checksum module for $DISTRO/$ARCH/$kernel; DKMS fallback remains available."
 fi
done
echo "Prebuilt module inventory for $DISTRO/$ARCH:"
find "$OUT/checksum-modules" -name '*.ko' -printf '%P\n' | sort
