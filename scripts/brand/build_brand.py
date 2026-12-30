#!/usr/bin/env python3
"""Generate every AFKed brand asset from code (Brand Identity Amendment v1.1).

    python3 -I scripts/brand/build_brand.py          # writes brand/

Lettering is converted to outlined vector paths from Inter Display (SIL Open
Font License 1.1, which permits using outlines in logos), so the SVGs never
depend on an installed font. Build-time tools only: fontTools, rsvg-convert,
ffmpeg. Nothing here ships inside AFKed.exe except the generated icon pixels.
"""
import io
import json
import math
import os
import shutil
import struct
import subprocess
import sys
import tempfile

from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
OUT = os.path.join(ROOT, "brand")
FONT_DIR = "/usr/share/fonts/opentype/inter"

# Approved colours (amendment §3, §11).
C = {
    "afk": "#A78BFA",       # AFK Purple
    "midnight": "#101018",  # Midnight
    "cloud": "#F5F5FA",     # Cloud White
    "action": "#6944CC",    # Action Purple
    "violet": "#8B5CF6",    # Electric Violet
    "graphite": "#20202D",  # Graphite
    "silver": "#B9B9CC",    # Muted Silver
    "shadow": "#343044",    # Shadow
    "green": "#34D399",     # Ready Green
}

_fonts = {}


def font(weight):
    name = {"wordmark": "InterDisplay-ExtraBold.otf", "bold": "InterDisplay-Bold.otf",
            "semibold": "InterDisplay-SemiBold.otf"}[weight]
    if name not in _fonts:
        f = TTFont(os.path.join(FONT_DIR, name))
        _fonts[name] = (f, f.getGlyphSet(), f.getBestCmap(), f["head"].unitsPerEm)
    return _fonts[name]


def text_runs(runs, size, weight, tracking_em=0.0):
    """Lay out [(text, colour)] runs on one baseline at origin.
    Returns ([(path_d, colour)], width, ascent_box(top,bottom))."""
    f, gs, cmap, upm = font(weight)
    s = size / upm
    x = 0.0
    out = []
    top, bottom = 1e9, -1e9
    for text, colour in runs:
        d = []
        for ch in text:
            g = cmap[ord(ch)]
            pen = SVGPathPen(gs)
            gs[g].draw(TransformPen(pen, (s, 0, 0, -s, x, 0)))
            bp = BoundsPen(gs)
            gs[g].draw(TransformPen(bp, (s, 0, 0, -s, x, 0)))
            if bp.bounds:
                top, bottom = min(top, bp.bounds[1]), max(bottom, bp.bounds[3])
            d.append(pen.getCommands())
            x += gs[g].width * s + tracking_em * size
        out.append((" ".join(d), colour))
    x -= tracking_em * size
    return out, x, (top, bottom)


def wordmark(size, colours=("afk", "cloud", "afk")):
    """Two-tone afked.: afk + ed + period (amendment §3). Tight tracking."""
    ca, ce, cp = (C.get(c, c) for c in colours)
    return text_runs([("afk", ca), ("ed", ce), (".", cp)], size, "wordmark", -0.035)


def group(paths, dx, dy):
    return "".join(f'<path transform="translate({dx:.2f} {dy:.2f})" fill="{c}" d="{d}"/>' for d, c in paths)


def svg(w, h, body, bg=None, title="AFKed"):
    rect = f'<rect width="{w}" height="{h}" fill="{bg}"/>' if bg else ""
    return (f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}" '
            f'role="img" aria-label="{title}"><title>{title}</title>{rect}{body}</svg>\n')


def progress_bar(x, y, w, h, colour, fill=1.0, track=None):
    r = h / 2
    t = f'<rect x="{x:.2f}" y="{y:.2f}" width="{w:.2f}" height="{h:.2f}" rx="{r:.2f}" fill="{track}"/>' if track else ""
    fw = max(h, w * fill) if fill > 0 else 0
    f = f'<rect x="{x:.2f}" y="{y:.2f}" width="{fw:.2f}" height="{h:.2f}" rx="{r:.2f}" fill="{colour}"/>' if fill > 0 else ""
    return t + f


