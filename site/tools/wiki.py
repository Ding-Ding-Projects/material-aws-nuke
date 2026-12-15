#!/usr/bin/env python3
"""Turn the MkDocs docs folder into GitHub wiki pages.

Usage: python3 site/tools/wiki.py <docs dir> <mkdocs.yml> <output dir>

The docs folder stays the single source. This script writes one wiki page per
docs page, named after its title in the mkdocs.yml page tree, and rewrites what
the wiki cannot show:

- links between docs pages point at wiki page names;
- MkDocs notes (!!! note "Title") become quoted blocks with a bold label;
- the home page, the sidebar and the footer are generated.

It also writes .docs-sync-manifest, the list of pages it made, so the sync job
removes only pages it made earlier and never a page someone wrote by hand.
"""

import os
import re
import sys

SITE = "https://ding-ding-projects.github.io/material-aws-nuke/"
REPO = "https://github.com/Ding-Ding-Projects/material-aws-nuke"


def read_nav(mkdocs_yml):
    """Return [(section, title, path)] from the nav block, in order."""
    entries = []
    section = ""
    in_nav = False
    with open(mkdocs_yml, encoding="utf-8") as f:
        for line in f:
            if line.startswith("nav:"):
                in_nav = True
                continue
            if not in_nav:
                continue
            if line.strip() and not line.startswith(" ") and not line.startswith("-"):
                break
            m = re.match(r"^(\s*)-\s+(.+?):\s*(\S+\.md)?\s*$", line)
            if not m:
                continue
            title, path = m.group(2).strip().strip("'\""), m.group(3)
            if path:
                entries.append((section, title, path))
            else:
                section = title
    return entries


def page_name(text):
    name = re.sub(r"[\\/:*?\"<>|#%&]", "", text)
    name = re.sub(r"[\s-]+", "-", name.strip())
    return name or "Page"


def build_names(entries, docs_dir):
    titles = {}
    for section, title, _ in entries:
        titles[title] = titles.get(title, 0) + 1
    names = {}
    used = set()
    for section, title, path in entries:
        if path == "index.md":
            name = "Home"
        elif section in ("Getting Started", "Resources") and titles[title] == 1:
            name = page_name(title)
        elif title.lower().startswith(section.lower()):
            name = page_name(title)
        else:
            name = page_name(f"{section} {title}")
        base, n = name, 2
        while name.lower() in used:
            name = f"{base}-{n}"
            n += 1
        used.add(name.lower())
        names[path] = name
    # Pages that exist on disk but are not in the page tree still get a page.
    for root, _, files in os.walk(docs_dir):
        for fn in sorted(files):
            if not fn.endswith(".md"):
                continue
            rel = os.path.relpath(os.path.join(root, fn), docs_dir).replace(os.sep, "/")
            if rel in names:
                continue
            name = page_name(rel[:-3].replace("/", " ").replace("-", " ").title())
            base, n = name, 2
            while name.lower() in used:
                name = f"{base}-{n}"
                n += 1
            used.add(name.lower())
            names[rel] = name
    return names


LINK = re.compile(r"(!?)\[([^\]]*)\]\(([^)\s]+)(\s+\"[^\"]*\")?\)")


def rewrite_links(text, rel, names):
    here = os.path.dirname(rel)

    def fix(m):
        bang, label, target, title = m.group(1), m.group(2), m.group(3), m.group(4) or ""
        if re.match(r"^[a-z]+:", target) or target.startswith("#"):
            return m.group(0)
        path, _, anchor = target.partition("#")
        full = os.path.normpath(os.path.join(here, path)).replace(os.sep, "/")
        if full.endswith("/"):
            full += "index.md"
        if full in names and not bang:
            return f"[{label}]({names[full]}{'#' + anchor if anchor else ''}{title})"
        # Anything else (pictures, files) is served by the docs website.
        web = full[:-3] + "/" if full.endswith(".md") else full
        if web == "index/":
            web = ""
        return f"{bang}[{label}]({SITE}docs/{web}{'#' + anchor if anchor else ''}{title})"

    out, fence = [], False
    for line in text.split("\n"):
        if line.lstrip().startswith(("```", "~~~")):
            fence = not fence
        out.append(line if fence else LINK.sub(fix, line))
    return "\n".join(out)


