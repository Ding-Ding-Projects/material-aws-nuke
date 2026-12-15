#!/usr/bin/env python3
"""Build the Material aws-nuke website and its design boards from one source.

site/src/<page>.html holds each page's main content. This script wraps every page
in the shared top bar and footer and writes:
  site/<file>.html           the live pages (served by GitHub Pages)
  design/website/*.dc.html   the design boards (one per page) and canvas.json
Placeholders: @@icon:NAME@@, @@link:PAGE@@, @@types@@, @@services@@, @@version@@, @@cc@@, @@include:PAGE@@ (printable edition).
Run: python3 site/tools/build.py [--css-url URL]  (URL = where boards load site.css)
"""
import json, re, sys, datetime, pathlib

ROOT = pathlib.Path(__file__).resolve().parents[2]
SITE = ROOT / "site"
DESIGN = ROOT / "design" / "website"

PAGES = [
    # id, title, live file, board file, nav label, canvas page name, board height
    ("home", "Material aws-nuke: clean out a cloud account from a control room", "index.html", "Main.dc.html", "Home", "Home", 3000),
    ("features", "Features", "features.html", "Features.dc.html", "Features", "Features", 2900),
    ("demo", "Live demo", "demo.html", "Demo.dc.html", "Live demo", "Live demo", 1900),
    ("types", "Resource types", "types.html", "Types.dc.html", "Resource types", "Resource types", 1900),
    ("download", "Download", "download.html", "Download.dc.html", "Download", "Download", 2000),
    ("safety", "Safety", "safety.html", "Safety.dc.html", "Safety", "Safety", 2300),
    ("docs", "Docs", "docs.html", "Docs.dc.html", "Docs", "Docs", 1700),
    ("tools", "Site tools", None, "Tools.dc.html", None, "Site tools", 1500),
    ("notfound", "Page not found", "404.html", "NotFound.dc.html", None, "Site tools", 1000),
]

# Extra pages: one JSON file each in site/src/pages/ so new pages never clash with this list.
# {"id": "tools", "title": "...", "file": "tools.html", "board": "Toolbox.dc.html", "nav": null, "canvas": "Tools", "height": 1800, "order": 50}
for _pf in sorted((SITE / "src" / "pages").glob("*.json"), key=lambda p: (json.loads(p.read_text()).get("order", 99), p.name)):
    _p = json.loads(_pf.read_text())
    PAGES.append((_p["id"], _p["title"], _p.get("file"), _p["board"], _p.get("nav"), _p.get("canvas", _p["title"]), _p.get("height", 1600)))

