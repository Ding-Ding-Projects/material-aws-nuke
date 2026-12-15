#!/usr/bin/env python3
"""Draw the link preview picture (Open Graph image) for the website.

Writes site/assets/og.png, 1200 x 630: the control room look (dark glass, amber glow,
hazard stripes, the atom logo on its lit key, the product name and what it does).
Uses Pillow and the vendored fonts in site/assets/fonts (run fetch_fonts.py first).

  python3 site/tools/make_og.py              write site/assets/og.png
  python3 site/tools/make_og.py --root       also write social-preview.png at the repository
                                             root (the copy GitHub's social preview setting
                                             takes) and check both copies are byte-identical
"""
import json, math, pathlib, sys
from PIL import Image, ImageDraw, ImageFilter, ImageFont

ROOT = pathlib.Path(__file__).resolve().parents[2]
SITE = ROOT / "site"
FONTS = SITE / "assets" / "fonts"
W, H, S = 1200, 630, 2  # drawn at 2x, then scaled down for smooth edges

BG = (7, 6, 11)
AMBER = (255, 179, 0)
TOX = (57, 255, 136)
CYAN = (0, 229, 255)
ON = (230, 224, 233)
ONV = (202, 196, 208)


def font(family, size, weight):
    path = sorted(FONTS.glob(f"{family}-latin-*.woff2"))
    path = [p for p in path if "-latin-ext-" not in p.name]
    if not path:
        sys.exit(f"make_og: no vendored {family} font; run site/tools/fetch_fonts.py first")
    f = ImageFont.truetype(str(path[0]), size * S)
    try:
        f.set_variation_by_axes([weight])
    except OSError:
        pass
    return f


def glow(base, box, color, radius, alpha):
    layer = Image.new("RGBA", base.size, (0, 0, 0, 0))
    ImageDraw.Draw(layer).ellipse(box, fill=color + (alpha,))
    base.alpha_composite(layer.filter(ImageFilter.GaussianBlur(radius)))


def atom(d, cx, cy, r, color, width):
    d.ellipse((cx - r * .2, cy - r * .2, cx + r * .2, cy + r * .2), outline=color, width=width)
    for ang in (0, 60, 120):
        pts = []
        for i in range(181):
            t = math.radians(i * 2)
            x, y = r * math.cos(t), r * .4 * math.sin(t)
            a = math.radians(ang)
            pts.append((cx + x * math.cos(a) - y * math.sin(a), cy + x * math.sin(a) + y * math.cos(a)))
        d.line(pts, fill=color, width=width, joint="curve")


def types_count():
    try:
        return len(json.loads((ROOT / "desktop/data/resource-meta.json").read_text())["types"])
    except (OSError, ValueError, KeyError):
        return None


