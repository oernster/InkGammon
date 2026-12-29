"""Makes the wooden look's pictures from numbers alone: the board, a checker of each side, both seen from the rim and a blank die.

    python -m pip install numpy pillow
    python tools/looks.py

They are written to internal/ui/look/art. The other two looks are drawn by the app itself.
"""

from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw, ImageFilter

OUT = Path(__file__).resolve().parents[1] / "internal/ui/look/art"
W, H = 1530, 1300  # the board on the page, the same both ways
EDGE, POINT, BAR = 44, 104, 90
LEFT, RIGHT = EDGE, EDGE + 6 * POINT + BAR  # where the two halves begin
TRAY = RIGHT + 6 * POINT + 12  # the tray for checkers borne off
TALL = 520  # a point's height
K = 2  # drawn twice as large, then made smaller for smooth edges
N = 420  # a checker as it is made
CHECKER, RIM, BLOCK = 200, (172, 48), 220  # as they are kept
QUALITY = 93
DARK, PALE = ((58, 28, 18), (104, 58, 38)), ((214, 172, 110), (242, 212, 160))
RING, DOT = (232, 204, 156), (92, 42, 24)


def smooth(rng, h, w, sy, sx):
    """soft noise, longer in one direction than the other"""
    small = rng.random((max(3, h // sy), max(3, w // sx)))
    im = Image.fromarray((small * 255).astype("uint8")).resize((w, h), Image.BICUBIC)
    return np.asarray(im, float) / 255


def wood(w, h, dark, light, seed, rings, upright=False):
    if upright:
        return wood(h, w, dark, light, seed, rings).transpose(Image.ROTATE_90)
    rng = np.random.default_rng(seed)
    y = np.linspace(0, h / 420, h)[:, None]
    bend = smooth(rng, h, w, 160, 700) * 1.1 + smooth(rng, h, w, 60, 420) * 0.25
    ring = (np.sin((y + bend) * rings * 2) + 1) / 2
    fine = smooth(rng, h, w, 2, 130)
    pore = (smooth(rng, h, w, 2, 34) > 0.74) * 0.22
    broad = 0.25 * (smooth(rng, h, w, 200, 500) - 0.5)
    v = 0.25 + 0.42 * ring**1.5 + 0.42 * (fine - 0.5) - pore + broad
    v = np.clip(v, 0, 1)[..., None]
    a, b = np.array(dark, float), np.array(light, float)
    return Image.fromarray((a + (b - a) * v).astype("uint8"))


def turned(base, outer, inner, colour):
    """a turned checker: a raised rim, a flat face with an inlay, light from the upper left"""
    y, x = np.mgrid[0:N, 0:N]
    x, y = (x - N / 2 + 0.5) / N, (y - N / 2 + 0.5) / N
    d = np.hypot(x, y)
    away = np.where(d > 0, d, 1)
    slope = 1.7 * np.exp(-(((d - 0.485) / 0.022) ** 2))
    slope -= 0.8 * np.exp(-(((d - 0.40) / 0.012) ** 2))
    light = slope * -(x + 1.25 * y) / away * 0.5 - 0.12 * (x + y)
    out = np.asarray(base, float) * (1 + light[..., None])
    im = Image.fromarray(np.clip(out, 0, 255).astype("uint8")).convert("RGBA")
    c, r = N / 2, outer * N
    place = [c - r, c - r, c + r, c + r]
    if inner:
        ImageDraw.Draw(im).ellipse(place, None, colour, round((outer - inner) * N))
    else:
        ImageDraw.Draw(im).ellipse(place, colour)
    a = np.clip((0.49 - d) * N, 0, 1) * 255
    im.putalpha(Image.fromarray(a.astype("uint8")))
    return im.resize((CHECKER, CHECKER), Image.LANCZOS)


def rim(tones, seed, line):
    """a checker borne off, seen from its rim"""
    w, h = 340, 88
    im = wood(w, h, *tones, seed, 6).convert("RGBA")
    d = ImageDraw.Draw(im)
    d.rectangle([0, 0, w, 10], (255, 255, 255, 60))
    d.line([(0, h / 2), (w, h / 2)], line, 10)
    d.rounded_rectangle([1, 1, w - 2, h - 2], 14, None, (20, 10, 6), 7)
    return im.resize(RIM, Image.LANCZOS)


def block():
    """a die without its pips, the cube as well"""
    n = 240
    im = Image.new("RGBA", (n, n), (0, 0, 0, 0))
    g = np.linspace(1.06, 0.88, n)
    shade = ((g[:, None] + g[None, :]) / 2)[..., None]
    face = np.clip(np.array((246, 236, 208))[None, None] * shade, 0, 255)
    box = [4, 4, n - 5, n - 5]
    m = Image.new("L", (n, n), 0)
    ImageDraw.Draw(m).rounded_rectangle(box, 42, 255)
    im.paste(Image.fromarray(face.astype("uint8")), mask=m)
    ImageDraw.Draw(im).rounded_rectangle(box, 42, None, (110, 84, 50), 6)
    return im.resize((BLOCK, BLOCK), Image.LANCZOS)


def point(column, top):
    """the triangle of a column, 0 to 11 from the left"""
    x = (LEFT if column < 6 else RIGHT) + (column % 6) * POINT
    base, tip = (EDGE, EDGE + TALL) if top else (H - EDGE, H - EDGE - TALL)
    return [((x + 3) * K, base * K), ((x + POINT - 3) * K, base * K), ((x + POINT / 2) * K, tip * K)]


def board():
    """the empty board without its numbers"""
    size, dark = (W * K, H * K), (34, 14, 8)
    halves = [
        (LEFT, EDGE, LEFT + 6 * POINT, H - EDGE),
        (RIGHT, EDGE, RIGHT + 6 * POINT, H - EDGE),
        (TRAY, EDGE, W - EDGE, H - EDGE),
    ]
    im = wood(*size, (66, 28, 16), (122, 62, 36), 3, 7)
    sunk = Image.new("L", size, 0)
    for box in halves:
        ImageDraw.Draw(sunk).rectangle([v * K for v in box], 255)
    field = wood(*size, (176, 112, 60), (214, 154, 94), 12, 5)
    red = wood(*size, (92, 14, 24), (132, 30, 40), 21, 6, True)
    pale = wood(*size, (222, 184, 124), (244, 216, 166), 22, 6, True)
    for top in (True, False):
        for c in range(12):
            m = Image.new("L", size, 0)
            ImageDraw.Draw(m).polygon(point(c, top), 255)
            tone = red if (c + top) % 2 == 0 else pale
            field.paste(tone, mask=m.filter(ImageFilter.GaussianBlur(1)))
    # the wall's shadow falls into the box from the upper left
    lit = Image.new("L", size, 0)
    for a, b, c, e in halves:
        ImageDraw.Draw(lit).rectangle([(a + 9) * K, (b + 11) * K, (c + 20) * K, (e + 20) * K], 255)
    shade = Image.blend(field, Image.new("RGB", size, (30, 12, 6)), 0.55)
    shade.paste(field, mask=lit.filter(ImageFilter.GaussianBlur(8 * K)))
    im.paste(shade, mask=sunk)
    d = ImageDraw.Draw(im)
    for a, b, c, e in halves:
        d.rectangle([(a - 2) * K, (b - 2) * K, (c + 2) * K, (e + 2) * K], None, dark, 3 * K)
    d.rectangle([2, 2, size[0] - 3, size[1] - 3], None, dark, 4 * K)
    brass, line, screw = (186, 142, 62), (90, 62, 20), (110, 78, 28)
    x = LEFT + 6 * POINT + BAR / 2
    for y in (300, 1000):  # the hinges on the bar
        d.rounded_rectangle([(x - 26) * K, (y - 44) * K, (x + 26) * K, (y + 44) * K], 6 * K, brass, line, 2 * K)
        d.line([(x * K, (y - 44) * K), (x * K, (y + 44) * K)], line, 4 * K)
        for a in (-14, 14):
            for b in (-28, 28):
                d.ellipse([(x + a - 5) * K, (y + b - 5) * K, (x + a + 5) * K, (y + b + 5) * K], screw)
    return im.resize((W, H), Image.LANCZOS)


if __name__ == "__main__":
    OUT.mkdir(parents=True, exist_ok=True)
    turned(wood(N, N, *DARK, 5, 8), 0.30, 0.262, RING).save(OUT / "dark.png", optimize=True)
    turned(wood(N, N, *PALE, 9, 8), 0.13, 0, DOT).save(OUT / "pale.png", optimize=True)
    rim(DARK, 7, RING).save(OUT / "dark-rim.png", optimize=True)
    rim(PALE, 8, DOT).save(OUT / "pale-rim.png", optimize=True)
    block().save(OUT / "block.png", optimize=True)
    board().save(OUT / "board.jpg", quality=QUALITY)
