import math, os, random, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import *

OUT = os.environ.get("OUT", "out")

CW, CH = 640, 320

def finish(im, path, shade_bottom=True, seed=1):
    if shade_bottom:
        s, c = surface(*im.size)
        c.set_source(lin(c, 0, 0, 0, im.size[1], [(0, rgb(0x0b0714, 0)), (0.6, rgb(0x0b0714, 0.1)), (1, rgb(0x0b0714, 0.55))]))
        c.paint()
        im = composite(im, to_pil(s))
    im = vignette(im, 0.5)
    im = grain(im, 5, seed)
    save(im, path, 80)

def sparks(c, n, x0, x1, y0, y1, col, seed):
    random.seed(seed)
    for _ in range(n):
        c.set_source_rgba(*rgb(col, random.uniform(0.4, 1)))
        c.arc(random.uniform(x0, x1), random.uniform(y0, y1), random.uniform(0.8, 2.4), 0, 6.3)
        c.fill()

# Loremaster Trivia: an open book glowing on a lectern, runes rising.
def trivia():
    s, c = surface(CW, CH)
    c.set_source(lin(c, 0, 0, 0, CH, [(0, rgb(0x120a24)), (1, rgb(0x2a1446))]))
    c.paint()
    # Shelves of books behind.
    random.seed(5)
    for row in range(3):
        y = 40 + row * 70
        c.set_source_rgba(*rgb(0x1c0f10)); c.rectangle(0, y + 54, CW, 8); c.fill()
        x = 0
        while x < CW:
            bw = random.randint(10, 22); bh = random.randint(36, 54)
            c.set_source_rgba(*rgb(random.choice([0x3a1a2a, 0x2a2246, 0x3e2a14, 0x1f3a2e, 0x46201c]), 0.9))
            c.rectangle(x, y + 54 - bh, bw - 2, bh); c.fill()
            x += bw
    im = to_pil(s)
    im = composite(im, blur_layer(lambda cc: (cc.set_source_rgba(0.04, 0.02, 0.08, 0.55), cc.paint()), CW, CH, 0))
    s, d = from_pil(im); c = cairo.Context(s)
    cx, cy = CW / 2, 220
    # Lectern.
    c.set_source_rgba(*rgb(0x2a160c))
    poly(c, [(cx - 40, CH), (cx - 22, cy + 30), (cx + 22, cy + 30), (cx + 40, CH)]); c.fill()
    poly(c, [(cx - 150, cy + 34), (cx + 150, cy + 34), (cx + 130, cy + 10), (cx - 130, cy + 10)]); c.fill()
    # Book pages.
    for side in (-1, 1):
        c.move_to(cx, cy + 14)
        c.curve_to(cx + side * 40, cy - 4, cx + side * 90, cy - 2, cx + side * 130, cy + 6)
        c.line_to(cx + side * 126, cy + 24)
        c.curve_to(cx + side * 90, cy + 18, cx + side * 40, cy + 22, cx, cy + 30)
        c.close_path()
        c.set_source(lin(c, cx, 0, cx + side * 130, 0, [(0, rgb(0xfff3d6)), (1, rgb(0xd9c49a))]))
        c.fill()
        c.set_source_rgba(*rgb(0x8a7550, 0.6)); c.set_line_width(1.2)
        for k in range(5):
            yy = cy + 8 + k * 3.2
            c.move_to(cx + side * 18, yy + 8); c.line_to(cx + side * 110, yy + 2); c.stroke()
    # Cover.
    c.set_source_rgba(*rgb(0x5a1e2c))
    c.rectangle(cx - 134, cy + 24, 268, 8); c.fill()
    s.flush()
    im = to_pil(s)
    def light(cc):
        glow(cc, cx, cy, 200, 0xa070ff, 0.75)
        glow(cc, cx, cy + 4, 90, 0xffe7b0, 0.8)
        # A beam rising from the pages.
        cc.set_source(lin(cc, 0, cy, 0, 0, [(0, rgb(0xc8a8ff, 0.55)), (1, rgb(0xc8a8ff, 0))]))
        poly(cc, [(cx - 70, cy), (cx + 70, cy), (cx + 140, 0), (cx - 140, 0)]); cc.fill()
    im = composite(im, blur_layer(light, CW, CH, 14), "add")
    s, d = from_pil(im); c = cairo.Context(s)
    # Floating glyphs: original runes (simple strokes).
    random.seed(9)
    c.set_line_width(2.2)
    for _ in range(10):
        gx, gy, gs = cx + random.uniform(-150, 150), random.uniform(40, cy - 30), random.uniform(8, 14)
        c.set_source_rgba(*rgb(0xe8d8ff, random.uniform(0.5, 0.95)))
        c.move_to(gx, gy - gs); c.line_to(gx, gy + gs); c.stroke()
        c.move_to(gx, gy - gs * 0.3); c.line_to(gx + gs * 0.7, gy - gs); c.stroke()
        if random.random() < 0.5:
            c.move_to(gx, gy + gs * 0.2); c.line_to(gx - gs * 0.6, gy + gs * 0.8); c.stroke()
    sparks(c, 60, cx - 180, cx + 180, 20, cy, 0xffe0a0, 4)
    s.flush()
    finish(to_pil(s), OUT + "/card-trivia.jpg", seed=3)

