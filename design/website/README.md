# Website design boards

These boards are the design for the project website (GitHub Pages). They use the
same control room look as the app boards in the folder above: glass panels with
corner brackets, arcade keys, lever switches with lamps, needle gauges,
seven-segment readouts and an annunciator panel. Every search bar has the regex
block builder.

The boards and the live pages come from one source, so they cannot drift apart:

- `site/src/<page>.html` holds each page's content.
- `python3 site/tools/build.py` writes the live pages to `site/` and these boards
  (`*.dc.html` and `canvas.json`) here.
- `site/assets/site.css` is shared by both. `site/assets/site.js` adds the
  behaviour on the live pages: search with the regex builder, the Ctrl K palette,
  the settings drawer, toasts, the first-visit tour, the live demo, the resource
  type browser and the download buttons.

| Board | Page |
| --- | --- |
| Main.dc.html | Home, `index.html` |
| Features.dc.html | `features.html` |
| Demo.dc.html | `demo.html`, a dry run on made-up data that runs in the browser |
| Types.dc.html | `types.html`, every resource type with search and filters |
| Download.dc.html | `download.html`, reads the newest build from GitHub releases |
| Safety.dc.html | `safety.html` |
| Docs.dc.html | `docs.html`, links into the aws-nuke docs under `/docs/` |
| Tools.dc.html | The palette, settings drawer, toast and tour shared by every page |
| NotFound.dc.html | `404.html` |

Each board has tweaks for dark or light, accent colour, motion and density.
The website is published by `.github/workflows/docs.yaml`, which builds the
aws-nuke docs into `/docs/` and puts these pages at the root.