def draw():
    img = Image.new("RGBA", (W * S, H * S), BG + (255,))
    # Glows, like the orbs behind the live pages
    glow(img, (-260 * S, -320 * S, 560 * S, 420 * S), AMBER, 90 * S, 120)
    glow(img, (820 * S, 330 * S, 1500 * S, 980 * S), TOX, 110 * S, 70)
    d = ImageDraw.Draw(img)
    # Grid
    for x in range(0, W, 48):
        d.line(((x * S, 0), (x * S, H * S)), fill=(255, 255, 255, 14), width=S)
    for y in range(0, H, 48):
        d.line(((0, y * S), (W * S, y * S)), fill=(255, 255, 255, 14), width=S)
    # Scan lines
    for y in range(0, H * S, 3 * S):
        d.line(((0, y), (W * S, y)), fill=(255, 255, 255, 6), width=1)
    # Hazard stripes top and bottom
    for band_y in (0, H - 14):
        for x in range(-40, W + 40, 28):
            d.polygon([((x) * S, (band_y + 14) * S), ((x + 14) * S, (band_y + 14) * S), ((x + 28) * S, band_y * S), ((x + 14) * S, band_y * S)], fill=AMBER)
        for x in range(-26, W + 40, 28):
            d.polygon([((x) * S, (band_y + 14) * S), ((x + 14) * S, (band_y + 14) * S), ((x + 28) * S, band_y * S), ((x + 14) * S, band_y * S)], fill=(17, 17, 17))
    # Glass panel
    px0, py0, px1, py1 = 56, 62, W - 56, H - 62
    panel = Image.new("RGBA", img.size, (0, 0, 0, 0))
    pd = ImageDraw.Draw(panel)
    pd.rounded_rectangle((px0 * S, py0 * S, px1 * S, py1 * S), radius=28 * S, fill=(24, 20, 34, 170), outline=(255, 179, 0, 90), width=2 * S)
    img.alpha_composite(panel)
    d = ImageDraw.Draw(img)
    # Corner brackets
    for (cx, cy, sx, sy) in ((px0 + 12, py0 + 12, 1, 1), (px1 - 12, py0 + 12, -1, 1), (px0 + 12, py1 - 12, 1, -1), (px1 - 12, py1 - 12, -1, -1)):
        d.line(((cx * S, cy * S), ((cx + 30 * sx) * S, cy * S)), fill=AMBER, width=3 * S)
        d.line(((cx * S, cy * S), (cx * S, (cy + 30 * sy) * S)), fill=AMBER, width=3 * S)
    # Logo key with glow
    lx, ly, ls = 112, 128, 150
    glow(img, ((lx - 30) * S, (ly - 30) * S, (lx + ls + 30) * S, (ly + ls + 30) * S), AMBER, 34 * S, 150)
    d = ImageDraw.Draw(img)
    d.rounded_rectangle(((lx - 7) * S, (ly - 7) * S, (lx + ls + 7) * S, (ly + ls + 7) * S), radius=44 * S, fill=(0, 0, 0, 200))
    d.rounded_rectangle((lx * S, ly * S, (lx + ls) * S, (ly + ls) * S), radius=38 * S, fill=AMBER)
    d.ellipse(((lx + 18) * S, (ly + 14) * S, (lx + 80) * S, (ly + 60) * S), fill=(255, 236, 190, 70))
    atom(d, (lx + ls / 2) * S, (ly + ls / 2) * S, 60 * S, (26, 18, 0), 7 * S)
    # Title and text
    tx = lx + ls + 48
    d.text((tx * S, 124 * S), "CONTROL ROOM", font=font("jetbrains-mono", 22, 800), fill=AMBER)
    d.text((tx * S, 156 * S), "Material", font=font("space-grotesk", 76, 700), fill=ON)
    d.text((tx * S, 236 * S), "aws-nuke", font=font("space-grotesk", 76, 700), fill=AMBER)
    sub = font("inter", 30, 500)
    d.text((112 * S, 340 * S), "Clean out an AWS account from a control room:", font=sub, fill=ONV)
    d.text((112 * S, 380 * S), "dry runs first, confirmations that match the damage.", font=sub, fill=ONV)
    # Lamps row
    n = types_count()
    chips = [("DRY RUN BY DEFAULT", TOX), (f"{n} RESOURCE TYPES" if n else "EVERY RESOURCE TYPE", AMBER), ("WINDOWS  MACOS  LINUX", CYAN)]
    cx, cy = 112, 470
    cf = font("jetbrains-mono", 19, 800)
    for label, col in chips:
        tw = d.textlength(label, font=cf) / S
        w = tw + 64
        d.rounded_rectangle((cx * S, cy * S, (cx + w) * S, (cy + 52) * S), radius=12 * S, fill=(5, 4, 10, 235), outline=col + (120,), width=2 * S)
        glow(img, ((cx + 14) * S, (cy + 14) * S, (cx + 38) * S, (cy + 38) * S), col, 8 * S, 220)
        d = ImageDraw.Draw(img)
        d.ellipse(((cx + 18) * S, (cy + 18) * S, (cx + 34) * S, (cy + 34) * S), fill=col)
        d.ellipse(((cx + 21) * S, (cy + 20) * S, (cx + 26) * S, (cy + 25) * S), fill=(255, 255, 255))
        d.text(((cx + 46) * S, (cy + 13) * S), label, font=cf, fill=col)
        cx += w + 16
    # Segmented readout on the right
    sx0, sy0 = 864, 150
    d.rounded_rectangle((sx0 * S, sy0 * S, (sx0 + 220) * S, (sy0 + 100) * S), radius=14 * S, fill=(5, 4, 10, 255), outline=(43, 39, 49), width=3 * S)
    seg = font("jetbrains-mono", 58, 700)
    d.text(((sx0 + 26) * S, (sy0 + 16) * S), "888", font=seg, fill=(42, 37, 48))
    glow(img, ((sx0 + 30) * S, (sy0 + 20) * S, (sx0 + 190) * S, (sy0 + 80) * S), TOX, 14 * S, 60)
    d = ImageDraw.Draw(img)
    d.text(((sx0 + 26) * S, (sy0 + 16) * S), "000" if not n else f"{n % 1000:03d}", font=seg, fill=TOX)
    d.text(((sx0 + 2) * S, (sy0 + 110) * S), "TYPES COVERED", font=font("jetbrains-mono", 16, 800), fill=ONV)
    return img.resize((W, H), Image.LANCZOS).convert("RGB")


def main():
    out = SITE / "assets" / "og.png"
    draw().save(out, "PNG", optimize=True)
    print("wrote", out.relative_to(ROOT))
    if "--root" in sys.argv:
        root_copy = ROOT / "social-preview.png"
        root_copy.write_bytes(out.read_bytes())
        if root_copy.read_bytes() != out.read_bytes():
            sys.exit("make_og: the root copy differs from site/assets/og.png")
        print("wrote", root_copy.relative_to(ROOT), "(byte-identical)")


if __name__ == "__main__":
    main()