def lockup_body(cx, cy, scale=1.0, colours=("afk", "cloud", "afk"), slogan_col="cloud", bar_col="afk",
                bar_fill=1.0, pct=100, show_slogan=True, slogan_alpha=1.0, mark_alpha=1.0, mark_rise=0.0):
    """afked. / Game time is for gaming. / [bar] 100% — vertically stacked, centred (§4)."""
    wm, wmw, (wt, wb) = wordmark(200 * scale, colours)
    sl, slw, (st_, sb) = text_runs([("Game time is for gaming.", C.get(slogan_col, slogan_col))], 62 * scale, "semibold", -0.01)
    bar_w, bar_h = 470 * scale, 22 * scale
    pc, pcw, (pt, pb) = text_runs([(f"{pct}%", C.get(bar_col, bar_col))], 46 * scale, "bold", 0)
    pct_full_w = text_runs([("100%", "#000")], 46 * scale, "bold", 0)[1]
    gap1, gap2, gapb = 44 * scale, 50 * scale, 22 * scale
    h_wm, h_sl, h_bar = wb - wt, sb - st_, max(bar_h, pb - pt)
    total = h_wm + gap1 + h_sl + gap2 + h_bar
    y = cy - total / 2
    body = f'<g opacity="{mark_alpha:.3f}">' + group(wm, cx - wmw / 2, y - wt + mark_rise) + "</g>"
    y += h_wm + gap1
    if show_slogan:
        body += f'<g opacity="{slogan_alpha:.3f}">' + group(sl, cx - slw / 2, y - st_) + "</g>"
    y += h_sl + gap2
    row_w = bar_w + gapb + pct_full_w
    bx = cx - row_w / 2
    bar_y = y + (h_bar - bar_h) / 2
    body += progress_bar(bx, bar_y, bar_w, bar_h, C.get(bar_col, bar_col), bar_fill,
                         track=C["graphite"] if bar_fill < 1 else None)
    body += group(pc, bx + bar_w + gapb, bar_y + bar_h / 2 - (pt + pb) / 2)
    return body


def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w") as f:
        f.write(text)


def png(svg_path, png_path, w=None, h=None):
    os.makedirs(os.path.dirname(png_path), exist_ok=True)
    cmd = ["rsvg-convert", svg_path, "-o", png_path]
    if w:
        cmd += ["-w", str(w)]
    if h:
        cmd += ["-h", str(h)]
    subprocess.run(cmd, check=True)


def ico(png_paths, out):
    """Windows .ico with PNG-compressed entries (Vista+)."""
    blobs = []
    for p in png_paths:
        with open(p, "rb") as f:
            data = f.read()
        w, h = struct.unpack(">II", data[16:24])
        blobs.append((w, h, data))
    hdr = struct.pack("<HHH", 0, 1, len(blobs))
    off = 6 + 16 * len(blobs)
    dirs, imgs = b"", b""
    for w, h, data in blobs:
        dirs += struct.pack("<BBBBHHII", w % 256, h % 256, 0, 0, 1, 32, len(data), off)
        off += len(data)
        imgs += data
    with open(out, "wb") as f:
        f.write(hdr + dirs + imgs)


def icon_svg(concept, size=256):
    """App icon concepts derived from the wordmark (amendment §7: candidates)."""
    r = size * 0.22
    bg = f'<rect width="{size}" height="{size}" rx="{r:.1f}" fill="{C["midnight"]}"/>'
    if concept == "a-dot":  # lowercase a + period, two-tone
        paths, w, (t, b) = text_runs([("a", C["cloud"]), (".", C["afk"])], size * 0.78, "wordmark", -0.02)
        body = group(paths, (size - w) / 2, (size - (b - t)) / 2 - t)
    elif concept == "a-dot-purple":
        paths, w, (t, b) = text_runs([("a", C["afk"]), (".", C["afk"])], size * 0.78, "wordmark", -0.02)
        body = group(paths, (size - w) / 2, (size - (b - t)) / 2 - t)
    elif concept == "bar":  # the signature completed bar with the period
        bw, bh = size * 0.56, size * 0.14
        x = (size - bw - bh * 1.5) / 2
        y = (size - bh) / 2
        body = progress_bar(x, y, bw, bh, C["afk"]) + \
            f'<circle cx="{x + bw + bh * 1.05:.1f}" cy="{y + bh / 2:.1f}" r="{bh * 0.45:.1f}" fill="{C["afk"]}"/>'
    else:  # "afk." stacked word
        paths, w, (t, b) = text_runs([("afk", C["afk"]), (".", C["cloud"])], size * 0.36, "wordmark", -0.03)
        body = group(paths, (size - w) / 2, (size - (b - t)) / 2 - t)
    return svg(size, size, bg + body, title=f"AFKed icon concept ({concept})")


