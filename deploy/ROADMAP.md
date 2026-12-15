# Deployment app roadmap

The deployment app shows every target it knows about. Targets that are not ready are listed with
the reason and cannot be picked, so nothing half-tested runs on your machine or your account.

| Target | State | What it waits on |
| --- | --- | --- |
| This computer (Docker) | Ready | Tested with a fake Docker in `test/deploy.test.js` and against Docker 29 locally. |
| Linux host over SSH | Ready | Uses key sign-in only (`BatchMode=yes`); the app never asks for or stores a password. |
| VirtualBox | Not ready | The x86_64 appliance disk images (`.vdi`/`.vmdk`) must be published and boot-tested first. |
| VMware | Not ready | Same as VirtualBox, with the `.vmdk` image. |
| USB drive | Not ready | The appliance images, plus a drive writer that never preselects a disk, never offers the system disk, asks you to type the disk name, and reads the image back after writing. |
| Raspberry Pi | Not ready | The arm64 Raspberry Pi image and the same drive writer. |
| AWS load balancer (ECS Fargate) | Not ready | A cost screen that lists every resource and its monthly price before anything is created, and a clean-up that removes only what the app created. |
| AWS appliance (AMI) | Not ready | The appliance image, plus the same cost screen and clean-up. |

## Rules every target follows

- Nothing is created until you confirm on the last wizard step.
- The app only manages instances it created; they carry the label
  `io.github.ding-ding-projects.material-aws-nuke.deploy`.
- Removing an instance asks you to type its name. Deleting its data is a separate hold.
- Administrator prompts are always the operating system's own; the app never stores or replays them.
