import math, os, random, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import *

OUT = os.environ.get("OUT", "out")

W, H = 1600, 360
random.seed(7)

def base(c):
    # Warm dark back wall.
    c.set_source(lin(c, 0, 0, 0, H, [(0, rgb(0x1a0f0a)), (0.55, rgb(0x2a1810)), (1, rgb(0x120a07))]))
    c.paint()
    # Plank wall: vertical boards with slight tone shifts.
    x = 0
    while x < W:
        bw = random.randint(38, 62)
        t = random.uniform(-0.035, 0.035)
        c.set_source_rgba(0.46 + t, 0.29 + t * 0.7, 0.17 + t * 0.4, 1)
        c.rectangle(x, 90, bw - 2, H)
        c.fill()
        c.set_source_rgba(0, 0, 0, 0.35)
        c.rectangle(x + bw - 2, 90, 2, H)
        c.fill()
        x += bw
    # Stone lower wall.
    for row in range(4):
        y = 250 + row * 28
        x = -random.randint(0, 40)
        while x < W:
            sw = random.randint(46, 90)
            t = random.uniform(-0.03, 0.03)
            c.set_source_rgba(0.42 + t, 0.33 + t, 0.26 + t, 1)
            c.rectangle(x + 2, y + 2, sw - 4, 24)
            c.fill()
            x += sw

def ceiling(c):
    # Ceiling boards and heavy beams in perspective.
    c.set_source(lin(c, 0, 0, 0, 95, [(0, rgb(0x0b0604)), (1, rgb(0x1d110a))]))
    c.rectangle(0, 0, W, 95)
    c.fill()
    for bx in [-60, 330, 760, 1190, 1560]:
        poly(c, [(bx, 0), (bx + 70, 0), (bx + 58, 95), (bx + 12, 95)])
        c.set_source(lin(c, bx, 0, bx + 70, 0, [(0, rgb(0x2b190e)), (0.5, rgb(0x3a2213)), (1, rgb(0x1f1209))]))
        c.fill()
    # Cross beam.
    c.set_source(lin(c, 0, 82, 0, 108, [(0, rgb(0x3d2414)), (1, rgb(0x1a0e07))]))
    c.rectangle(0, 82, W, 24)
    c.fill()
    c.set_source_rgba(0, 0, 0, 0.5)
    c.rectangle(0, 106, W, 4)
    c.fill()
    # Vertical posts.
    for px in [300, 1290]:
        c.set_source(lin(c, px, 0, px + 34, 0, [(0, rgb(0x2a170c)), (0.5, rgb(0x3e2616)), (1, rgb(0x1b0f08))]))
        c.rectangle(px, 100, 34, H)
        c.fill()

def window(c, x, y, w, h):
    c.save()
    c.rectangle(x, y, w, h)
    c.set_source(lin(c, x, y, x, y + h, [(0, rgb(0x1b2a4a)), (1, rgb(0x0c1426))]))
    c.fill()
    # Stars.
    for _ in range(18):
        c.set_source_rgba(0.8, 0.85, 1, random.uniform(0.3, 0.8))
        c.arc(x + random.uniform(4, w - 4), y + random.uniform(4, h * 0.6), random.uniform(0.6, 1.4), 0, 6.3)
        c.fill()
    # Moon.
    c.set_source(rad(c, x + w * 0.7, y + h * 0.28, 16, [(0, rgb(0xe8edf8)), (0.7, rgb(0xc9d3ea)), (1, rgb(0xc9d3ea, 0))]))
    c.arc(x + w * 0.7, y + h * 0.28, 16, 0, 6.3)
    c.fill()
    # Mullions.
    c.set_source_rgba(*rgb(0x24140b))
    c.set_line_width(5)
    c.rectangle(x, y, w, h)
    c.stroke()
    c.move_to(x + w / 2, y); c.line_to(x + w / 2, y + h); c.stroke()
    c.move_to(x, y + h / 2); c.line_to(x + w, y + h / 2); c.stroke()
    c.restore()

def shelf(c, x, y, w):
    c.set_source_rgba(*rgb(0x3a2213))
    c.rectangle(x, y, w, 7)
    c.fill()
    bx = x + 8
    cols = [0x5b2b18, 0x284a2f, 0x3b2a52, 0x6b4a1c, 0x2a3c55]
    while bx < x + w - 20:
        kind = random.random()
        col = random.choice(cols)
        if kind < 0.55:  # bottle
            bh = random.randint(22, 34)
            c.set_source_rgba(*rgb(col))
            c.rectangle(bx, y - bh, 12, bh)
            c.fill()
            c.rectangle(bx + 4, y - bh - 9, 4, 9)
            c.fill()
            c.set_source_rgba(1, 0.8, 0.5, 0.25)
            c.rectangle(bx + 2, y - bh + 3, 2, bh - 6)
            c.fill()
            bx += 18
        else:  # mug
            c.set_source_rgba(*rgb(0x5a3a20))
            c.rectangle(bx, y - 16, 14, 16)
            c.fill()
            c.set_line_width(2.5)
            c.arc(bx + 15, y - 8, 4, -1.5, 1.5)
            c.stroke()
            bx += 24

