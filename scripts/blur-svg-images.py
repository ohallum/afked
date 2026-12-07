"""Blur every embedded raster image in an SVG (marketing shots: publisher
art and creator thumbnails belong to their owners)."""
import base64, re, subprocess, sys

src, dst = sys.argv[1], sys.argv[2]
s = open(src, encoding="utf-8").read()


def fix(m):
    raw = base64.b64decode(m.group(1))
    out = subprocess.run(["convert", "png:-", "-resize", "25%", "-blur", "0x6", "-resize", "400%", "png:-"],
                         input=raw, capture_output=True, check=True).stdout
    return "data:image/png;base64," + base64.b64encode(out).decode()


s = re.sub(r"data:image/png;base64,([A-Za-z0-9+/=]+)", fix, s)
open(dst, "w", encoding="utf-8").write(s)
