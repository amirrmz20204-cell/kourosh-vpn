#!/usr/bin/env python3
"""Generate every app icon/logo from assets/logo.png (needs Pillow).

If assets/logo.png is missing, the official Lion and Sun emblem is downloaded
from the project download page. If that fails, a simple emblem is drawn.

Outputs:
  android/res/drawable/logo.png
  android/res/drawable/emblem_ir.png
  android/res/mipmap-{mdpi,hdpi,xhdpi,xxhdpi,xxxhdpi}/ic_launcher.png
  core/cmd/kourosh-win/logo.png
  core/cmd/kourosh-win/emblem_ir.png
"""
import os
import math
from PIL import Image, ImageDraw

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SRC = os.path.join(ROOT, "assets", "logo.png")
LOGO_URL = "https://kourosh-vpn-download-6hrrho-preview.freebuff.site/logo.png"


def fetch_logo():
    try:
        import urllib.request
        os.makedirs(os.path.dirname(SRC), exist_ok=True)
        req = urllib.request.Request(LOGO_URL, headers={"User-Agent": "kourosh-build/1.0"})
        with urllib.request.urlopen(req, timeout=20) as r:
            data = r.read()
        if data[:8] == b"\x89PNG\r\n\x1a\n":
            with open(SRC, "wb") as f:
                f.write(data)
            return True
    except Exception as e:
        print("logo download failed:", e)
    return False


def fallback_emblem(size=512):
    im = Image.new("RGB", (size, size), (11, 62, 32))
    d = ImageDraw.Draw(im)
    c = size / 2
    r = size * 0.46
    d.ellipse((c - r, c - r, c + r, c + r), fill=(15, 94, 48))
    d.ellipse((c - r, c - r, c + r, c + r), outline=(232, 193, 90), width=max(2, size // 60))
    return im


def emblem_ir(size=256):
    im = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    c = size / 2
    r = size * 0.46
    d.ellipse((c - r, c - r, c + r, c + r), fill=(19, 122, 58, 255))
    d.ellipse((c - r, c - r, c + r, c + r), outline=(255, 255, 255, 255), width=max(2, size // 60))
    for i in range(4):
        a = math.pi / 2 * i - math.pi / 4
        x = c + math.cos(a) * r * 0.18
        y = c + math.sin(a) * r * 0.18
        rr = r * 0.22
        d.ellipse((x - rr, y - rr, x + rr, y + rr), fill=(255, 255, 255, 255))
    d.ellipse((c - r * 0.12, c - r * 0.12, c + r * 0.12, c + r * 0.12), fill=(19, 122, 58, 255))
    d.rectangle((c - 3, c + r * 0.05, c + 3, c + r * 0.42), fill=(255, 255, 255, 255))
    return im


def circle(im, size):
    im = im.resize((size, size), Image.LANCZOS)
    mask = Image.new("L", (size, size), 0)
    ImageDraw.Draw(mask).ellipse((0, 0, size - 1, size - 1), fill=255)
    out = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    out.paste(im, (0, 0), mask)
    return out


def main():
    if not os.path.exists(SRC):
        fetch_logo()
    if os.path.exists(SRC):
        src = Image.open(SRC).convert("RGBA")
    else:
        src = fallback_emblem().convert("RGBA")
    for d, size in [("mdpi", 48), ("hdpi", 72), ("xhdpi", 96), ("xxhdpi", 144), ("xxxhdpi", 192)]:
        out = os.path.join(ROOT, "android", "res", "mipmap-" + d)
        os.makedirs(out, exist_ok=True)
        circle(src, size).save(os.path.join(out, "ic_launcher.png"))
    drawable = os.path.join(ROOT, "android", "res", "drawable")
    os.makedirs(drawable, exist_ok=True)
    circle(src, 256).save(os.path.join(drawable, "logo.png"))
    emblem_ir(256).save(os.path.join(drawable, "emblem_ir.png"))
    win = os.path.join(ROOT, "core", "cmd", "kourosh-win")
    os.makedirs(win, exist_ok=True)
    src.convert("RGB").save(os.path.join(win, "logo.png"), optimize=True)
    emblem_ir(128).convert("RGB").save(os.path.join(win, "emblem_ir.png"), optimize=True)
    print("icons generated")


if __name__ == "__main__":
    main()
