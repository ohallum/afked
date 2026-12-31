#!/usr/bin/env python3
"""Renders the pinned hero and Adaptive Menus screenshots.

Usage: scripts/pin-shots.py <capture-dir> <out-dir>
Reads scripts/marketing-pins.txt and each game's tabs.txt and
win-tab<i>-<size>.svg from cmd/afked-capture. Writes the PNGs, hero.json
(game names only) and pins.json (which tab each slot got, for the record).
A slot is skipped, never mocked, when its game was not captured.
"""
import json, os, re, subprocess, sys, tempfile

here = os.path.dirname(os.path.abspath(__file__))
SIZE = {"hero": ("440x750", "880x1500+0+0"), "menu": ("760x720", "1520x760+0+0")}
# A window with nothing real in it never goes on the site.
EMPTY = re.compile(r"Nothing to catch up on|Nothing new on |Nothing new here|No meta content|patch notes in AFKed(?:'|’|&#39;|&#x27;|&apos;)s sources yet|Couldn.t check|Checking your sources")
# ...nor a thin one: a window with fewer text lines than this shows one
# item or less (measured on the Dec 30 captures: empty tabs have 12-16).
MIN_TEXT = 20


def pins(path):
    for line in open(path, encoding="utf-8"):
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        kind, cap, slug, name, tabs = [p.strip() for p in line.split("|")]
        yield kind, cap, slug, name, [t.strip() for t in tabs.split(",") if t.strip()]


def tabs_of(capdir):
    try:
        rows = [l.rstrip("\n").split("|", 1) for l in open(os.path.join(capdir, "tabs.txt"), encoding="utf-8") if "|" in l]
    except OSError:
        return []
    return [(int(i), label) for i, label in rows]


def pick(capdir, size, want, used):
    tabs = tabs_of(capdir)
    order = []
    for w in want + ["Discover"]:
        for i, label in tabs:
            if label.lower().startswith(w.lower()) and (i, label) not in order:
                order.append((i, label))
    for i, label in order:
        svg = os.path.join(capdir, f"win-tab{i}-{size}.svg")
        if not os.path.exists(svg):
            continue
        body = open(svg, encoding="utf-8", errors="replace").read()
        if EMPTY.search(body) or body.count("<text") < MIN_TEXT:
            continue
        if label.split(" · ")[0] in used and i != 0:
            continue
        return i, label, svg
    return None


def render(svg, crop, png, tmp):
    subprocess.run([sys.executable, os.path.join(here, "blur-svg-images.py"), svg, os.path.join(tmp, "b.svg")], check=True)
    subprocess.run(["rsvg-convert", "-z", "2", os.path.join(tmp, "b.svg"), "-o", os.path.join(tmp, "p.png")], check=True)
    subprocess.run(["convert", os.path.join(tmp, "p.png"), "-crop", crop, "+repage", png], check=True)


def main():
    cap, out = sys.argv[1], sys.argv[2]
    used = {"hero": set(), "menu": set()}
    hero, record = [], []
    with tempfile.TemporaryDirectory() as tmp:
        for kind, game, slug, name, want in pins(os.path.join(here, "marketing-pins.txt")):
            size, crop = SIZE[kind]
            got = pick(os.path.join(cap, game), size, want, used[kind])
            if not got:
                print(f"{kind} {name}: no usable tab captured; slot keeps its last image")
                continue
            i, label, svg = got
            used[kind].add(label.split(" · ")[0])
            png = f"afked-{slug}-hero.png" if kind == "hero" else f"afked-{slug}-menu.png"
            render(svg, crop, os.path.join(out, png), tmp)
            record.append({"kind": kind, "game": name, "tab": label})
            if kind == "hero":
                hero.append({"name": name, "img": "/img/" + png})
            print(f"{kind} {name}: {label}")
    if hero:
        with open(os.path.join(out, "hero.json"), "w") as f:
            f.write(json.dumps(hero) + "\n")
        # A slot that lost its game this run takes its old picture with it.
        keep = {h["img"].rsplit("/", 1)[1] for h in hero}
        for fn in os.listdir(out):
            if fn.endswith(("-hero.png", "-hero.webp")) and fn.rsplit(".", 1)[0] + ".png" not in keep:
                os.remove(os.path.join(out, fn))
    with open(os.path.join(out, "pins.json"), "w") as f:
        f.write(json.dumps(record, indent=1) + "\n")
    return 0 if hero else 1


if __name__ == "__main__":
    sys.exit(main())