NOTE = re.compile(r'^(\s*)(!!!|\?\?\?\+?)\s+(\w+)(?:\s+(?:-\s+)?"?([^"]*?)"?)?\s*$')


def convert_notes(text):
    """Turn MkDocs notes into quoted blocks the wiki can show."""
    lines = text.split("\n")
    out, i = [], 0
    while i < len(lines):
        m = NOTE.match(lines[i])
        if not m:
            out.append(lines[i])
            i += 1
            continue
        indent, kind, title = m.group(1), m.group(3), m.group(4)
        label = kind.capitalize() + (f": {title}" if title else "")
        out.append(f"{indent}> **{label}**")
        out.append(f"{indent}>")
        i += 1
        body_indent = indent + "    "
        while i < len(lines) and (lines[i].startswith(body_indent) or not lines[i].strip()):
            if not lines[i].strip():
                # A blank line ends the note unless the note goes on after it.
                j = i + 1
                while j < len(lines) and not lines[j].strip():
                    j += 1
                if j >= len(lines) or not lines[j].startswith(body_indent):
                    break
                out.append(f"{indent}>")
            else:
                out.append(f"{indent}> {lines[i][len(body_indent):]}")
            i += 1
    return "\n".join(out)


def strip_front_matter(text):
    if text.startswith("---\n"):
        end = text.find("\n---\n", 4)
        if end != -1:
            return text[end + 5:]
    return text


def main():
    docs_dir, mkdocs_yml, out_dir = sys.argv[1:4]
    entries = read_nav(mkdocs_yml)
    names = build_names(entries, docs_dir)
    os.makedirs(out_dir, exist_ok=True)
    made = []

    for rel, name in names.items():
        with open(os.path.join(docs_dir, rel), encoding="utf-8") as f:
            text = strip_front_matter(f.read())
        text = convert_notes(text)
        text = rewrite_links(text, rel, names)
        if rel == "resources/overview.md":
            listed = [(t, p) for s, t, p in entries if p.startswith("resources/") and p != rel]
            text += f"\n\n## Every resource type ({len(listed)})\n\n"
            text += "\n".join(f"- [{t}]({names[p]})" for t, p in listed) + "\n"
        fn = name + ".md"
        with open(os.path.join(out_dir, fn), "w", encoding="utf-8") as f:
            f.write(text.rstrip() + "\n")
        made.append(fn)

    sidebar = [f"**[material-aws-nuke]({SITE})**", ""]
    section = None
    for s, t, p in entries:
        if s == "Resources" and p != "resources/overview.md":
            continue
        if s != section:
            sidebar += ["", f"**{s}**", ""]
            section = s
        label = "All resource types" if p == "resources/overview.md" else t
        sidebar.append(f"- [{label}]({names[p]})")
    with open(os.path.join(out_dir, "_Sidebar.md"), "w", encoding="utf-8") as f:
        f.write("\n".join(sidebar).strip() + "\n")
    made.append("_Sidebar.md")

    footer = (
        f"This wiki is copied from the [docs folder]({REPO}/tree/main/docs) every time it changes on main. "
        f"Edit the docs there, not here. The same pages are on the [website]({SITE}docs/).\n"
    )
    with open(os.path.join(out_dir, "_Footer.md"), "w", encoding="utf-8") as f:
        f.write(footer)
    made.append("_Footer.md")

    with open(os.path.join(out_dir, ".docs-sync-manifest"), "w", encoding="utf-8") as f:
        f.write("\n".join(sorted(made)) + "\n")
    print(f"wrote {len(made)} wiki pages to {out_dir}")


if __name__ == "__main__":
    main()