def main():
    if os.path.isdir(OUT):
        for sub in ("logo", "lockup", "device", "icons", "social", "video", "web"):
            shutil.rmtree(os.path.join(OUT, sub), ignore_errors=True)

    # ---- Wordmark variants ------------------------------------------------
    variants = {
        "afked-wordmark-dark": (("afk", "cloud", "afk"), C["midnight"]),
        "afked-wordmark-transparent": (("afk", "cloud", "afk"), None),           # for dark surfaces
        "afked-wordmark-light": (("action", "midnight", "action"), "#FFFFFF"),  # light backgrounds
        "afked-wordmark-light-transparent": (("action", "midnight", "action"), None),
        "afked-wordmark-mono-white": (("cloud", "cloud", "cloud"), None),
        "afked-wordmark-mono-midnight": (("midnight", "midnight", "midnight"), None),
    }
    for name, (cols, bg) in variants.items():
        wm, w, (t, b) = wordmark(200, cols)
        pad = 60
        W, H = math.ceil(w + 2 * pad), math.ceil((b - t) + 2 * pad)
        p = os.path.join(OUT, "logo", name + ".svg")
        write(p, svg(W, H, group(wm, pad, pad - t), bg, "afked."))
        png(p, os.path.join(OUT, "logo", "png", name + "@1x.png"))
        png(p, os.path.join(OUT, "logo", "png", name + "@2x.png"), w=W * 2)

    # ---- Signature lockup ---------------------------------------------------
    for name, bg in (("afked-lockup-dark", C["midnight"]), ("afked-lockup-transparent", None)):
        p = os.path.join(OUT, "lockup", name + ".svg")
        write(p, svg(1200, 720, lockup_body(600, 360), bg, "afked. Game time is for gaming. 100%"))
        png(p, os.path.join(OUT, "lockup", "png", name + ".png"))
        png(p, os.path.join(OUT, "lockup", "png", name + "@2x.png"), w=2400)
    p = os.path.join(OUT, "lockup", "afked-lockup-light.svg")
    write(p, svg(1200, 720, lockup_body(600, 360, colours=("action", "midnight", "action"), slogan_col="midnight",
                                         bar_col="action"), "#FFFFFF", "afked. Game time is for gaming. 100%"))
    png(p, os.path.join(OUT, "lockup", "png", "afked-lockup-light.png"))
    p = os.path.join(OUT, "lockup", "afked-lockup-mono-white.svg")
    write(p, svg(1200, 720, lockup_body(600, 360, colours=("cloud", "cloud", "cloud"), slogan_col="cloud",
                                         bar_col="cloud"), None, "afked. Game time is for gaming. 100%"))
    png(p, os.path.join(OUT, "lockup", "png", "afked-lockup-mono-white.png"))

    # ---- Standalone signature device: completed bar + 100% -----------------
    pc, pcw, (pt, pb) = text_runs([("100%", C["afk"])], 46, "bold")
    W, H = 640, 120
    bar_w, bar_h = 470, 22
    x0 = (W - (bar_w + 22 + pcw)) / 2
    body = progress_bar(x0, (H - bar_h) / 2, bar_w, bar_h, C["afk"]) + group(pc, x0 + bar_w + 22, H / 2 - (pt + pb) / 2)
    for name, bg in (("afked-progress-100-dark", C["midnight"]), ("afked-progress-100-transparent", None)):
        p = os.path.join(OUT, "device", name + ".svg")
        write(p, svg(W, H, body, bg, "Update complete, 100%"))
        png(p, os.path.join(OUT, "device", "png", name + ".png"), w=W * 2)

    # ---- App icon concepts + ICO/favicon -----------------------------------
    sheet = ""
    for i, c in enumerate(("a-dot", "a-dot-purple", "bar", "afk-dot")):
        p = os.path.join(OUT, "icons", "concepts", f"icon-{c}.svg")
        write(p, icon_svg(c))
        png(p, os.path.join(OUT, "icons", "concepts", f"icon-{c}-256.png"), w=256)
        for s in (16, 24, 32):
            png(p, os.path.join(OUT, "icons", "concepts", f"icon-{c}-{s}.png"), w=s)
    working = os.path.join(OUT, "icons", "concepts", "icon-a-dot.svg")  # working candidate (§7)
    sizes = (16, 20, 24, 32, 40, 48, 64, 128, 256)
    pngs = []
    for s in sizes:
        q = os.path.join(OUT, "icons", "app", f"afked-{s}.png")
        png(working, q, w=s)
        pngs.append(q)
    ico(pngs, os.path.join(OUT, "icons", "app", "afked.ico"))
    shutil.copy(working, os.path.join(OUT, "icons", "app", "afked-icon.svg"))
    # Favicon set
    fav = os.path.join(OUT, "web", "favicon")
    os.makedirs(fav, exist_ok=True)
    shutil.copy(working, os.path.join(fav, "favicon.svg"))
    ico([os.path.join(OUT, "icons", "app", f"afked-{s}.png") for s in (16, 32, 48)], os.path.join(fav, "favicon.ico"))
    png(working, os.path.join(fav, "apple-touch-icon.png"), w=180)
    png(working, os.path.join(fav, "icon-192.png"), w=192)
    png(working, os.path.join(fav, "icon-512.png"), w=512)

    # Icon legibility sheet: each concept at 16/24/32/256 px on dark and light
    cells = ""
    for i, c in enumerate(("a-dot", "a-dot-purple", "bar", "afk-dot")):
        y = 40 + i * 300
        lbl, lw, (lt, lb) = text_runs([(c, C["silver"])], 22, "semibold")
        cells += group(lbl, 40, y - lt)
        x = 40
        for s in (16, 24, 32, 256):
            href = os.path.join(OUT, "icons", "concepts", f"icon-{c}-{s if s < 256 else 256}.png")
            cells += f'<image x="{x}" y="{y + 40}" width="{s}" height="{s}" href="{href}"/>'
            x += s + 40
    sheet_p = os.path.join(OUT, "icons", "icon-concepts-sheet.svg")
    write(sheet_p, svg(760, 1240, cells, C["midnight"], "AFKed icon concepts at 16/24/32/256 px"))
    png(sheet_p, os.path.join(OUT, "icons", "icon-concepts-sheet.png"))

    # ---- Social & Open Graph -------------------------------------------------
    def social(name, W, H, scale, extra=""):
        p = os.path.join(OUT, "social", name + ".svg")
        write(p, svg(W, H, lockup_body(W / 2, H / 2, scale) + extra, C["midnight"], "afked. Game time is for gaming. 100%"))
        png(p, os.path.join(OUT, "social", name + ".png"))

    # Profile image: wordmark only, centred (compact placement, §7)
    wm, w, (t, b) = wordmark(150)
    p = os.path.join(OUT, "social", "afked-profile-400.svg")
    write(p, svg(400, 400, group(wm, (400 - w) / 2, (400 - (b - t)) / 2 - t), C["midnight"], "afked."))
    png(p, os.path.join(OUT, "social", "afked-profile-400.png"))
    png(p, os.path.join(OUT, "social", "afked-profile-1080.png"), w=1080)
    social("afked-banner-x-1500x500", 1500, 500, 0.55)
    social("afked-banner-linkedin-1584x396", 1584, 396, 0.44)
    social("afked-banner-youtube-2560x1440", 2560, 1440, 1.25)
    # Open Graph: lockup + hook line + domain
    hook, hw, (ht, hb) = text_runs([("Your games update automatically. Now you do too.", C["silver"])], 34, "semibold")
    dom, dw, (dt, db) = text_runs([("AFKed.ai", C["afk"])], 30, "bold")
    og = lockup_body(600, 270, 0.62) + group(hook, 600 - hw / 2, 520 - ht) + group(dom, 600 - dw / 2, 575 - dt)
    p = os.path.join(OUT, "social", "afked-og-1200x630.svg")
    write(p, svg(1200, 630, og, C["midnight"], "AFKed — Game time is for gaming."))
    png(p, os.path.join(OUT, "social", "afked-og-1200x630.png"))

    # ---- Animation (§8): web (CSS, reduced-motion aware) + video renders ------
    web_anim = animated_web()
    write(os.path.join(OUT, "web", "afked-lockup-animated.svg"), web_anim)
    render_video("afked-intro-1920x1080", 1920, 1080, 1.6, outro=False)
    render_video("afked-outro-1920x1080", 1920, 1080, 1.6, outro=True)
    render_video("afked-lockup-square-1080", 1080, 1080, 1.1, outro=False)

    # ---- Brand manifest for other agents/tools ---------------------------------
    manifest = {
        "brand": "AFKed", "wordmark": "afked.", "site": "AFKed.ai", "slogan": "Game time is for gaming.",
        "hook": "Your games update automatically. Now you do too.", "promise": "We keep up. You just play.",
        "colors": C,
        "font": {"family": "Inter Display", "license": "SIL Open Font License 1.1", "wordmark": "ExtraBold, tracking -0.035em"},
        "files": sorted(os.path.relpath(os.path.join(dp, f), OUT) for dp, _, fs in os.walk(OUT) for f in fs
                        if not f.endswith(".md") and f != "brand.json"),
    }
    write(os.path.join(OUT, "brand.json"), json.dumps(manifest, indent=2) + "\n")
    print(f"brand assets: {len(manifest['files'])} files in {OUT}")