ICONS = {
 "atom": '<circle cx="12" cy="12" r="2"/><ellipse cx="12" cy="12" rx="10" ry="4"/><ellipse cx="12" cy="12" rx="10" ry="4" transform="rotate(60 12 12)"/><ellipse cx="12" cy="12" rx="10" ry="4" transform="rotate(120 12 12)"/>',
 "search": '<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/>',
 "gear": '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 0 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 0 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 0 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 0 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>',
 "download": '<path d="M12 3v12"/><path d="m7 10 5 5 5-5"/><path d="M5 21h14"/>',
 "shield": '<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="m9 12 2 2 4-4"/>',
 "play": '<path d="M7 4v16l13-8z"/>',
 "bolt": '<path d="M13 2 4 14h7l-1 8 9-12h-7z"/>',
 "list": '<path d="M8 6h13M8 12h13M8 18h13"/><circle cx="4" cy="6" r="1"/><circle cx="4" cy="12" r="1"/><circle cx="4" cy="18" r="1"/>',
 "book": '<path d="M4 4.5A2.5 2.5 0 0 1 6.5 2H20v18H6.5A2.5 2.5 0 0 0 4 22.5z"/><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/>',
 "github": '<path d="M9 19c-4 1.5-4-2-6-2.5M15 22v-3.5c0-1 .1-1.4-.5-2 2.8-.3 5.5-1.4 5.5-6a4.6 4.6 0 0 0-1.3-3.2 4.2 4.2 0 0 0-.1-3.2s-1-.3-3.4 1.3a11.6 11.6 0 0 0-6 0C6.8 2.8 5.8 3.1 5.8 3.1a4.2 4.2 0 0 0-.1 3.2A4.6 4.6 0 0 0 4.4 9.5c0 4.6 2.7 5.7 5.5 6-.6.6-.6 1.2-.5 2V22"/>',
 "sun": '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
 "check": '<path d="m5 12 5 5 9-10"/>',
 "x": '<path d="M6 6l12 12M18 6 6 18"/>',
 "key": '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m10.7 12.3 9.8-9.8M17 6l3 3M14.5 8.5l2 2"/>',
 "terminal": '<path d="m4 17 6-5-6-5"/><path d="M12 19h8"/>',
 "cloud": '<path d="M17.5 19H7a5 5 0 1 1 1-9.9A6 6 0 0 1 19.5 11 4 4 0 0 1 17.5 19z"/>',
 "warning": '<path d="M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/><path d="M12 9v4M12 17h.01"/>',
 "target": '<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="6"/><circle cx="12" cy="12" r="2"/>',
 "lock": '<rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/>',
 "sliders": '<path d="M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M1 14h6M9 8h6M17 16h6"/>',
 "box": '<path d="M21 8 12 3 3 8v8l9 5 9-5z"/><path d="m3 8 9 5 9-5M12 13v8"/>',
 "server": '<rect x="3" y="3" width="18" height="7" rx="2"/><rect x="3" y="14" width="18" height="7" rx="2"/><path d="M7 6.5h.01M7 17.5h.01"/>',
 "rocket": '<path d="M5 15c-1.5 1.3-2 5-2 5s3.7-.5 5-2c.7-.8.7-2.1-.1-2.9a2.2 2.2 0 0 0-2.9-.1z"/><path d="M12 15 9 12a22 22 0 0 1 2-4A12.9 12.9 0 0 1 22 2c0 2.7-.8 7.5-6 11a22.4 22.4 0 0 1-4 2z"/><path d="M9 12H4s.5-3 2-4c1.6-1.1 5 0 5 0M12 15v5s3-.5 4-2c1.1-1.6 0-5 0-5"/>',
 "history": '<path d="M3 3v5h5"/><path d="M3.1 13A9 9 0 1 0 6 5.3L3 8"/><path d="M12 7v5l4 2"/>',
 "bell": '<path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9"/><path d="M10.3 21a1.9 1.9 0 0 0 3.4 0"/>',
 "help": '<circle cx="12" cy="12" r="10"/><path d="M9.1 9a3 3 0 0 1 5.8 1c0 2-3 3-3 3M12 17h.01"/>',
 "map": '<path d="m3 6 6-3 6 3 6-3v15l-6 3-6-3-6 3z"/><path d="M9 3v15M15 6v15"/>',
 "plus": '<path d="M12 5v14M5 12h14"/>',
 "copy": '<rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
}

def icon(name, size=None):
    s = f' style="width:{size}px;height:{size}px"' if size else ""
    return f'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"{s}>{ICONS[name]}</svg>'

def data():
    meta = json.loads((ROOT / "desktop/data/resource-meta.json").read_text())
    pkg = json.loads((ROOT / "desktop/package.json").read_text())
    types = meta["types"]; svc = meta["services"]
    cc = sum(1 for k in types if types[k] == "CloudControl" or k.startswith("AWS::"))
    return {"types": str(len(types)), "services": str(len(set(svc.values()))), "version": pkg["version"], "cc": str(cc)}

def nav_html(cur, board):
    out = []
    for pid, _t, f, b, label, _p, _h in PAGES:
        if not label: continue
        href = b if board else (f if pid != "docs" else "docs.html")
        cur_attr = ' aria-current="page"' if pid == cur else ""
        out.append(f'<a class="nav" href="{href}"{cur_attr}>{label}</a>')
    return "".join(out)

def top_html(cur, board):
    home = "Main.dc.html" if board else "index.html"
    return f'''<header class="top"><div class="in">
<a class="brand" href="{home}"><span class="logo">{icon("atom")}</span><span>Material aws-nuke<small>Control room</small></span></a>
<nav class="navs" aria-label="Pages">{nav_html(cur, board)}</nav>
<div class="tools">
<button class="searchkey" type="button" data-open="palette" aria-label="Search everything">{icon("search")}<span>Search everything</span><span class="kbd">Ctrl Shift F</span></button>
<button class="iconkey" type="button" data-act="theme" aria-label="Switch light or dark">{icon("sun")}</button>
<button class="iconkey" type="button" data-open="settings" aria-label="Site settings">{icon("gear")}</button>
</div></div><div class="hazard" aria-hidden="true"></div></header>'''

