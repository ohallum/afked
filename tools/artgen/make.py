"""Rebuilds AFKed's bundled artwork (ADR 0031) into internal/art.

Needs Python 3 with cairocffi and Pillow (development only; AFKed itself
uses none of this). Run from the repo root:  python3 tools/artgen/make.py
"""
import os, subprocess, sys
from PIL import Image

here = os.path.dirname(os.path.abspath(__file__))
out = os.path.join(here, "out")
os.makedirs(out, exist_ok=True)
env = dict(os.environ, OUT=out)
for s in ("tavern.py", "adventure.py", "cards.py"):
    subprocess.run([sys.executable, os.path.join(here, s)], check=True, env=env)
# Shipped sizes: sharp at 150% Windows scaling, no larger (memory).
sizes = {"tavern-header": 1440, "sidequests-header": 1440, "adventure": 1000, "card-trivia": 520,
         "card-fire": 520, "card-aim": 520, "card-loot": 520, "quest-chest": 300}
dst = os.path.join(here, "..", "..", "internal", "art")
for n, w in sizes.items():
    im = Image.open(os.path.join(out, n + ".jpg"))
    im = im.resize((w, round(im.height * w / im.width)), Image.LANCZOS)
    im.save(os.path.join(dst, n + ".jpg"), "JPEG", quality=80, optimize=True, progressive=True)
print("wrote", len(sizes), "images to internal/art")
