# Design boards

These boards describe every screen of the Material aws-nuke desktop app, the web
server, the appliance and the deployment app. Each `.dc.html` file is one screen;
`canvas.json` lays them out on pages.

| Page | Boards |
| --- | --- |
| App shell and search | App shell, Search and regex builder, Control room, First run |
| Start | Home, First-run setup |
| Sign in | Sign in to AWS, Locked until an AWS account is found |
| Reactor glass controls | Reactor glass controls, Config studio: Run engine |
| Config and filters | Config builder, Filters and presets, Config studio: Targets, Config studio: Keep rules, Config studio: Presets, Config studio: YAML |
| Resource types and clouds | Resource types, Coverage, Clouds, Clouds: Azure, Clouds: Google Cloud, Clouds: locked |
| Runs and results | Run, Battlefield, Battlefield lock, Dependency order, Results, History, Battlefield: nuke drop, Battle report |
| Full nuke | Full nuke mode, Launch code |
| Tools, folders and queue | Tools: Base64, Folders and external editor, Run queue, Presets on blank editors |
| Schedules and locks | Schedules, Toy locks and shortcuts |
| Extensions | Extensions, Extension permissions |
| Documentation and help | Documentation, Info buttons and explained settings |
| Charts, bulk and export | Live charts, Bulk actions, Export, Collapsible filters |
| Look and logo | Colour picker and translator, Edit appearance, Logo |
| Account states | Account states, Account states: reset preview |
| Confirmation minigames | Confirmation minigames, Level 1: hold to confirm, Level 2: cut the wires, Level 3: two keys and the slider, Level 4: launch code |
| Servers | Servers, Web app: first user sign-up, Web app: sign in, Web app: AWS sign-in in the page, Appliance: first boot, Appliance: Tailscale sign-in |
| Deployment app | Deploy the server, Pick where it runs, Instances, Write an appliance drive, Build from bundled source |
| Dependencies | Dependencies |
| Settings | Settings: Look, Settings: Sound and voice, Settings: Focus modes, Personal touches, Settings: Safety, Settings: Motion, Settings: Language and personality, Settings: Layout and tabs, Settings: Help and setup, Settings: Data, Settings: About |
| Updates and changelog | Update coming soon, Changelog, Button shine and reminders |

82 boards in all.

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
