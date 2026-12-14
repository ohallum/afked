import math, random
import cairocffi as cairo
from PIL import Image, ImageFilter, ImageEnhance

def surface(w, h):
    s = cairo.ImageSurface(cairo.FORMAT_ARGB32, w, h)
    return s, cairo.Context(s)

def to_pil(s):
    w, h = s.get_width(), s.get_height()
    buf = bytes(s.get_data())
    im = Image.frombuffer("RGBA", (w, h), buf, "raw", "BGRA", 0, 1)
    return im.copy()

def from_pil(im):
    im = im.convert("RGBA")
    w, h = im.size
    data = bytearray(im.tobytes("raw", "BGRA"))
    s = cairo.ImageSurface.create_for_data(data, cairo.FORMAT_ARGB32, w, h)
    return s, data

def rgb(hexv, a=1.0):
    return ((hexv >> 16 & 255) / 255, (hexv >> 8 & 255) / 255, (hexv & 255) / 255, a)

def lin(ctx, x0, y0, x1, y1, stops):
    g = cairo.LinearGradient(x0, y0, x1, y1)
    for off, c in stops:
        g.add_color_stop_rgba(off, *c)
    return g

def rad(ctx, cx, cy, r, stops, r0=0):
    g = cairo.RadialGradient(cx, cy, r0, cx, cy, r)
    for off, c in stops:
        g.add_color_stop_rgba(off, *c)
    return g

def glow(ctx, cx, cy, r, col, a=0.6):
    ctx.set_source(rad(ctx, cx, cy, r, [(0, rgb(col, a)), (0.35, rgb(col, a * 0.45)), (1, rgb(col, 0))]))
    ctx.arc(cx, cy, r, 0, 2 * math.pi)
    ctx.fill()

def poly(ctx, pts):
    ctx.move_to(*pts[0])
    for p in pts[1:]:
        ctx.line_to(*p)
    ctx.close_path()

def blur_layer(draw_fn, w, h, radius):
    s, c = surface(w, h)
    draw_fn(c)
    im = to_pil(s).filter(ImageFilter.GaussianBlur(radius))
    return im

def composite(base, layer, mode="over"):
    if mode == "add":
        from PIL import ImageChops
        b = base.convert("RGB")
        l = Image.new("RGB", base.size, 0)
        l.paste(layer.convert("RGB"), mask=layer.split()[3])
        out = ImageChops.add(b, l)
        return out.convert("RGBA")
    out = base.copy()
    out.alpha_composite(layer)
    return out

def grain(im, amount=6, seed=1):
    random.seed(seed)
    w, h = im.size
    n = Image.effect_noise((w, h), amount * 4).convert("L")
    n = n.point(lambda v: 128 + (v - 128) * amount / 40)
    rgbim = im.convert("RGB")
    from PIL import ImageChops
    noise_rgb = Image.merge("RGB", (n, n, n))
    out = ImageChops.overlay(rgbim, noise_rgb)
    return Image.blend(rgbim, out, 0.25).convert("RGBA")

def vignette(im, strength=0.6):
    w, h = im.size
    s, c = surface(w, h)
    g = cairo.RadialGradient(w / 2, h / 2, min(w, h) * 0.2, w / 2, h / 2, max(w, h) * 0.75)
    g.add_color_stop_rgba(0, 0, 0, 0, 0)
    g.add_color_stop_rgba(1, 0, 0, 0, strength)
    c.set_source(g)
    c.paint()
    return composite(im, to_pil(s))

def save(im, path, q=80):
    im.convert("RGB").save(path, "JPEG", quality=q, optimize=True, progressive=True)
