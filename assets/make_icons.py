#!/usr/bin/env python3
"""Generate every app icon/logo from assets/logo.png (needs Pillow).

If assets/logo.png is missing, the official Lion and Sun emblem is downloaded
from the project download page. If that fails, a simple emblem (sun with rays
on a green disc with the Iranian flag colours) is drawn as a fallback.

Outputs:
  android/res/drawable/logo.png
  android/res/mipmap-{mdpi,hdpi,xhdpi,xxhdpi,xxxhdpi}/ic_launcher.png
  core/cmd/kourosh-win/logo.png
"""
import math
import os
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
    d.arc((c - r * 0.88, c - r * 0.88, c + r * 0.88, c + r * 0.88), 25, 155, fill=(218, 0, 0), width=max(3, size // 45))
    d.arc((c - r * 0.8, c - r * 0.8, c + r * 0.8, c + r * 0.8), 25, 155, fill=(255, 255, 255), width=max(3, size // 60))
    for i in range(24):
        a = 2 * math.pi * i / 24
        x1, y1 = c + math.cos(a) * r * 0.42, c - r * 0.05 + math.sin(a) * r * 0.42
        x2, y2 = c + math.cos(a) * r * 0.72, c - r * 0.05 + math.sin(a) * r * 0.72
        d.line((x1, y1, x2, y2), fill=(245, 190, 40), width=max(2, size // 55))
    sr = r * 0.34
    d.ellipse((c - sr, c - r * 0.05 - sr, c + sr, c - r * 0.05 + sr), fill=(245, 190, 40), outline=(150, 90, 10), width=max(2, size // 80))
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
    win = os.path.join(ROOT, "core", "cmd", "kourosh-win")
    os.makedirs(win, exist_ok=True)
    src.convert("RGB").save(os.path.join(win, "logo.png"), optimize=True)
    print("icons generated")


if __name__ == "__main__":
    main()
