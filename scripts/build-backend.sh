#!/usr/bin/env bash
set -euo pipefail
export PATH=/usr/bin:/bin:$PATH
REF=2bfaaa7248c8b0a5a7ad82274cfb4841ae33bf94
SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
PATCH="$SCRIPT_DIR/patches/tutu-session-padding.patch"
OUT="$(realpath -m "$1")"
mkdir -p "$OUT"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
git clone --no-checkout https://github.com/hrimfaxi/tutuicmptunnel.git "$TMP/tutu"
git -C "$TMP/tutu" checkout --detach "$REF"
git -C "$TMP/tutu" submodule update --init --recursive
# The 5.15 verifier rejects uninitialized padding in session_map values.
# Apply to the exact pinned revision and include the modified source in releases.
git -C "$TMP/tutu" apply --check "$PATCH"
git -C "$TMP/tutu" apply "$PATCH"
# Include corresponding patched upstream source (and submodules) with published binaries.
tar --exclude=.git -C "$TMP" -czf "$OUT/tutu-source.tar.gz" tutu
cmake -S "$TMP/tutu" -B "$TMP/build" -DCMAKE_BUILD_TYPE=Release -DENABLE_HARDEN_MODE=ON -DUSE_SYSTEM_LIBBPF_BPFTOOL=OFF -DBUILD_TESTING=OFF
cmake --build "$TMP/build" --target tuctl -j2
install -m 755 "$TMP/build/tuctl/tuctl" "$OUT/tuctl"
install -m 644 "$TMP/tutu/LICENSE" "$OUT/TUTU-LICENSE"
printf '%s\n' "$REF" > "$OUT/TUTU-REVISION"

printf '%s\n' "tutu-session-padding.patch" > "$OUT/TUTU-PATCHES"
