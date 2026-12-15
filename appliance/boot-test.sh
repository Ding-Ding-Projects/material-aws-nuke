#!/usr/bin/env bash
# Boots an appliance image in QEMU and waits until the web app and the Tailscale sign-in
# page both answer. Nothing signs in anywhere: it only opens the two pages.
# Usage: boot-test.sh <x86-64|arm64> <image.qcow2 or image.raw> [minutes to wait, default 20]
set -euo pipefail
arch=${1:?x86-64 or arm64}; image=${2:?image file}; minutes=${3:-20}
work=$(mktemp -d); log="${SERIAL_LOG:-$work/serial.log}"
cp "$image" "$work/disk"
fmt=raw; case "$image" in *.qcow2) fmt=qcow2 ;; esac
# Give the disk room to grow, like a real virtual machine disk; the data partition grows into it at first boot.
qemu-img resize -q -f $fmt "$work/disk" +4G
accel=tcg; [ -w /dev/kvm ] && accel=kvm
case "$arch" in
  x86-64)
    code=/usr/share/OVMF/OVMF_CODE_4M.fd; vars=/usr/share/OVMF/OVMF_VARS_4M.fd
    cp "$vars" "$work/vars.fd"
    set -- qemu-system-x86_64 -machine q35,accel=$accel -cpu max \
      -drive if=pflash,format=raw,readonly=on,file="$code" -drive if=pflash,format=raw,file="$work/vars.fd" ;;
  arm64)
    code=/usr/share/AAVMF/AAVMF_CODE.fd; vars=/usr/share/AAVMF/AAVMF_VARS.fd
    cp "$vars" "$work/vars.fd"
    set -- qemu-system-aarch64 -machine virt,accel=$accel -cpu max \
      -drive if=pflash,format=raw,readonly=on,file="$code" -drive if=pflash,format=raw,file="$work/vars.fd" ;;
  *) echo "Unknown architecture $arch" >&2; exit 1 ;;
esac
"$@" -m 4096 -smp 4 -nographic -serial file:"$log" -monitor none \
  -drive if=virtio,format=$fmt,file="$work/disk" \
  -netdev user,id=n0,hostfwd=tcp:127.0.0.1:18740-:8740,hostfwd=tcp:127.0.0.1:18741-:8741 \
  -device virtio-net-pci,netdev=n0,romfile= &
qemu=$!
trap 'kill $qemu 2>/dev/null || true' EXIT
echo "Booting with $accel acceleration; serial log at $log"
app=no; login=no
deadline=$(( $(date +%s) + minutes * 60 ))
while [ "$(date +%s)" -lt $deadline ]; do
  sleep 10
  kill -0 $qemu 2>/dev/null || { echo "QEMU stopped early" >&2; tail -n 80 "$log" >&2; exit 1; }
  [ $app = no ] && curl -fsS -m 5 http://127.0.0.1:18740/api/auth/status >/dev/null 2>&1 && { app=yes; echo "Web app answers on 8740"; }
  [ $login = no ] && curl -fsS -m 5 http://127.0.0.1:18741/ >/dev/null 2>&1 && { login=yes; echo "Tailscale sign-in page answers on 8741"; }
  if [ $app = yes ] && [ $login = yes ]; then echo "Boot test passed"; exit 0; fi
done
echo "Timed out: web app $app, sign-in page $login" >&2
tail -n 120 "$log" >&2
exit 1
