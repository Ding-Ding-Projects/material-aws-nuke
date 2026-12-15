#!/usr/bin/env python3
"""Vendor the website fonts (Inter, JetBrains Mono, Space Grotesk) completely and locally.

Fetches the exact Google Fonts stylesheet the design asks for, with a modern browser
User-Agent so it answers with WOFF2, downloads EVERY file that stylesheet names (one per
family, weight and unicode-range subset), and writes:

  site/assets/fonts/<family>-<subset>-<hash>.woff2   the font files
  site/assets/fonts/OFL-<family>.txt                 each family's SIL Open Font Licence
  site/assets/fonts/manifest.json                    file, source URL, size and SHA-256 of each
  site/assets/uh/60-content.css                      the @font-face block between the markers
                                                     /* fonts:begin */ and /* fonts:end */

font-weight and unicode-range are copied exactly as Google declared them; only src changes.
A weight range (for example "100 900") is only kept when the file has an fvar table, so the
browser never fakes a weight the file does not carry. Any failed download stops the script
with the URL and the HTTP status, so a half-downloaded set is never written.

Run:   python3 site/tools/fetch_fonts.py          (downloads, needs the internet and curl)
Check: python3 site/tools/fetch_fonts.py --check  (offline: digests, fvar and the CSS block)
"""
import hashlib, json, pathlib, re, struct, subprocess, sys, tempfile

ROOT = pathlib.Path(__file__).resolve().parents[2]
FONTS = ROOT / "site" / "assets" / "fonts"
CSS = ROOT / "site" / "assets" / "uh" / "60-content.css"
# The exact request the design used before vendoring (site/tools/build.py FONTS, Google Fonts css2).
SOURCE = ("https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800"
          "&family=JetBrains+Mono:wght@500;700;800&family=Space+Grotesk:wght@600;700&display=swap")
UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
LICENCES = {  # family -> licence text in the google/fonts repository
    "Inter": "https://raw.githubusercontent.com/google/fonts/main/ofl/inter/OFL.txt",
    "JetBrains Mono": "https://raw.githubusercontent.com/google/fonts/main/ofl/jetbrainsmono/OFL.txt",
    "Space Grotesk": "https://raw.githubusercontent.com/google/fonts/main/ofl/spacegrotesk/OFL.txt",
}
BEGIN, END = "/* fonts:begin */", "/* fonts:end */"

# WOFF2 known table tags, by index (WOFF2 specification, section 5.1).
KNOWN = ("cmap head hhea hmtx maxp name OS/2 post cvt  fpgm glyf loca prep CFF  VORG EBDT EBLC gasp hdmx kern "
         "LTSH PCLT VDMX vhea vmtx BASE GDEF GPOS GSUB EBSC JSTF MATH CBDT CBLC COLR CPAL SVG  sbix acnt avar "
         "bdat bloc bsln cvar fdsc feat fmtx fvar gvar hsty just lcar mort morx opbd prop trak Zapf Silf Glat "
         "Gloc Feat Sill")
KNOWN = [KNOWN[i:i + 4] for i in range(0, len(KNOWN), 5)]


def fail(msg):
    print(f"fetch_fonts: {msg}", file=sys.stderr)
    sys.exit(1)


def fetch(url, binary=False):
    """curl with the browser User-Agent; stops loudly on any non-200 answer."""
    with tempfile.NamedTemporaryFile(delete=False) as tmp:
        out = tmp.name
    r = subprocess.run(["curl", "-sS", "-L", "-A", UA, "-o", out, "-w", "%{http_code}", url], capture_output=True, text=True)
    status = r.stdout.strip()
    data = pathlib.Path(out).read_bytes()
    pathlib.Path(out).unlink(missing_ok=True)
    if r.returncode != 0 or status != "200" or not data:
        fail(f"download failed: {url} (HTTP {status or 'none'}) {r.stderr.strip()}")
    return data if binary else data.decode("utf-8")


def woff2_tables(data):
    """Table tags in a WOFF2 file, read from its table directory."""
    if data[:4] != b"wOF2":
        raise ValueError("not a WOFF2 file")
    num = struct.unpack(">H", data[12:14])[0]
    pos, tags = 48, []

    def base128(p):
        val = 0
        for i in range(5):
            b = data[p + i]
            val = (val << 7) | (b & 0x7F)
            if not b & 0x80:
                return val, p + i + 1
        raise ValueError("bad UIntBase128")

    for _ in range(num):
        flags = data[pos]; pos += 1
        if flags & 0x3F == 0x3F:
            tag = data[pos:pos + 4].decode("latin-1"); pos += 4
        else:
            tag = KNOWN[flags & 0x3F]
        _orig, pos = base128(pos)
        version = flags >> 6
        transformed = (version == 0) if tag in ("glyf", "loca") else (version != 0)
        if transformed:
            _tl, pos = base128(pos)
        tags.append(tag.strip())
    return tags


