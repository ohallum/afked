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

# Per-game share cards (SEO tracker #13), 1200x630: "<game>" plus what
# AFKed covers. Only missing cards are drawn, so reruns don't churn files.
def game_cards():
    import json
    lst = os.path.join(img, "og", "games.json")
    if not os.path.exists(lst):
        return 0
    n = 0
    for g in json.load(open(lst)):
        out = os.path.join(img, "og", g["Slug"] + ".png")
        if os.path.exists(out):
            continue
        c = Image.new("RGB", (1200, 630), BG)
        d = ImageDraw.Draw(c)
        for gx in range(0, 1200, 48):
            d.line([(gx, 0), (gx, 630)], fill=(20, 18, 32))
        for gy in range(0, 630, 48):
            d.line([(0, gy), (1200, gy)], fill=(20, 18, 32))
        wordmark(d, 64, 64, 56)
        name, size = g["Name"], 84
        f = font("Bold", size)
        while d.textlength(name, font=f) > 1072 and size > 40:
            size -= 4
            f = font("Bold", size)
        # wrap to two lines when still too long
        lines = [name]
        if d.textlength(name, font=f) > 1072:
            words, lines, cur = name.split(), [], ""
            for w in words:
                t = (cur + " " + w).strip()
                if d.textlength(t, font=f) > 1072 and cur:
                    lines.append(cur); cur = w
                else:
                    cur = t
            lines.append(cur)
            lines = lines[:2]
        y = 250 - (len(lines) - 1) * size // 2
        for ln in lines:
            d.text((64, y), ln, font=f, fill=TXT)
            y += int(size * 1.15)
        d.text((64, y + 24), "Patch notes, updates, meta and events", font=font("Medium", 34), fill=MUT)
        d.text((64, 540), "Free for Windows  ·  afked.ai", font=font("SemiBold", 28), fill=ACC)
        d.rectangle([0, 622, 1200, 630], fill=(105, 68, 204))
        c.save(out, optimize=True)
        n += 1
    return n

print("game cards:", game_cards())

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
# Repositioning (marketing R1, 2026-12-28): the new headline and line.
d.text((64, 200), "Less catching up.", font=f1, fill=TXT)
d.text((64, 276), "More gaming.", font=f1, fill=ACC)
d.text((64, 384), "Life nerfed your game time.", font=f2, fill=MUT)
d.text((64, 424), "We buffed it.", font=f2, fill=MUT)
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
