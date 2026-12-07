#!/usr/bin/env python3
"""Downloads official publisher logos listed in site/marketing/brand.json
(CI only), resizes them (max 640x240, aspect kept; no other change) and
writes site/public/brand/<file> plus site/public/brand/index.json with the
source and rights of each file. Usage: brand-assets.py <repo-root>"""
import io, json, os, sys, urllib.request, zipfile
from PIL import Image

root = sys.argv[1] if len(sys.argv) > 1 else "."
cfg = json.load(open(os.path.join(root, "site/marketing/brand.json")))
out = os.path.join(root, "site/public/brand")
os.makedirs(out, exist_ok=True)
index = {}
for a in cfg["assets"]:
    img = None
    for url in a["urls"]:
        try:
            req = urllib.request.Request(url, headers={"User-Agent": "AFKed-brand-assets (+https://afked.ai)"})
            data = urllib.request.urlopen(req, timeout=60).read()
            if url.split("?")[0].endswith(".zip"):
                z = zipfile.ZipFile(io.BytesIO(data))
                pngs = [n for n in z.namelist() if n.lower().endswith(".png") and not n.startswith("__MACOSX")]
                # the overlay is dark: take the variant named in "pick"
                # (e.g. Logotype/..._White), else the largest file
                pick = a.get("pick", "").lower()
                pngs.sort(key=lambda n: (pick not in n.lower(), -z.getinfo(n).file_size))
                print(a["file"], "zip contains", pngs)
                if pick and pick not in pngs[0].lower():
                    raise ValueError("no file matching pick " + pick)
                data = z.read(pngs[0])
            img = Image.open(io.BytesIO(data)).convert("RGBA")
            print(a["file"], "from", url.split("?")[0], img.size)
            break
        except Exception as e:
            print(a["file"], "failed", url.split("?")[0], e)
    if img is None:
        continue
    bbox = img.getbbox()  # trim empty transparent margins only
    if bbox:
        img = img.crop(bbox)
    img.thumbnail((640, 240), Image.LANCZOS)
    img.save(os.path.join(out, a["file"]), optimize=True)
    index[a["game"]] = {"file": "/brand/" + a["file"], "source": a["source"], "rights": a["rights"], "size": list(img.size)}
json.dump(index, open(os.path.join(out, "index.json"), "w"), indent=1)
print("wrote", len(index), "logos")