def foot_html(board):
    l = (lambda p: [x for x in PAGES if x[0] == p][0][3]) if board else (lambda p: [x for x in PAGES if x[0] == p][0][2])
    return f'''<footer><div class="in">
<span class="brand" style="font-size:15px"><span class="logo" style="width:30px;height:30px;border-radius:9px">{icon("atom")}</span>Material aws-nuke</span>
<nav aria-label="Footer"><a href="{l("features")}">Features</a><a href="{l("download")}">Download</a><a href="{l("safety")}">Safety</a><a href="{l("docs")}">Docs</a><a href="https://github.com/Ding-Ding-Projects/material-aws-nuke">Source on GitHub</a><a href="{l("toolbox")}">Toolbox</a><a href="{l("articles")}">Guides</a><a href="{l("changelog")}">Changelog</a><a href="{l("status")}">Status</a><a href="{l("gallery")}">Gallery</a><a href="{l("completeness")}">Feature list</a><a href="{l("support")}">Support</a><a href="{l("pricing")}">Free forever</a><a href="{l("print")}">Print edition</a></nav>
<span class="grow"></span><span class="small">Built on <a href="https://github.com/ekristen/aws-nuke">aws-nuke</a> by Erik Kristensen. MIT licence. Not made by or with Amazon Web Services.</span>
</div></footer>'''

FX = '<div class="fx" aria-hidden="true"><div class="grid"></div><div class="orb a"></div><div class="orb b"></div><div class="radar"></div><div class="scan"></div></div>'

def gauge(label, value, n0, n1, color="var(--acc)"):
    gid = "gz" + __import__("hashlib").md5(label.encode()).hexdigest()[:6]
    ticks = "".join(
        f'<line x1="{85+70*__import__("math").cos(__import__("math").radians(180+i*18)):.1f}" y1="{100+70*__import__("math").sin(__import__("math").radians(180+i*18)):.1f}" '
        f'x2="{85+(60 if i%5==0 else 64)*__import__("math").cos(__import__("math").radians(180+i*18)):.1f}" y2="{100+(60 if i%5==0 else 64)*__import__("math").sin(__import__("math").radians(180+i*18)):.1f}" stroke="currentColor" stroke-width="{3 if i%5==0 else 1.5}"/>'
        for i in range(11))
    return (f'<div class="gauge" style="color:{color}"><svg viewBox="0 0 170 132" aria-hidden="true">'
            f'<path d="M15 100a70 70 0 0 1 140 0" fill="none" stroke="#1d1a23" stroke-width="14" stroke-linecap="round"/>'
            f'<path d="M15 100a70 70 0 0 1 140 0" fill="none" stroke="url(#{gid})" stroke-width="6" stroke-linecap="round" opacity=".9"/>'
            f'<defs><linearGradient id="{gid}" x1="0" x2="1"><stop offset="0" stop-color="#39FF88"/><stop offset=".55" stop-color="#FFB300"/><stop offset="1" stop-color="#FF5A4E"/></linearGradient></defs>'
            f'<g opacity=".7">{ticks}</g>'
            f'<g class="needle" style="--n:{n1}deg;--n0:{n0}deg;--n1:{n1}deg"><path d="M85 100 L83 38 L85 30 L87 38 Z" fill="currentColor"/></g>'
            f'<circle cx="85" cy="100" r="9" fill="#2a2731" stroke="currentColor" stroke-width="2"/></svg>'
            f'<div class="val" data-val>{value}</div><div class="lbl">{label}</div></div>')

