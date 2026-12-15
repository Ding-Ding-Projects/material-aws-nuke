#!/usr/bin/env bash
# Checks a Raspberry Pi appliance image without a Pi: the first partition must be the FAT
# firmware partition with the Pi boot files, the kernel, its initrd, the Pi 4 device tree,
# config.txt and a cmdline.txt that boots the root partition by its label.
# QEMU can't run the Pi firmware or its network card, so this reads the disk instead.
# Usage: check-rpi.sh <image.img>
set -euo pipefail
img=${1:?image file}
start=$(sfdisk --json "$img" | jq -r '.partitiontable.partitions[0].start')
ssize=$(sfdisk --json "$img" | jq -r '.partitiontable.sectorsize // 512')
label=$(sfdisk --json "$img" | jq -r '.partitiontable.partitions[0].name // ""')
[ "$label" = RPI-FIRMWARE ] || { echo "First partition is '$label', not RPI-FIRMWARE" >&2; exit 1; }
root=$(sfdisk --json "$img" | jq -r '[.partitiontable.partitions[].name] | index("material-aws-nuke-root")')
[ "$root" != null ] || { echo "No partition named material-aws-nuke-root" >&2; exit 1; }
fat="$img@@$((start * ssize))"
listing=$(mdir -i "$fat" -b ::/)
echo "$listing"
missing=0
for f in start4.elf fixup4.dat vmlinuz initrd.img bcm2711-rpi-4-b.dtb config.txt cmdline.txt; do
  echo "$listing" | grep -qi "/$f\$" || { echo "Missing $f" >&2; missing=1; }
done
[ $missing = 0 ] || exit 1
cmdline=$(mtype -i "$fat" ::/cmdline.txt)
echo "cmdline.txt: $cmdline"
case "$cmdline" in *root=PARTLABEL=material-aws-nuke-root*) ;; *) echo "cmdline.txt does not boot the root partition" >&2; exit 1 ;; esac
mtype -i "$fat" ::/config.txt | grep -q '^arm_64bit=1' || { echo "config.txt is not 64-bit" >&2; exit 1; }
echo "Raspberry Pi image check passed"
