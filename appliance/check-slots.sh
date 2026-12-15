#!/usr/bin/env bash
# Checks the partition layout of a UEFI appliance image for whole-system updates: the boot
# partition, system slot A named after the version, an empty slot B of the same size, and the
# data partition. Also checks that the update files for that version were written.
# Usage: check-slots.sh <image.img> <version> <x86-64|arm64> <folder with the update files>
set -euo pipefail
img=${1:?image file}; version=${2:?version}; arch=${3:?architecture}; dist=${4:?folder}
parts=$(sfdisk --json "$img" | jq -c '[.partitiontable.partitions[] | {name: (.name // ""), size}]')
echo "$parts" | jq -r '.[] | "\(.name)  \(.size) sectors"'
names=$(echo "$parts" | jq -r '[.[].name] | join(",")')
want="ESP,material-aws-nuke_${version},_empty,material-aws-nuke-var"
# The boot partition's name varies with the tools, so only the last three are compared by name.
[ "$(echo "$names" | cut -d, -f2-)" = "$(echo "$want" | cut -d, -f2-)" ] || { echo "Partitions are $names, expected $want" >&2; exit 1; }
a=$(echo "$parts" | jq '.[1].size'); b=$(echo "$parts" | jq '.[2].size')
[ "$a" = "$b" ] || { echo "Slot A has $a sectors and slot B has $b" >&2; exit 1; }
for f in "material-aws-nuke-appliance_${version}_${arch}.root.raw.xz" "material-aws-nuke-appliance_${version}_${arch}.efi"; do
  [ -s "$dist/$f" ] || { echo "Missing update file $f" >&2; exit 1; }
done
echo "System slots check passed"