def ease_out(t):
    return 1 - (1 - t) ** 3


def frame_body(W, H, scale, t, outro):
    """Amendment §8 timeline: 0.0 wordmark, 0.3–1.2 bar fills, 1.4 slogan, 2.0 hold."""
    mark_a = min(1.0, t / 0.25)
    rise = (1 - ease_out(min(1.0, t / 0.3))) * 18 * scale
    fill = 0.0 if t < 0.3 else ease_out(min(1.0, (t - 0.3) / 0.9))
    pct = int(round(fill * 100))
    slog_a = 0.0 if t < 1.4 else min(1.0, (t - 1.4) / 0.2)
    body = lockup_body(W / 2, H / 2 - (40 * scale if outro else 0), scale, bar_fill=fill, pct=pct,
                       slogan_alpha=slog_a, mark_alpha=mark_a, mark_rise=rise)
    if outro and t > 2.0:
        a = min(1.0, (t - 2.0) / 0.3)
        line, lw, (lt, lb) = text_runs([("AFKed.ai  ·  Download Free", C["silver"])], 40 * scale, "semibold")
        body += f'<g opacity="{a:.3f}">' + group(line, W / 2 - lw / 2, H / 2 + 300 * scale - lt) + "</g>"
    return body


def render_video(name, W, H, scale, outro, fps=30):
    if not shutil.which("ffmpeg"):
        print("ffmpeg missing: skipping", name, file=sys.stderr)
        return
    dur = 4.0 if outro else 2.8
    tmp = tempfile.mkdtemp(prefix="afked-frames-")
    n = int(dur * fps)
    for i in range(n):
        t = i / fps
        sp = os.path.join(tmp, f"f{i:04d}.svg")
        write(sp, svg(W, H, frame_body(W, H, scale, t, outro), C["midnight"]))
        subprocess.run(["rsvg-convert", sp, "-o", os.path.join(tmp, f"f{i:04d}.png")], check=True)
    out = os.path.join(OUT, "video", name + ".mp4")
    os.makedirs(os.path.dirname(out), exist_ok=True)
    subprocess.run(["ffmpeg", "-y", "-loglevel", "error", "-framerate", str(fps), "-i", os.path.join(tmp, "f%04d.png"),
                    "-c:v", "libx264", "-preset", "veryfast", "-crf", "18", "-pix_fmt", "yuv420p", "-movflags", "+faststart",
                    out], check=True)
    # Static end frame = static lockup for thumbnails
    shutil.copy(os.path.join(tmp, f"f{n - 1:04d}.png"), os.path.join(OUT, "video", name + "-endframe.png"))
    shutil.rmtree(tmp)