# Don't Stand in the Fire: a horned fire lord behind a floor of flames.
def fire():
    s, c = surface(CW, CH)
    c.set_source(lin(c, 0, 0, 0, CH, [(0, rgb(0x1a0606)), (0.6, rgb(0x4a0e06)), (1, rgb(0x8a2a08))]))
    c.paint()
    cx = CW / 2
    # The boss: shoulders, horned head, glowing eyes and core.
    c.set_source_rgba(*rgb(0x120404))
    c.move_to(cx - 230, CH); c.curve_to(cx - 200, 170, cx - 120, 140, cx - 60, 136)
    c.line_to(cx - 46, 96); c.curve_to(cx - 40, 60, cx + 40, 60, cx + 46, 96)
    c.line_to(cx + 60, 136); c.curve_to(cx + 120, 140, cx + 200, 170, cx + 230, CH); c.close_path(); c.fill()
    for side in (-1, 1):
        c.move_to(cx + side * 34, 80)
        c.curve_to(cx + side * 80, 70, cx + side * 110, 40, cx + side * 104, 6)
        c.curve_to(cx + side * 92, 38, cx + side * 70, 56, cx + side * 40, 64)
        c.close_path(); c.fill()
        c.move_to(cx + side * 120, 150)  # shoulder spikes
        c.line_to(cx + side * 150, 100); c.line_to(cx + side * 146, 152); c.close_path(); c.fill()
    s.flush()
    im = to_pil(s)
    def eyes(cc):
        for side in (-1, 1):
            glow(cc, cx + side * 18, 92, 26, 0xffb030, 0.95)
        glow(cc, cx, 200, 80, 0xff5a10, 0.8)
        glow(cc, cx, CH, 360, 0xff6a10, 0.7)
    im = composite(im, blur_layer(eyes, CW, CH, 6), "add")
    s, d = from_pil(im); c = cairo.Context(s)
    for side in (-1, 1):
        c.set_source_rgba(*rgb(0xffe08a)); c.save(); c.translate(cx + side * 18, 92); c.scale(7, 3); c.arc(0, 0, 1, 0, 6.3); c.restore(); c.fill()
    # Floor of flames.
    random.seed(2)
    for i in range(140):
        fx = random.uniform(-20, CW + 20)
        fh = random.uniform(30, 110)
        fw = random.uniform(14, 30)
        col = random.choice([0xff6a10, 0xff9a2a, 0xffc94a, 0xff4a08])
        c.move_to(fx - fw / 2, CH)
        c.curve_to(fx - fw / 2, CH - fh * 0.5, fx - fw * 0.2, CH - fh * 0.8, fx + random.uniform(-6, 6), CH - fh)
        c.curve_to(fx + fw * 0.2, CH - fh * 0.75, fx + fw / 2, CH - fh * 0.45, fx + fw / 2, CH)
        c.close_path()
        c.set_source_rgba(*rgb(col, random.uniform(0.25, 0.6)))
        c.fill()
    sparks(c, 80, 0, CW, 20, CH - 40, 0xffc060, 6)
    s.flush()
    im = to_pil(s)
    im = composite(im, blur_layer(lambda cc: glow(cc, cx, CH, 300, 0xffa040, 0.35), CW, CH, 10), "add")
    finish(im, OUT + "/card-fire.jpg", False, 4)

