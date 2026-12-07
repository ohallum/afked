#!/usr/bin/env python3
"""Generates AFKed.ai's share image, favicons and WebP copies of the site's
screenshots. Run by scripts/marketing-images.sh and by hand; output is
committed to site/public. Usage: site-graphics.py site/public"""
import glob, os, sys
from PIL import Image, ImageDraw, ImageFont

args = [a for a in sys.argv[1:] if not a.startswith("--")]
webp_only = "--webp-only" in sys.argv
pub = args[0] if args else "site/public"
img = os.path.join(pub, "img")
BG, ACC, TXT, MUT = (10, 10, 16), (167, 139, 250), (245, 245, 250), (185, 185, 204)

def font(weight, size):
    for p in [f"/usr/share/fonts/opentype/inter/Inter-{weight}.otf", f"/usr/share/fonts/opentype/inter/InterDisplay-{weight}.otf",
              "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"]:
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()

def wordmark(d, x, y, size):
    f = font("Bold", size)
    for part, col in (("afk", ACC), ("ed", TXT), (".", ACC)):
        d.text((x, y), part, font=f, fill=col)
        x += d.textlength(part, font=f)

# WebP copies of every screenshot (the exporter serves them when present).
for p in sorted(glob.glob(os.path.join(img, "*.png"))):
    if os.path.basename(p).startswith(("og-", "icon-")):
        continue
    Image.open(p).save(p[:-4] + ".webp", "WEBP", quality=82, method=6)

if webp_only:
    print("webp ok")
    sys.exit(0)

# Share image 1200x630: wordmark, line, a real briefing screenshot.
og = Image.new("RGB", (1200, 630), BG)
d = ImageDraw.Draw(og)
for gx in range(0, 1200, 48):
    d.line([(gx, 0), (gx, 630)], fill=(20, 18, 32))
for gy in range(0, 630, 48):
    d.line([(0, gy), (1200, gy)], fill=(20, 18, 32))
wordmark(d, 64, 64, 64)
f1, f2 = font("Bold", 64), font("Medium", 30)
d.text((64, 200), "You Were AFK.", font=f1, fill=TXT)
d.text((64, 276), "We Weren't.", font=f1, fill=ACC)
d.text((64, 384), "Everything you missed in your game,", font=f2, fill=MUT)
d.text((64, 424), "the moment you launch it.", font=f2, fill=MUT)
d.text((64, 520), "Free for Windows  ·  afked.ai", font=font("SemiBold", 26), fill=ACC)
shot = []
try:
    import json
    shot = [os.path.join(pub, json.load(open(os.path.join(img, "hero.json")))[0]["img"].lstrip("/"))]
except Exception:
    shot = sorted(glob.glob(os.path.join(img, "*-real-briefing.png")))
if shot:
    s = Image.open(shot[0]).convert("RGB")
    w = 400
    s = s.resize((w, int(s.height * w / s.width)), Image.LANCZOS).crop((0, 0, w, min(570, int(s.height * w / s.width))))
    og.paste(s, (1200 - w - 56, 60))
og.save(os.path.join(img, "og-afked.png"), optimize=True)

# Icons.
for size, name in ((180, "icon-180.png"), (192, "icon-192.png"), (512, "icon-512.png")):
    ic = Image.new("RGB", (size, size), BG)
    di = ImageDraw.Draw(ic)
    r = size * 0.16
    di.ellipse([size / 2 - r, size / 2 - r, size / 2 + r, size / 2 + r], fill=ACC)
    ring = size * 0.3
    di.arc([size / 2 - ring, size / 2 - ring, size / 2 + ring, size / 2 + ring], 200, 340, fill=ACC, width=max(2, size // 40))
    ic.save(os.path.join(img, name), optimize=True)
print("ok")