def fireplace(c, cx):
    # Stone surround.
    fw, top = 300, 140
    for row in range(8):
        y = top + row * 28
        x = cx - fw / 2 - (14 if row % 2 else 0)
        while x < cx + fw / 2:
            sw = random.randint(38, 62)
            t = random.uniform(-0.04, 0.04)
            c.set_source_rgba(0.62 + t, 0.5 + t, 0.4 + t, 1)
            c.rectangle(max(x, cx - fw / 2) + 2, y + 2, min(sw, cx + fw / 2 - x) - 4, 24)
            c.fill()
            x += sw
    # Mantel.
    c.set_source(lin(c, 0, top - 16, 0, top + 6, [(0, rgb(0x4a2c18)), (1, rgb(0x24140a))]))
    c.rectangle(cx - fw / 2 - 30, top - 16, fw + 60, 22)
    c.fill()
    # Hearth opening.
    ow, oh = 170, 120
    ox, oy = cx - ow / 2, H - oh
    c.move_to(ox, H)
    c.line_to(ox, oy + 30)
    c.curve_to(ox, oy - 6, ox + ow, oy - 6, ox + ow, oy + 30)
    c.line_to(ox + ow, H)
    c.close_path()
    c.set_source_rgba(*rgb(0x0b0503))
    c.fill()
    # Candles on the mantel.
    for kx in [cx - 120, cx - 96, cx + 100, cx + 124]:
        c.set_source_rgba(*rgb(0xe9dcc0))
        c.rectangle(kx, top - 40, 9, 24)
        c.fill()

def flames(c, cx):
    oy = H - 120
    for i in range(46):
        fx = cx + random.gauss(0, 34)
        fh = random.uniform(40, 100) * (1 - abs(fx - cx) / 120)
        if fh < 10:
            continue
        fw = random.uniform(10, 22)
        col = random.choice([0xff7a1a, 0xffa03a, 0xffcf5a, 0xff5a10])
        c.move_to(fx - fw / 2, H - 8)
        c.curve_to(fx - fw / 2, H - 8 - fh * 0.5, fx - fw * 0.1, H - 8 - fh * 0.8, fx, H - 8 - fh)
        c.curve_to(fx + fw * 0.15, H - 8 - fh * 0.75, fx + fw / 2, H - 8 - fh * 0.45, fx + fw / 2, H - 8)
        c.close_path()
        c.set_source_rgba(*rgb(col, random.uniform(0.35, 0.75)))
        c.fill()
    # Logs.
    c.set_source_rgba(*rgb(0x2a1608))
    c.rectangle(cx - 70, H - 16, 140, 12)
    c.fill()

def lantern(c, x, y, s=1.0):
    c.set_source_rgba(*rgb(0x1a0f08))
    c.set_line_width(2)
    c.move_to(x, 95); c.line_to(x, y - 22 * s); c.stroke()
    c.set_source_rgba(*rgb(0x2b1a0e))
    poly(c, [(x - 13 * s, y - 22 * s), (x + 13 * s, y - 22 * s), (x + 9 * s, y - 28 * s), (x - 9 * s, y - 28 * s)])
    c.fill()
    c.set_source(rad(c, x, y - 5 * s, 18 * s, [(0, rgb(0xfff2c0)), (0.4, rgb(0xffc060)), (1, rgb(0xd07020))]))
    c.rectangle(x - 10 * s, y - 20 * s, 20 * s, 30 * s)
    c.fill()
    c.set_source_rgba(*rgb(0x2b1a0e))
    c.set_line_width(2.4 * s)
    c.rectangle(x - 11 * s, y - 21 * s, 22 * s, 32 * s)
    c.stroke()
    c.move_to(x, y - 21 * s); c.line_to(x, y + 11 * s); c.stroke()
    poly(c, [(x - 13 * s, y + 11 * s), (x + 13 * s, y + 11 * s), (x + 8 * s, y + 17 * s), (x - 8 * s, y + 17 * s)])
    c.fill()

def banner(c, x, y, w, h, col):
    c.move_to(x, y)
    c.line_to(x + w, y)
    c.line_to(x + w, y + h)
    c.line_to(x + w / 2, y + h - 18)
    c.line_to(x, y + h)
    c.close_path()
    c.set_source(lin(c, x, 0, x + w, 0, [(0, rgb(col, 1)), (0.5, rgb(col + 0x101010 if col < 0xefefef else col)), (1, rgb(col, 1))]))
    c.fill()
    c.set_source_rgba(*rgb(0xc9a227, 0.8))
    c.set_line_width(2)
    c.rectangle(x + 5, y + 4, w - 10, 3)
    c.fill()
    # An original emblem: a tankard.
    ex, ey = x + w / 2, y + h * 0.45
    c.set_source_rgba(*rgb(0xd9b44a, 0.85))
    c.rectangle(ex - 9, ey - 11, 16, 22)
    c.fill()
    c.set_line_width(3)
    c.arc(ex + 9, ey, 6, -1.4, 1.4)
    c.stroke()
    c.set_source_rgba(*rgb(0xf4ead0, 0.85))
    c.arc(ex - 5, ey - 12, 5, 0, 6.3); c.fill()
    c.arc(ex + 3, ey - 13, 5, 0, 6.3); c.fill()
    c.set_source_rgba(*rgb(0x1a0f08))
    c.rectangle(x - 4, y - 4, w + 8, 5)
    c.fill()

