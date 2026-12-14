import math, os, random, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import *

OUT = os.environ.get("OUT", "out")

W, H = 1200, 480
random.seed(11)

def mountains(c, base_y, amp, col, seed, step=40):
    random.seed(seed)
    c.move_to(0, H)
    y = base_y
    x = 0
    c.line_to(0, y)
    while x <= W + step:
        y = base_y - random.uniform(0, amp)
        c.line_to(x, y)
        x += step
    c.line_to(W, H)
    c.close_path()
    c.set_source_rgba(*col)
    c.fill()

def fortress(c, cx, by, s):
    col = rgb(0x120b1f)
    c.set_source_rgba(*col)
    # Hill.
    c.move_to(cx - 260 * s, by + 40)
    c.curve_to(cx - 120 * s, by - 40 * s, cx + 120 * s, by - 40 * s, cx + 280 * s, by + 40)
    c.line_to(cx + 280 * s, H); c.line_to(cx - 260 * s, H); c.close_path(); c.fill()
    # Walls and towers.
    c.rectangle(cx - 120 * s, by - 70 * s, 240 * s, 70 * s); c.fill()
    for (tx, tw, th) in [(-130, 34, 150), (-60, 30, 120), (0, 44, 210), (60, 30, 130), (110, 34, 160)]:
        x0 = cx + tx * s - tw * s / 2
        c.rectangle(x0, by - th * s, tw * s, th * s); c.fill()
        poly(c, [(x0 - 5 * s, by - th * s), (x0 + tw * s / 2, by - (th + 40) * s), (x0 + tw * s + 5 * s, by - th * s)]); c.fill()
        # battlement notches
    # Glowing windows and gate.
    for (wx, wy) in [(-130, 120), (0, 170), (0, 130), (110, 130), (-60, 90), (60, 100)]:
        c.set_source_rgba(*rgb(0xffb35a, 0.9))
        c.rectangle(cx + wx * s - 3 * s, by - wy * s, 6 * s, 10 * s); c.fill()
    c.set_source_rgba(*rgb(0xff9a3a, 0.95))
    c.move_to(cx - 14 * s, by); c.line_to(cx - 14 * s, by - 26 * s)
    c.curve_to(cx - 14 * s, by - 40 * s, cx + 14 * s, by - 40 * s, cx + 14 * s, by - 26 * s)
    c.line_to(cx + 14 * s, by); c.close_path(); c.fill()

def dragon(c, cx, cy, s):
    c.set_source_rgba(*rgb(0x0d0816, 0.95))
    # Body.
    c.move_to(cx - 60 * s, cy + 6 * s)
    c.curve_to(cx - 20 * s, cy - 10 * s, cx + 30 * s, cy - 8 * s, cx + 70 * s, cy - 22 * s)  # neck up
    c.curve_to(cx + 80 * s, cy - 28 * s, cx + 92 * s, cy - 26 * s, cx + 96 * s, cy - 20 * s)  # head
    c.line_to(cx + 80 * s, cy - 14 * s)
    c.curve_to(cx + 40 * s, cy + 2 * s, cx, cy + 12 * s, cx - 60 * s, cy + 14 * s)
    c.curve_to(cx - 110 * s, cy + 16 * s, cx - 150 * s, cy + 36 * s, cx - 175 * s, cy + 30 * s)  # tail
    c.curve_to(cx - 140 * s, cy + 22 * s, cx - 100 * s, cy + 6 * s, cx - 60 * s, cy + 6 * s)
    c.fill()
    # Wings: the far one (darker, smaller) and the near one, both raised.
    for (k, ang, sc, shade) in [(0, -0.35, 0.8, 0.75), (1, 0.15, 1.0, 1.0)]:
        c.save()
        c.translate(cx - 6 * s, cy - 4 * s)
        c.rotate(ang)
        c.scale(sc, sc)
        c.set_source_rgba(0.05 * shade, 0.03 * shade, 0.09 * shade, 0.97)
        c.move_to(0, 0)
        c.curve_to(-10 * s, -50 * s, -40 * s, -110 * s, -60 * s, -150 * s)   # leading edge up to the wrist
        c.line_to(-75 * s, -120 * s)
        c.curve_to(-85 * s, -100 * s, -100 * s, -90 * s, -120 * s, -88 * s)  # scallop 1
        c.curve_to(-110 * s, -70 * s, -110 * s, -55 * s, -118 * s, -40 * s)  # scallop 2
        c.curve_to(-95 * s, -40 * s, -80 * s, -30 * s, -70 * s, -14 * s)     # scallop 3
        c.curve_to(-50 * s, -16 * s, -30 * s, -6 * s, 0, 6 * s)
        c.close_path()
        c.fill()
        c.restore()
    # Horns.
    poly(c, [(cx + 86 * s, cy - 25 * s), (cx + 78 * s, cy - 40 * s), (cx + 90 * s, cy - 27 * s)]); c.fill()
    c.set_source_rgba(*rgb(0xb070ff, 0.9))
    c.arc(cx + 88 * s, cy - 21 * s, 1.8 * s, 0, 6.3); c.fill()