def animated_web():
    """Self-contained animated SVG (CSS keyframes). prefers-reduced-motion shows
    the completed lockup immediately."""
    W, H = 1200, 720
    final = lockup_body(600, 360)
    # Build pieces separately so CSS can animate them.
    wm, wmw, (wt, wb) = wordmark(200)
    sl, slw, (st_, sb) = text_runs([("Game time is for gaming.", C["cloud"])], 62, "semibold", -0.01)
    pc, pcw, (pt, pb) = text_runs([("100%", C["afk"])], 46, "bold")
    gap1, gap2, gapb = 44, 50, 22
    bar_w, bar_h = 470, 22
    h_wm, h_sl, h_bar = wb - wt, sb - st_, max(bar_h, pb - pt)
    total = h_wm + gap1 + h_sl + gap2 + h_bar
    y = 360 - total / 2
    mark = group(wm, 600 - wmw / 2, y - wt)
    y += h_wm + gap1
    slogan = group(sl, 600 - slw / 2, y - st_)
    y += h_sl + gap2
    bx = 600 - (bar_w + gapb + pcw) / 2
    by = y + (h_bar - bar_h) / 2
    css = """
<style>
.m{animation:m .3s ease-out both}
.b{transform-origin:left center;transform-box:fill-box;animation:b .9s cubic-bezier(.33,1,.68,1) .3s both}
.p{animation:f .2s ease-out 1.1s both}
.s{animation:f .2s ease-out 1.4s both}
@keyframes m{from{opacity:0;transform:translateY(18px)}to{opacity:1;transform:none}}
@keyframes b{from{transform:scaleX(0)}to{transform:scaleX(1)}}
@keyframes f{from{opacity:0}to{opacity:1}}
@media (prefers-reduced-motion: reduce){.m,.b,.p,.s{animation:none}}
</style>"""
    body = (css + f'<rect width="{W}" height="{H}" fill="{C["midnight"]}"/>'
            f'<g class="m">{mark}</g><g class="s">{slogan}</g>'
            f'<rect x="{bx:.2f}" y="{by:.2f}" width="{bar_w}" height="{bar_h}" rx="{bar_h/2}" fill="{C["graphite"]}"/>'
            f'<rect class="b" x="{bx:.2f}" y="{by:.2f}" width="{bar_w}" height="{bar_h}" rx="{bar_h/2}" fill="{C["afk"]}"/>'
            f'<g class="p">{group(pc, bx + bar_w + gapb, by + bar_h/2 - (pt + pb)/2)}</g>')
    _ = final
    return svg(W, H, body, None, "afked. Game time is for gaming. 100%")