def tables(c):
    # Foreground tables and a tankard on the right, in silhouette.
    for (tx, tw) in [(1060, 220), (1400, 230)]:
        c.set_source_rgba(*rgb(0x1e1108))
        c.rectangle(tx, 312, tw, 12)
        c.fill()
        c.rectangle(tx + 16, 324, 12, 40)
        c.fill()
        c.rectangle(tx + tw - 28, 324, 12, 40)
        c.fill()
    # Tankard.
    c.set_source(lin(c, 1470, 0, 1530, 0, [(0, rgb(0x6b4220)), (0.5, rgb(0x9a6630)), (1, rgb(0x4a2c14))]))
    c.rectangle(1470, 262, 50, 50)
    c.fill()
    c.set_source_rgba(*rgb(0x3a2212))
    c.set_line_width(7)
    c.arc(1524, 287, 13, -1.4, 1.4)
    c.stroke()
    c.set_source_rgba(*rgb(0xf3ead6))
    for (fx, fy, fr) in [(1478, 260, 9), (1492, 256, 11), (1508, 258, 10), (1518, 262, 8)]:
        c.arc(fx, fy, fr, 0, 6.3)
        c.fill()
    # Candle on the table.
    c.set_source_rgba(*rgb(0xe9dcc0))
    c.rectangle(1130, 286, 10, 26)
    c.fill()

def main():
    s, c = surface(W, H)
    base(c)
    shelf(c, 360, 205, 150)
    shelf(c, 1140, 205, 180)
    ceiling(c)
    fireplace(c, 985)
    banner(c, 700, 118, 52, 120, 0x5a1a1a)
    banner(c, 1235, 118, 52, 120, 0x1c2c5a)
    im = to_pil(s)
    # Light the room: multiply by a warm light map (fire, lanterns, moon).
    from PIL import ImageChops
    def lightmap(c5):
        c5.set_source_rgba(0.16, 0.1, 0.08, 1)
        c5.paint()
        c5.set_operator(cairo.OPERATOR_ADD)
        glow(c5, 985, 340, 640, 0xff8a3a, 0.95)
        glow(c5, 985, 330, 300, 0xffb060, 0.9)
        for (lx, ly) in [(150, 150), (640, 165), (870, 150), (1110, 150), (1460, 160)]:
            glow(c5, lx, ly, 200, 0xffa050, 0.55)
        glow(c5, 566, 190, 120, 0x6080c0, 0.35)
        glow(c5, 1386, 190, 120, 0x6080c0, 0.35)
    lm = blur_layer(lightmap, W, H, 6).convert("RGB")
    im = ImageChops.multiply(im.convert("RGB"), lm).convert("RGBA")
    # Fire light: a big warm bloom from the hearth, added.
    def bloom(c2):
        glow(c2, 985, 330, 520, 0xff7a20, 0.35)
        glow(c2, 985, 320, 220, 0xffb050, 0.6)
    im = composite(im, blur_layer(bloom, W, H, 18), "add")
    s2, d2 = from_pil(im)
    c2 = cairo.Context(s2)
    window(c2, 520, 135, 92, 110)
    window(c2, 1340, 135, 92, 110)
    flames(c2, 985)
    for (lx, ly, sc) in [(150, 150, 1.0), (640, 165, 0.9), (870, 150, 1.0), (1110, 150, 1.0), (1460, 160, 0.95)]:
        lantern(c2, lx, ly, sc)
    tables(c2)
    s2.flush()
    im = to_pil(s2)
    def lights(c3):
        for (lx, ly) in [(150, 145), (640, 160), (870, 145), (1110, 145), (1460, 155)]:
            glow(c3, lx, ly, 70, 0xffb050, 0.85)
        for kx in [865, 889, 1085, 1109]:
            glow(c3, kx + 4, 92, 30, 0xffd080, 0.8)
        glow(c3, 1135, 278, 40, 0xffd080, 0.8)
        glow(c3, 985, 300, 90, 0xffd27a, 0.7)
    im = composite(im, blur_layer(lights, W, H, 10), "add")
    # Text side stays dark: a left-to-right shade.
    s4, c4 = surface(W, H)
    c4.set_source(lin(c4, 0, 0, W, 0, [(0, rgb(0x080406, 0.8)), (0.3, rgb(0x080406, 0.5)), (0.5, rgb(0x080406, 0.05)), (1, rgb(0x080406, 0.1))]))
    c4.paint()
    im = composite(im, to_pil(s4))
    im = vignette(im, 0.55)
    im = grain(im, 5)
    save(im, OUT + "/tavern-header.jpg", 78)

main()