def parse_css(css):
    """Each @font-face block with the subset comment Google puts above it."""
    out = []
    for m in re.finditer(r"/\*\s*([\w-]+)\s*\*/\s*@font-face\s*\{([^}]*)\}", css):
        subset, body = m.group(1), m.group(2)
        prop = lambda k: (re.search(rf"{k}:\s*([^;]+);", body) or [None, None])[1]
        url = re.search(r"url\(([^)]+)\)", body)
        if not url:
            fail(f"a @font-face block has no url: {body.strip()[:80]}")
        out.append({"subset": subset, "family": prop("font-family").strip("'\""), "style": prop("font-style"),
                     "weight": prop("font-weight"), "range": prop("unicode-range"), "display": prop("font-display") or "swap",
                     "url": url.group(1).strip("'\"")})
    if not out:
        fail("the stylesheet had no @font-face blocks (was the User-Agent refused?)")
    return out


def slug(s):
    return re.sub(r"[^a-z0-9]+", "-", s.lower()).strip("-")


def face_css(blocks, files):
    rows = [BEGIN, "/* Vendored fonts, written by site/tools/fetch_fonts.py. Do not edit by hand. */"]
    for b in blocks:
        rows.append(
            f"@font-face{{font-family:'{b['family']}';font-style:{b['style']};font-weight:{b['weight']};"
            f"font-display:{b['display']};src:url(../fonts/{files[b['url']]}) format('woff2');unicode-range:{b['range']}}}")
    rows.append(END)
    return "\n".join(rows)


def write_css_block(block):
    text = CSS.read_text() if CSS.exists() else ""
    if BEGIN in text and END in text:
        text = text[:text.index(BEGIN)] + block + text[text.index(END) + len(END):]
    else:
        text = block + "\n" + text
    CSS.write_text(text)


def check():
    man_path = FONTS / "manifest.json"
    if not man_path.exists():
        fail("site/assets/fonts/manifest.json is missing; run this script without --check first")
    man = json.loads(man_path.read_text())
    css = CSS.read_text() if CSS.exists() else ""
    if BEGIN not in css:
        fail("60-content.css has no vendored @font-face block")
    for f in man["files"]:
        p = FONTS / f["file"]
        if not p.exists():
            fail(f"missing font file {f['file']}")
        digest = hashlib.sha256(p.read_bytes()).hexdigest()
        if digest != f["sha256"]:
            fail(f"{f['file']} does not match its manifest digest")
        if f"url(../fonts/{f['file']})" not in css:
            fail(f"{f['file']} is not used by any @font-face rule")
        has_fvar = "fvar" in woff2_tables(p.read_bytes())
        if has_fvar != f["fvar"]:
            fail(f"{f['file']}: manifest says fvar={f['fvar']} but the file says {has_fvar}")
    for w in re.findall(r"font-weight:([^;]+);[^}]*url\(\.\./fonts/([^)]+)\)", css):
        weight, file = w
        entry = next((x for x in man["files"] if x["file"] == file), None)
        if " " in weight.strip() and not (entry and entry["fvar"]):
            fail(f"{file} is declared with a weight range but has no fvar table")
    for fam in man["licences"]:
        if not (FONTS / fam).exists():
            fail(f"licence file {fam} is missing")
    print(f"fonts ok: {len(man['files'])} files, {len(man['faces'])} @font-face rules, digests match")


def main():
    if "--check" in sys.argv:
        return check()
    css = fetch(SOURCE)
    blocks = parse_css(css)
    FONTS.mkdir(parents=True, exist_ok=True)
    files, entries = {}, []
    for b in blocks:
        if b["url"] in files:
            continue
        data = fetch(b["url"], binary=True)
        tables = woff2_tables(data)
        digest = hashlib.sha256(data).hexdigest()
        name = f"{slug(b['family'])}-{b['subset']}-{digest[:8]}.woff2"
        files[b["url"]] = name
        entries.append({"file": name, "family": b["family"], "subset": b["subset"], "url": b["url"],
                        "bytes": len(data), "sha256": digest, "fvar": "fvar" in tables, "_data": data})
    for b in blocks:  # never declare an axis the binary does not have
        e = next(x for x in entries if x["file"] == files[b["url"]])
        if " " in b["weight"].strip() and not e["fvar"]:
            fail(f"{b['url']} is declared as weight {b['weight']} but has no fvar table; download the variable version")
    # Every download succeeded: only now replace what is on disk.
    for old in FONTS.glob("*.woff2"):
        old.unlink()
    for e in entries:
        (FONTS / e["file"]).write_bytes(e.pop("_data"))
    lic = []
    for fam, url in LICENCES.items():
        name = f"OFL-{slug(fam)}.txt"
        (FONTS / name).write_text(fetch(url))
        lic.append(name)
    manifest = {"source": SOURCE, "userAgent": UA, "files": entries, "licences": lic,
                "faces": [{"family": b["family"], "weight": b["weight"], "style": b["style"], "subset": b["subset"],
                           "unicodeRange": b["range"], "file": files[b["url"]]} for b in blocks]}
    (FONTS / "manifest.json").write_text(json.dumps(manifest, indent=1) + "\n")
    write_css_block(face_css(blocks, files))
    print(f"vendored {len(entries)} files for {len(blocks)} @font-face rules from {len(LICENCES)} families")
    check()


if __name__ == "__main__":
    main()