def hero(c, fx, fy, s):
    # A hero seen from behind, cape flowing, sword lowered and glowing.
    dark = rgb(0x0a0610)
    # Cape.
    c.set_source(lin(c, fx - 60 * s, 0, fx + 40 * s, 0, [(0, rgb(0x5a1220)), (0.6, rgb(0x8a1e2e)), (1, rgb(0x3a0a14))]))
    c.move_to(fx - 14 * s, fy - 120 * s)
    c.curve_to(fx - 40 * s, fy - 60 * s, fx - 70 * s, fy - 10 * s, fx - 96 * s, fy + 6 * s)
    c.curve_to(fx - 60 * s, fy + 14 * s, fx - 30 * s, fy + 4 * s, fx - 6 * s, fy + 10 * s)
    c.curve_to(fx + 10 * s, fy - 30 * s, fx + 20 * s, fy - 80 * s, fx + 16 * s, fy - 120 * s)
    c.close_path(); c.fill()
    c.set_source_rgba(*dark)
    # Legs.
    poly(c, [(fx - 14 * s, fy - 40 * s), (fx - 22 * s, fy + 18 * s), (fx - 10 * s, fy + 18 * s), (fx - 2 * s, fy - 40 * s)]); c.fill()
    poly(c, [(fx + 2 * s, fy - 40 * s), (fx + 10 * s, fy + 18 * s), (fx + 22 * s, fy + 18 * s), (fx + 12 * s, fy - 40 * s)]); c.fill()
    # Torso and pauldrons.
    poly(c, [(fx - 18 * s, fy - 118 * s), (fx + 20 * s, fy - 118 * s), (fx + 14 * s, fy - 40 * s), (fx - 16 * s, fy - 40 * s)]); c.fill()
    c.arc(fx - 20 * s, fy - 112 * s, 13 * s, 0, 6.3); c.fill()
    c.arc(fx + 22 * s, fy - 112 * s, 13 * s, 0, 6.3); c.fill()
    # Head and helm crest.
    c.arc(fx + 1 * s, fy - 136 * s, 11 * s, 0, 6.3); c.fill()
    poly(c, [(fx - 2 * s, fy - 146 * s), (fx + 4 * s, fy - 162 * s), (fx + 6 * s, fy - 146 * s)]); c.fill()
    # Arm and sword.
    poly(c, [(fx + 26 * s, fy - 110 * s), (fx + 38 * s, fy - 70 * s), (fx + 30 * s, fy - 66 * s), (fx + 18 * s, fy - 100 * s)]); c.fill()
    c.set_source_rgba(*rgb(0xcfe4ff))
    poly(c, [(fx + 34 * s, fy - 66 * s), (fx + 70 * s, fy + 4 * s), (fx + 66 * s, fy + 7 * s), (fx + 29 * s, fy - 62 * s)]); c.fill()
    # Rim light on the cape edge.
    c.set_source_rgba(*rgb(0xffa060, 0.5))
    c.set_line_width(2 * s)
    c.move_to(fx + 16 * s, fy - 118 * s)
    c.curve_to(fx + 20 * s, fy - 80 * s, fx + 10 * s, fy - 30 * s, fx - 6 * s, fy + 10 * s)
    c.stroke()