def write_go_wordmark():
    """Emit the outlined wordmark as Go path data for the desktop overlay."""
    size = 100.0
    wm, w, (t, b) = wordmark(size)
    names = ["WordmarkAfk", "WordmarkEd", "WordmarkDot"]
    lines = ["// Code generated by scripts/brand/build_brand.py from the approved afked. wordmark",
             "// (Inter Display ExtraBold outlines, SIL OFL 1.1). DO NOT EDIT.", "", "package layout", "",
             "// Outlined wordmark paths at font size 100 (y = 0 is the baseline).", "const ("]
    for n, (d, _) in zip(names, wm):
        lines.append(f"\t{n} = {json.dumps(d)}")
    lines += [f"\tWordmarkWidth = {w:.3f}", f"\tWordmarkTop = {t:.3f}", f"\tWordmarkBottom = {b:.3f}", ")", ""]
    gp = os.path.join(ROOT, "internal", "layout", "wordmark_gen.go")
    write(gp, "\n".join(lines))
    if shutil.which("gofmt"):
        subprocess.run(["gofmt", "-w", gp], check=True)
    # Tray icon pixels: the working app icon at common tray sizes.
    icons_dir = os.path.join(ROOT, "internal", "tray", "icons")
    os.makedirs(icons_dir, exist_ok=True)
    for s in (16, 20, 24, 32, 40, 48):
        shutil.copy(os.path.join(OUT, "icons", "app", f"afked-{s}.png"), os.path.join(icons_dir, f"afked-{s}.png"))


main_orig = main


def main():  # noqa: F811
    main_orig()
    write_go_wordmark()



def write_msix_assets():
    """Store/Start tiles for the MSIX package (Midnight background, brand icon)."""
    d = os.path.join(ROOT, "packaging", "msix", "Assets")
    os.makedirs(d, exist_ok=True)
    working = os.path.join(OUT, "icons", "concepts", "icon-a-dot.svg")
    png(working, os.path.join(d, "StoreLogo.png"), w=50)
    png(working, os.path.join(d, "Square44x44Logo.png"), w=44)
    png(working, os.path.join(d, "Square150x150Logo.png"), w=150)
    for s in (16, 24, 32, 48, 256):  # taskbar/Start list sizes, no plate
        png(working, os.path.join(d, f"Square44x44Logo.targetsize-{s}_altform-unplated.png"), w=s)
    wm, w, (t, b) = wordmark(54)
    p = os.path.join(OUT, "icons", "msix-wide-310x150.svg")
    write(p, svg(310, 150, group(wm, (310 - w) / 2, (150 - (b - t)) / 2 - t), C["midnight"], "afked."))
    png(p, os.path.join(d, "Wide310x150Logo.png"))


main_orig2 = main


def main():  # noqa: F811
    main_orig2()
    write_msix_assets()


if __name__ == "__main__":
    main()
