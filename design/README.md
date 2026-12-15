# Design boards

These boards describe every screen of the Material aws-nuke desktop app, the web
server, the appliance and the deployment app. Each `.dc.html` file is one screen;
`canvas.json` lays them out on pages.

| Page | Boards |
| --- | --- |
| Start | Home, First-run setup |
| Sign in | Sign in to AWS |
| Config and filters | Config builder, Filters and presets |
| Resource types | Resource types |
| Runs and results | Run, Battlefield, Dependency order, Results, History |
| Full nuke | Full nuke mode, Launch code |
| Confirmation minigames | Confirmation minigames |
| Servers | Servers |
| Deployment app | Deploy the server |
| Dependencies | Dependencies |
| Settings | Settings |

## Look

A dark glass interface built on Material 3: translucent cards with backdrop blur,
amber and toxic-green glows, hazard stripes and constant motion. Every animation has a
still equivalent when the operating system asks for reduced motion.

## Behaviour the boards fix in place

- Dry runs are the default. A real run needs a confirmation minigame whose difficulty
  matches the damage: hold to confirm, cut the wires, two keys and a slider, and for
  full nuke a keypad launch code followed by a countdown. No step asks you to type a
  confirmation sentence.
- Full nuke covers every region and every resource type, and always keeps the identity
  the app signs in with, IAM Identity Center roles, `OrganizationAccountAccessRole` and
  federated identity providers.
- The battlefield view appears only during real runs. Every unit on it is a resource
  reported by aws-nuke; its state on screen follows the engine's events, and big targets
  such as VPCs, clusters and full buckets get a larger effect. The plain log stays one
  click away.
- When a delete fails because something still depends on the resource, dependents that
  are already part of the same run are deleted first and the resource is retried. Nothing
  outside the run is ever added.
