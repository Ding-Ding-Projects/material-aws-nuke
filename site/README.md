# Website

The project website, published to GitHub Pages by `.github/workflows/docs.yaml`.
Plain HTML, CSS and JavaScript with no build tools beyond Python.

- Edit page content in `src/`, shared styles in `assets/site.css`, and behaviour in `assets/site.js`.
- Run `python3 site/tools/build.py` to write the pages here and the design boards in `design/website/`.
- Preview with `python3 -m http.server -d site` and open http://localhost:8000.

The live demo uses made-up data and never talks to AWS.
