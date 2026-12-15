#!/usr/bin/env bash
# Builds the Material AWS Nuke appliance disk image for one architecture and converts it to
# every format the targets need. Run as root on Linux with mkosi, qemu-img and xz installed.
# Usage: build.sh <x86-64|arm64|rpi> <images folder from fetch-images.sh> <version> [output folder]
# rpi builds the arm64 system with the Raspberry Pi's own boot firmware (Pi 4, Pi 400, CM4).
set -euo pipefail
arch=${1:?x86-64, arm64 or rpi}; images=$(cd "${2:?images folder}" && pwd); version=${3:?version}
here=$(cd "$(dirname "$0")" && pwd); out=$(mkdir -p "${4:-$here/dist}" && cd "${4:-$here/dist}" && pwd)
for f in app.tar.gz tailscale.tar.gz tailscale-login.tar.gz; do [ -s "$images/$f" ] || { echo "Missing $images/$f; run fetch-images.sh first." >&2; exit 1; }; done
profile=()
case "$arch" in
  x86-64) short=x86_64 ;;
  arm64) short=arm64 ;;
  rpi) short=rpi-arm64; arch=arm64; profile=(--profile=rpi) ;;
  *) echo "Unknown architecture $arch" >&2; exit 1 ;;
esac
name="material-aws-nuke-appliance-$version-$short"

cd "$here/mkosi"
rm -rf out
"${MKOSI:-mkosi}" --force --architecture="$arch" "${profile[@]}" --image-version="$version" \
  --extra-tree="$images:/usr/share/material-aws-nuke/images" \
  --output="$name" build
raw="out/$name.raw"
[ -f "$raw" ] || raw=$(ls out/*.raw | head -n 1)

# Raw image for writing to a USB drive, SD card or disk, plus the virtual machine formats.
# The Raspberry Pi image is only ever written to an SD card or USB drive.
if [ ${#profile[@]} -eq 0 ]; then
qemu-img convert -O qcow2 -c "$raw" "$out/$name.qcow2"
qemu-img convert -O vmdk -o subformat=streamOptimized "$raw" "$out/$name.vmdk"
qemu-img convert -O vhdx "$raw" "$out/$name.vhdx"
qemu-img convert -O vdi "$raw" "$out/$name.vdi"
fi
xz -T0 -6 -c "$raw" > "$out/$name.img.xz"
cp "$raw" "$out/$name.img"
(cd "$out" && sha256sum "$name".* > "$name.sha256")
ls -l "$out"
