# Material AWS Nuke appliance

A disk image that boots straight into the Material AWS Nuke web app. It is a small Debian
system with Docker that starts three containers from archives built into the image, so it
needs no registry on first start:

| Container | Port | What it is |
|---|---|---|
| Web app | 8740 | The same web app as the `material-aws-nuke-server` container image |
| Tailscale | none | `tailscaled` on its own, with no automatic sign-in |
| Tailscale sign-in page | 8741 | A small page that starts Tailscale's own browser sign-in |

No Tailscale auth key, token or AWS credential is ever put in an image. Tailscale `serve`
and `funnel` stay off, so the web app is reached on your own network, or over your tailnet
once you sign in from the page on port 8741.

## Download

Releases tagged `appliance-v*` carry these files for `x86_64` and `arm64`:

| File | Use it for |
|---|---|
| `.qcow2` | QEMU, KVM, Proxmox, libvirt, UTM |
| `.vmdk` | VMware ESXi, Workstation, Fusion |
| `.vhdx` | Hyper-V (Generation 2, Secure Boot off) |
| `.vdi` | VirtualBox (enable EFI) |
| `.img.xz` | Writing to a USB drive, SD card or disk with a tool such as Raspberry Pi Imager, balenaEtcher or `xz -dc file.img.xz \| sudo dd of=/dev/sdX bs=4M` |

Check every download against `SHA256SUMS` before you use it. These images boot with UEFI.

### Raspberry Pi

`material-aws-nuke-appliance-<version>-rpi-arm64.img.xz` boots a Raspberry Pi 4, Pi 400 or
Compute Module 4 with the Pi's own boot firmware, so no UEFI firmware is needed. Write it to an
SD card or USB drive with Raspberry Pi Imager ("Use custom") or balenaEtcher, put it in the Pi
and plug in a network cable. The Pi needs a bootloader from 2020 or later, which reads GPT
disks; any Pi 4 updated since then has one. The Pi 5 and older boards are not supported yet.

Build it yourself with `sudo bash appliance/build.sh rpi /tmp/images 0.0.0 /tmp/dist`, and
check it without a Pi with `bash appliance/check-rpi.sh /tmp/dist/*.img`.

## First start

1. Start the machine. The console shows the addresses to open.
2. Open `http://material-aws-nuke.local:8740` (or the address on the console) and create the
   first account with your own user name and password.
3. To reach it away from home, open port 8741 on your own network and sign in to Tailscale.

The data partition grows to fill the disk on first start. There is no console or SSH
password; the appliance is run from the web app.

## Updates

**Whole system (x86_64 and arm64).** The disk has two system slots, A and B, plus a data
partition for Docker, accounts, settings and Tailscale state. A daily `systemd-sysupdate` timer
checks the project's `appliance-latest` release, verifies the files against its `SHA256SUMS`,
and writes the newer system into the slot that isn't running, with its own boot entry. The new
system starts at the next restart. It gets three tries: once the web app answers on port 8740,
the boot counts as good, and if it never does, the boot loader goes back to the version that
worked. Your data stays on the data partition through every update. To update at once, run
`systemd-sysupdate update` and restart from a root shell.

**Web app.** A daily timer also downloads the newest web app image from the project's
`server-v*` releases, checks it against that release's `SHA256SUMS` and stages it. The staged
image is used the next time the appliance starts, so an update never interrupts a scan or a
run. To apply it at once, run `material-aws-nuke-update --apply` from a root shell.

The Raspberry Pi image has one system slot, so for now it takes web app updates only.

## Build it yourself

On Linux with Docker (buildx), mkosi 25 or newer, `systemd-ukify`, `qemu-img` and `xz`:

```sh
appliance/fetch-images.sh amd64 /tmp/images        # or arm64; add --build-app to build the web app here
sudo appliance/build.sh x86-64 /tmp/images 0.1.0 /tmp/dist
appliance/boot-test.sh x86-64 /tmp/dist/*.qcow2    # boots it in QEMU and opens both pages
```

The `appliance image` workflow does the same for both architectures on every change under
`appliance/`, and boots each image in QEMU until ports 8740 and 8741 both answer before it
publishes a release.