def search(target, placeholder, label, sample="", opened="", board=False):
    """A search bar with match-case and regex keys, plus the regex block builder.
    target: CSS selector of the items to filter (live). sample: comma list shown in the
    builder preview when there are no items. opened: 'open' shows the builder (boards)."""
    show = board and opened == "open"
    rxb = ""
    if show:
        rows = "".join(
            f'<div class="{c}">{t}</div>' for c, t in [
                ("m", "<mark>EC2Instance</mark>"), ("m", "<mark>EC2Volume</mark>"), ("m", "<mark>EC2VPC</mark>"),
                ("n", "S3Bucket"), ("n", "IAMRole"), ("m", "<mark>EC2SecurityGroup</mark>")])
        rxb = f'''<div class="rxb"><div class="row small mono muted" style="justify-content:space-between"><span>REGEX BUILDER: drag blocks to reorder, Alt and arrow keys work too</span><span class="tag ok">4 of 6 match</span></div>
<div class="blocks"><span class="blk"><i>start</i>^</span><span class="blk"><i>text</i><input value="EC2" size="4" aria-label="Text"/><button class="blkx" aria-label="Remove block">{icon("x")}</button></span><span class="blk"><i>anything</i>.*</span></div>
<div class="row chips"><button class="chip">{icon("plus")}Start</button><button class="chip">{icon("plus")}Text</button><button class="chip">{icon("plus")}Anything</button><button class="chip">{icon("plus")}Digits</button><button class="chip">{icon("plus")}One of</button><button class="chip">{icon("plus")}Optional</button><button class="chip">{icon("plus")}End</button></div>
<div class="levers"><label class="lever"><input type="checkbox" checked="checked"/><span class="track"><span class="knob"></span></span>Ignore case</label><label class="lever"><input type="checkbox"/><span class="track"><span class="knob"></span></span>Whole name</label></div>
<div class="pattern">/^EC2.*/i</div><div class="preview">{rows}</div></div>'''
    return (f'<div class="searchwrap" data-filter="{target}" data-sample="{sample}">'
            f'<div class="searchx{" focus" if show else ""}">{icon("search")}<input type="search" placeholder="{placeholder}" aria-label="{label}" value="{"^EC2.*" if show else ""}"/>'
            f'<span class="hits" aria-live="polite"></span>'
            f'<button class="rxkey" type="button" data-k="case" aria-pressed="false" title="Match case">Aa</button>'
            f'<button class="rxkey{" on" if show else ""}" type="button" data-k="rx" aria-pressed="{"true" if show else "false"}" title="Regular expression and builder">.* Regex</button></div>{rxb}</div>')