# Skill Issue: archery targets on posts in a training yard at sunset.
def aim():
    s, c = surface(CW, CH)
    c.set_source(lin(c, 0, 0, 0, CH, [(0, rgb(0x2a1a44)), (0.5, rgb(0xa85a4a)), (0.62, rgb(0xe89a5a)), (1, rgb(0x2a3a1c))]))
    c.paint()
    glow(c, 470, 190, 160, 0xffd080, 0.6)
    # Hills and a fence.
    c.set_source_rgba(*rgb(0x24301a)); c.move_to(0, 210); c.curve_to(200, 180, 420, 200, CW, 190); c.line_to(CW, CH); c.line_to(0, CH); c.close_path(); c.fill()
    c.set_source_rgba(*rgb(0x1a2412)); c.move_to(0, 240); c.curve_to(240, 228, 460, 236, CW, 230); c.line_to(CW, CH); c.line_to(0, CH); c.close_path(); c.fill()
    c.set_source_rgba(*rgb(0x2a1a0c))
    for fx in range(0, CW, 48):
        c.rectangle(fx, 218, 6, 30); c.fill()
    c.rectangle(0, 226, CW, 5); c.fill()
    def target(x, y, r):
        c.set_source_rgba(*rgb(0x3a2412)); c.rectangle(x - 4, y, 8, CH - y); c.fill()
        poly(c, [(x - r * 0.9, CH), (x, y + r * 0.6), (x + r * 0.9, CH)]); c.set_line_width(5); c.stroke()
        for k, col in enumerate([0xf2ead8, 0xc0302a, 0xf2ead8, 0xc0302a, 0xf0c040]):
            c.set_source_rgba(*rgb(col)); c.arc(x, y, r * (1 - k * 0.19), 0, 6.3); c.fill()
        c.set_source_rgba(*rgb(0x5a3a1a)); c.set_line_width(3); c.arc(x, y, r, 0, 6.3); c.stroke()
    target(200, 170, 62)
    target(440, 186, 50)
    # An arrow in the near target.
    c.set_source_rgba(*rgb(0x2a1a0c)); c.set_line_width(3)
    c.move_to(214, 160); c.line_to(290, 120); c.stroke()
    c.set_source_rgba(*rgb(0xe8e0d0))  # fletching at the outer end
    poly(c, [(278, 126), (296, 108), (292, 118)]); c.fill()
    poly(c, [(278, 126), (300, 124), (290, 118)]); c.fill()
    s.flush()
    finish(to_pil(s), OUT + "/card-aim.jpg", seed=5)

# Loot Goblin / quest reward: an open chest spilling gold.
def chest(path, w=CW, h=CH, cxr=0.5, seed=7):
    s, c = surface(w, h)
    c.set_source(lin(c, 0, 0, 0, h, [(0, rgb(0x170c22)), (1, rgb(0x2e1a12))]))
    c.paint()
    cx, by = w * cxr, h - 40
    sc = h / 320
    im = to_pil(s)
    im = composite(im, blur_layer(lambda cc: glow(cc, cx, by - 90 * sc, 260 * sc, 0xffb040, 0.7), w, h, 12), "add")
    s, d = from_pil(im); c = cairo.Context(s)
    # Coins on the floor.
    random.seed(seed)
    for _ in range(40):
        x = cx + random.gauss(0, 120 * sc); y = by + random.uniform(-6, 20) * sc
        c.set_source_rgba(*rgb(random.choice([0xf0c040, 0xe0a830, 0xffd860])))
        c.save(); c.translate(x, y); c.scale(9 * sc, 4 * sc); c.arc(0, 0, 1, 0, 6.3); c.restore(); c.fill()
    bw, bh = 220 * sc, 110 * sc
    x0 = cx - bw / 2
    # Box.
    c.set_source(lin(c, x0, 0, x0 + bw, 0, [(0, rgb(0x4a2410)), (0.5, rgb(0x7a4220)), (1, rgb(0x3a1c0c))]))
    c.rectangle(x0, by - bh, bw, bh); c.fill()
    # Gold bands.
    c.set_source(lin(c, 0, by - bh, 0, by, [(0, rgb(0xffd860)), (1, rgb(0xb07a20))]))
    for bx in (x0 + 18 * sc, x0 + bw - 34 * sc):
        c.rectangle(bx, by - bh, 16 * sc, bh); c.fill()
    c.rectangle(x0, by - bh, bw, 12 * sc); c.fill()
    # Lock plate.
    c.set_source_rgba(*rgb(0xffd860)); c.rectangle(cx - 16 * sc, by - bh + 16 * sc, 32 * sc, 36 * sc); c.fill()
    c.set_source_rgba(*rgb(0x2a1608)); c.arc(cx, by - bh + 32 * sc, 5 * sc, 0, 6.3); c.fill()
    # Gold heap.
    for _ in range(60):
        x = cx + random.uniform(-bw / 2 + 10 * sc, bw / 2 - 10 * sc); y = by - bh - random.uniform(0, 26 * sc) * (1 - abs(x - cx) / (bw / 2))
        c.set_source_rgba(*rgb(random.choice([0xf0c040, 0xffd860, 0xe0a830])))
        c.arc(x, y, 7 * sc, 0, 6.3); c.fill()
    # Open lid, tilted back.
    c.set_source(lin(c, 0, by - bh - 90 * sc, 0, by - bh, [(0, rgb(0x5a2e14)), (1, rgb(0x2a140a))]))
    poly(c, [(x0 - 6 * sc, by - bh - 6 * sc), (x0 + bw + 6 * sc, by - bh - 6 * sc), (x0 + bw - 10 * sc, by - bh - 96 * sc), (x0 + 10 * sc, by - bh - 96 * sc)]); c.fill()
    c.set_source_rgba(*rgb(0xd8a840)); c.set_line_width(5 * sc)
    poly(c, [(x0 - 6 * sc, by - bh - 6 * sc), (x0 + bw + 6 * sc, by - bh - 6 * sc), (x0 + bw - 10 * sc, by - bh - 96 * sc), (x0 + 10 * sc, by - bh - 96 * sc)]); c.stroke()
    # A gem.
    c.set_source_rgba(*rgb(0x9a5aff)); poly(c, [(cx + 40 * sc, by - bh - 20 * sc), (cx + 52 * sc, by - bh - 34 * sc), (cx + 64 * sc, by - bh - 20 * sc), (cx + 52 * sc, by - bh - 10 * sc)]); c.fill()
    sparks(c, 50, cx - 160 * sc, cx + 160 * sc, 20, by - bh, 0xffe08a, seed + 1)
    s.flush()
    im = to_pil(s)
    im = composite(im, blur_layer(lambda cc: glow(cc, cx, by - bh - 10 * sc, 110 * sc, 0xffe090, 0.6), w, h, 8), "add")
    finish(im, path, False, seed)