def main():
    s, c = surface(W, H)
    # Dusk sky.
    c.set_source(lin(c, 0, 0, 0, H, [(0, rgb(0x170c2e)), (0.45, rgb(0x3b1c5a)), (0.75, rgb(0x7a3a6a)), (1, rgb(0xc0603a))]))
    c.paint()
    for _ in range(90):
        c.set_source_rgba(1, 1, 1, random.uniform(0.2, 0.7))
        c.arc(random.uniform(0, W), random.uniform(0, H * 0.4), random.uniform(0.5, 1.3), 0, 6.3)
        c.fill()
    # Last light on the horizon.
    glow(c, 600, 330, 520, 0xff7a3a, 0.35)
    # Moon behind clouds.
    glow(c, 820, 110, 140, 0xd8c8ff, 0.35)
    c.set_source_rgba(*rgb(0xeee6ff))
    c.arc(820, 110, 34, 0, 6.3); c.fill()
    im = to_pil(s)
    def clouds(cc):
        random.seed(3)
        for _ in range(26):
            x, y = random.uniform(0, W), random.uniform(60, 230)
            cc.set_source_rgba(*rgb(random.choice([0x2a1640, 0x3d2256, 0x5a3070]), 0.55))
            cc.save(); cc.translate(x, y); cc.scale(random.uniform(90, 200), random.uniform(10, 24))
            cc.arc(0, 0, 1, 0, 6.3); cc.restore(); cc.fill()
    im = composite(im, blur_layer(clouds, W, H, 8))
    s2, d2 = from_pil(im); c2 = cairo.Context(s2)
    mountains(c2, 300, 90, rgb(0x3a2050), 1, 50)
    mountains(c2, 340, 70, rgb(0x26143a), 2, 36)
    fortress(c2, 820, 360, 0.95)
    dragon(c2, 600, 205, 1.0)
    mountains(c2, 400, 40, rgb(0x150b22), 4, 30)
    s2.flush()
    im = to_pil(s2)
    def mist(cc):
        cc.set_source(lin(cc, 0, 330, 0, 440, [(0, rgb(0x9a6aa0, 0)), (0.5, rgb(0x9a6aa0, 0.35)), (1, rgb(0x9a6aa0, 0))]))
        cc.rectangle(0, 330, W, 110); cc.fill()
        glow(cc, 820, 350, 120, 0xff9a3a, 0.45)
    im = composite(im, blur_layer(mist, W, H, 14), "add")
    s3, d3 = from_pil(im); c3 = cairo.Context(s3)
    # Foreground cliff and hero.
    c3.set_source_rgba(*rgb(0x07040c))
    c3.move_to(0, 420); c3.curve_to(120, 400, 260, 395, 360, 418); c3.curve_to(420, 430, 470, 450, 520, H); c3.line_to(0, H); c3.close_path(); c3.fill()
    hero(c3, 250, 410, 1.25)
    s3.flush()
    im = to_pil(s3)
    def swordglow(cc):
        glow(cc, 305, 380, 60, 0x9ac8ff, 0.8)
        glow(cc, 330, 405, 30, 0xffffff, 0.6)
    im = composite(im, blur_layer(swordglow, W, H, 6), "add")
    # Right side darker for text.
    s4, c4 = surface(W, H)
    c4.set_source(lin(c4, 0, 0, W, 0, [(0, rgb(0x0b0714, 0.05)), (0.45, rgb(0x0b0714, 0.25)), (1, rgb(0x0b0714, 0.8))]))
    c4.paint()
    im = composite(im, to_pil(s4))
    im = vignette(im, 0.45)
    im = grain(im, 5, 2)
    save(im, OUT + "/adventure.jpg", 78)

main()