def typesample(n=18):
    meta = json.loads((ROOT / "desktop/data/resource-meta.json").read_text())
    rows = []
    for k in sorted(meta["types"])[:: max(1, len(meta["types"]) // n)][:n]:
        rows.append(f'<tr><td class="mono">{k}</td><td>{meta["services"].get(k, "")}</td><td><span class="tag cyan">{meta["types"][k]}</span></td></tr>')
    return "".join(rows)

def fill(src, board, d):
    # @@include:PAGE@@ inlines another page's source (the printable edition). Links to pages that are
    # also included become in-page anchors (#ed-PAGE); search bars are left out of included copies.
    included = set(re.findall(r"@@include:([a-z]+)@@", src))
    def include(m):
        part = (SITE / "src" / f"{m.group(1)}.html").read_text()
        part = re.sub(r"@@link:([a-z]+)@@(#[\w-]+)?", lambda k: (k.group(2) or f"#ed-{k.group(1)}") if k.group(1) in included else k.group(0), part)
        part = re.sub(r"@@search:[^@]+@@", "", part)
        title = [x for x in PAGES if x[0] == m.group(1)][0][1]
        return f'<section class="edition-part" id="ed-{m.group(1)}" data-title="{title}">{part}</section>'
    src = re.sub(r"@@include:([a-z]+)@@", include, src)
    def link(m):
        p = [x for x in PAGES if x[0] == m.group(1)][0]
        return p[3] if board else p[2]
    src = re.sub(r"@@icon:([a-z]+)(?::(\d+))?@@", lambda m: icon(m.group(1), m.group(2)), src)
    src = re.sub(r"@@link:([a-z]+)@@", link, src)
    src = re.sub(r"@@gauge:([^@]+)@@", lambda m: gauge(*m.group(1).split("|")), src)
    src = src.replace("@@typesample@@", typesample())
    src = re.sub(r"@@search:([^@]+)@@", lambda m: search(*(m.group(1).split("|") + [""] * 5)[:5], board=board), src)
    for k, v in d.items(): src = src.replace(f"@@{k}@@", v)
    # live-only and board-only blocks
    if board:
        src = re.sub(r"<!--live-->.*?<!--/live-->", "", src, flags=re.S)
        src = src.replace("<!--board-->", "").replace("<!--/board-->", "")
    else:
        src = re.sub(r"<!--board-->.*?<!--/board-->", "", src, flags=re.S)
        src = src.replace("<!--live-->", "").replace("<!--/live-->", "")
    return src

# Fonts are vendored under site/assets/fonts by site/tools/fetch_fonts.py and declared with
# @font-face in site/assets/uh/60-content.css, so no page asks a font host for anything.
FONTS = ""

def board(pid, title, body, h, css_url):
    props = {"dark": {"editor": "boolean", "default": True, "section": "Theme"},
             "accent": {"editor": "color", "default": "#FFB300", "options": ["#FFB300", "#FF3D00", "#39FF88", "#00E5FF"], "section": "Theme"},
             "motion": {"editor": "boolean", "default": True, "section": "Theme"},
             "density": {"editor": "enum", "default": "comfortable", "options": ["comfortable", "compact"], "section": "Layout"},
             "$preview": {"width": 1440, "height": h}}
    return f'''<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>{title}</title>
<script src="./support.js"></script>
<link rel="stylesheet" href="{css_url}">
{"".join(f'<link rel="stylesheet" href="{css_url.rsplit("/", 1)[0]}/{m}">' for m in modules("css"))}
</head>
<body>
<x-dc>
<helmet>
{FONTS.replace('">', '"/>')}
<style>
body{{margin:0}}
a{{color:#FFB300}}a:hover{{filter:brightness(1.15)}}
.dcroot{{position:relative;min-height:100%;overflow:hidden;isolation:isolate}}
.dcroot .fx{{position:absolute}}
.dcroot .top{{position:relative}}
</style>
</helmet>
<div class="dcroot {{{{themeClass}}}}" style="--acc:{{{{accent}}}};background:var(--bg);color:var(--on);font-family:var(--sans)">
{FX}
{top_html(pid, True) if pid != "tools" else ""}
<main>
{body}
</main>
{foot_html(True) if pid != "tools" else ""}
</div>
</x-dc>
<script type="text/x-dc" data-dc-script data-props='{json.dumps(props)}'>
class Component extends DCLogic {{
  renderVals() {{
    const dark = this.props.dark ?? true;
    const motion = this.props.motion ?? true;
    const compact = (this.props.density ?? 'comfortable') === 'compact';
    return {{ accent: this.props.accent ?? '#FFB300', themeClass: (dark ? '' : 'light ') + (motion ? '' : 'still ') + (compact ? 'compact' : '') }};
  }}
}}
</script>
</body>
</html>
'''

def asset_ver(name):
    """Short content hash, so a changed stylesheet or script is never served from an old cache."""
    import hashlib
    return hashlib.sha256((SITE / "assets" / name).read_bytes()).hexdigest()[:10]

def modules(ext):
    """Feature modules in site/assets/uh/, loaded after site.js / site.css in name order."""
    return sorted(p.relative_to(SITE / "assets").as_posix() for p in (SITE / "assets" / "uh").glob(f"*.{ext}"))

def module_tags():
    css = "".join(f'<link rel="stylesheet" href="assets/{m}?v={asset_ver(m)}">' for m in modules("css"))
    js = "".join(f'<script src="assets/{m}?v={asset_ver(m)}" defer></script>' for m in modules("js"))
    return css, js

def live(pid, title, body, desc):
    full = title if pid == "home" else f"{title} | Material aws-nuke"
    return f'''<!doctype html>
<html lang="en" data-v="{asset_ver('site.js')}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{full}</title>
<meta name="description" content="{desc}">
<meta property="og:title" content="{full}">
<meta property="og:description" content="{desc}">
<meta property="og:type" content="website">
<meta property="og:site_name" content="Material aws-nuke">
<meta property="og:url" content="https://ding-ding-projects.github.io/material-aws-nuke/{'' if pid == 'home' else ([p[2] for p in PAGES if p[0] == pid][0] or '')}">
<meta property="og:image" content="https://ding-ding-projects.github.io/material-aws-nuke/assets/og.png?v={asset_ver('og.png')}">
<meta property="og:image:type" content="image/png">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="Material aws-nuke control room: the atom logo on an amber key, the product name, and lamps for dry run by default, every resource type, and Windows, macOS and Linux.">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:title" content="{full}">
<meta name="twitter:description" content="{desc}">
<meta name="twitter:image" content="https://ding-ding-projects.github.io/material-aws-nuke/assets/og.png?v={asset_ver('og.png')}">
<meta name="twitter:image:alt" content="Material aws-nuke control room: the atom logo on an amber key and the product name.">
<meta name="theme-color" content="#07060B">
{"".join(f'<link rel="preload" href="assets/fonts/{fp.name}" as="font" type="font/woff2" crossorigin>' for fp in sorted((SITE / "assets" / "fonts").glob("*.woff2")) if re.match(r"(inter|space-grotesk)-latin-[0-9a-f]{8}[.]woff2$", fp.name))}
<link rel="icon" href="assets/icon.svg" type="image/svg+xml">
{FONTS}
<link rel="stylesheet" href="assets/site.css?v={asset_ver('site.css')}">{module_tags()[0]}
<script>try{{const s=JSON.parse(localStorage.getItem('man-site')||'{{}}');const r=document.documentElement;if(s.theme==='light')r.classList.add('light');if(s.motion===false)r.classList.add('still');if(s.density==='compact')r.classList.add('compact');if(s.accent)r.style.setProperty('--acc',s.accent)}}catch(e){{}}</script>
<script src="assets/site.js?v={asset_ver('site.js')}" defer></script>{module_tags()[1]}
</head>
<body data-page="{pid}">
<a class="skip" href="#main">Skip to content</a>
{FX}
{top_html(pid, False)}
<main id="main">
{body}
</main>
{foot_html(False)}
</body>
</html>
'''

DESC = "A desktop app and web control room for aws-nuke: guided AWS sign-in, safe dry runs by default, confirmation games that match the damage, and a live view of every deletion."

def main():
    css_url = "assets/site.css"
    if "--css-url" in sys.argv: css_url = sys.argv[sys.argv.index("--css-url") + 1]
    d = data()
    DESIGN.mkdir(parents=True, exist_ok=True)
    boards, order, pages_seen, x_by_page = {}, [], [], {}
    for pid, title, f, b, label, cpage, h in PAGES:
        src_file = SITE / "src" / f"{pid}.html"
        if not src_file.exists(): continue
        src = src_file.read_text()
        if f:
            (SITE / f).write_text(live(pid, title, fill(src, False, d), DESC))
        (DESIGN / b).write_text(board(pid, title, fill(src, True, d), h, css_url))
        pg = re.sub(r"[^a-z0-9]+", "-", cpage.lower()).strip("-")
        if pg not in pages_seen: pages_seen.append(pg)
        x = x_by_page.get(pg, 0); x_by_page[pg] = x + 1440 + 80
        boards[b] = {"x": x, "y": 0, "w": 1440, "h": h, "page": pg, "title": title if pid != "home" else "Home", "expand": "fill"}
        order.append(b)
    names = {re.sub(r"[^a-z0-9]+", "-", p[5].lower()).strip("-"): p[5] for p in PAGES}
    canvas_path = DESIGN / "canvas.json"
    created = json.loads(canvas_path.read_text()).get("createdOnFiles") if canvas_path.exists() else {"v": 1, "at": datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")}
    canvas = {"v": 3, "createdOnFiles": created, "title": "Material aws-nuke: website boards",
              "launch": {"view": "canvas", "page": "home"},
              "pages": [{"id": p, "name": names[p]} for p in pages_seen],
              "boards": boards, "order": order, "notes": {}, "designSystems": []}
    canvas_path.write_text(json.dumps(canvas, indent=1) + "\n")
    # Data the live pages load: resource types, and the index for the search palette.
    (SITE / "assets" / "data").mkdir(parents=True, exist_ok=True)
    meta = json.loads((ROOT / "desktop/data/resource-meta.json").read_text())
    (SITE / "assets/data/types.json").write_text(json.dumps({"types": meta["types"], "services": meta["services"]}, separators=(",", ":")))
    index = []
    for pid, title, f, b, label, _p, _h in PAGES:
        if label: index.append({"g": "Pages", "t": label, "u": f})
    for src_name, page in (("features", "features.html"), ("safety", "safety.html")):
        txt = (SITE / "src" / f"{src_name}.html").read_text()
        for t in re.findall(r"<h3[^>]*>([^<@]+)</h3>", txt):
            index.append({"g": "Features" if src_name == "features" else "Safety", "t": t.strip(), "u": page})
    for u, t, g in re.findall(r'<a class="res" href="([^"]+)">([^<]+)<small>([^<]+)</small>', (SITE / "src/docs.html").read_text()):
        index.append({"g": "Docs", "t": t.strip(), "u": u, "s": g})
    (SITE / "assets/data/search.json").write_text(json.dumps(index, separators=(",", ":")))
    nf = SITE / "404.html"
    if nf.exists():
        nf.write_text(nf.read_text().replace('<meta charset="utf-8">', '<meta charset="utf-8">\n<base href="/material-aws-nuke/">', 1))
    print("built", len(order), "pages", d)

if __name__ == "__main__":
    main()