# Side Quests (every other game): a campfire under the stars.
def sidequests():
    W, H = 1600, 360
    s, c = surface(W, H)
    c.set_source(lin(c, 0, 0, 0, H, [(0, rgb(0x0d0a22)), (0.6, rgb(0x241a4a)), (1, rgb(0x3a2250))]))
    c.paint()
    random.seed(12)
    for _ in range(260):
        c.set_source_rgba(1, 1, 1, random.uniform(0.15, 0.8))
        c.arc(random.uniform(0, W), random.uniform(0, H * 0.7), random.uniform(0.4, 1.4), 0, 6.3); c.fill()
    im = to_pil(s)
    im = composite(im, blur_layer(lambda cc: (glow(cc, 1100, 120, 420, 0x8a5ae0, 0.25), glow(cc, 400, 60, 300, 0x5a3ab0, 0.2)), W, H, 20), "add")
    s, d = from_pil(im); c = cairo.Context(s)
    # Hills and pine silhouettes.
    for (base, amp, col, seed) in [(250, 60, 0x1a1238, 1), (290, 40, 0x110b26, 2)]:
        random.seed(seed)
        c.set_source_rgba(*rgb(col)); c.move_to(0, H); c.line_to(0, base)
        x = 0
        while x <= W + 40:
            c.line_to(x, base - random.uniform(0, amp)); x += 40
        c.line_to(W, H); c.close_path(); c.fill()
    random.seed(4)
    c.set_source_rgba(*rgb(0x07050f))
    for _ in range(40):
        tx, th = random.uniform(0, W), random.uniform(60, 140)
        if 900 < tx < 1300:
            continue
        poly(c, [(tx - th * 0.22, H - 20), (tx, H - 20 - th), (tx + th * 0.22, H - 20)]); c.fill()
    c.rectangle(0, H - 24, W, 24); c.fill()
    # Campfire.
    fx = 1100
    random.seed(8)
    for i in range(40):
        x = fx + random.gauss(0, 16); fh = random.uniform(30, 80) * (1 - abs(x - fx) / 60)
        if fh < 8:
            continue
        fw = random.uniform(8, 16)
        c.move_to(x - fw / 2, H - 24); c.curve_to(x - fw / 2, H - 24 - fh * 0.5, x, H - 24 - fh * 0.8, x, H - 24 - fh)
        c.curve_to(x, H - 24 - fh * 0.8, x + fw / 2, H - 24 - fh * 0.5, x + fw / 2, H - 24); c.close_path()
        c.set_source_rgba(*rgb(random.choice([0xff7a1a, 0xffa03a, 0xffcf5a]), random.uniform(0.4, 0.8))); c.fill()
    s.flush()
    im = to_pil(s)
    im = composite(im, blur_layer(lambda cc: (glow(cc, fx, H - 40, 300, 0xff8a30, 0.6), glow(cc, fx, H - 40, 80, 0xffd080, 0.8)), W, H, 10), "add")
    s4, c4 = surface(W, H)
    c4.set_source(lin(c4, 0, 0, W, 0, [(0, rgb(0x080410, 0.75)), (0.35, rgb(0x080410, 0.4)), (0.6, rgb(0x080410, 0.05)), (1, rgb(0x080410, 0.1))]))
    c4.paint()
    im = composite(im, to_pil(s4))
    im = vignette(im, 0.5)
    im = grain(im, 5, 9)
    save(im, OUT + "/sidequests-header.jpg", 78)

trivia(); fire(); aim()
chest(OUT + "/card-loot.jpg")
chest(OUT + "/quest-chest.jpg", 400, 320, 0.5, 21)
sidequests()
