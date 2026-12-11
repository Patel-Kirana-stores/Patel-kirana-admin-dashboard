"""Draws the Patel Kirana Stores logo mark (DESIGN.md §2).

A shopfront under a striped saffron-and-cream awning, with an arched door,
on a brand-brown tile. One geometry, two outputs:

    python scripts/appicon.py apps/desktop/build/appicon.png apps/desktop/frontend/src/assets/logo-mark.svg

Then regenerate the Windows .ico:
    cd apps/desktop && wails3 task common:generate:icons
Needs Pillow. The mark has no letters: the name is always set beside it.
"""

import sys

from PIL import Image, ImageChops, ImageDraw

GRID = 64  # design grid: 64 x 64 units

TILE_TOP = "#8E5A39"  # gradient, top-left → bottom-right, around brand-650
TILE_BOTTOM = "#6C4029"
SAFFRON = "#E89A2C"
CREAM = "#FFF3E2"
WALL = "#FFF8EE"
WINDOW = "#EAD7C5"
DOOR = "#6C4029"

TILE_RADIUS = 14
AWNING = (11, 53, 13, 23)  # left, right, top, bottom of the band
STRIPES = 6
BODY = (15, 29, 49, 51)
WINDOWS = [(19, 35, 24.5, 41), (39.5, 35, 45, 41)]
DOOR_BOX = (27, 36, 37, 51)  # arch radius = half the width
GROUND = (11, 51, 53, 54)


def stripes():
    """Yields (x0, x1, colour) for each awning stripe."""
    left, right, _, _ = AWNING
    w = (right - left) / STRIPES
    for i in range(STRIPES):
        yield left + i * w, left + (i + 1) * w, SAFFRON if i % 2 == 0 else CREAM


def svg() -> str:
    left, right, top, bottom = AWNING
    parts = [
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">',
        '<defs><linearGradient id="t" x1="0" y1="0" x2="1" y2="1">'
        f'<stop offset="0" stop-color="{TILE_TOP}"/><stop offset="1" stop-color="{TILE_BOTTOM}"/>'
        "</linearGradient></defs>",
        f'<rect width="64" height="64" rx="{TILE_RADIUS}" fill="url(#t)"/>',
    ]
    for x0, x1, c in stripes():
        r = (x1 - x0) / 2
        parts.append(f'<rect x="{x0:g}" y="{top}" width="{x1 - x0:g}" height="{bottom - top}" fill="{c}"/>')
        parts.append(f'<circle cx="{x0 + r:g}" cy="{bottom}" r="{r:g}" fill="{c}"/>')
    parts.append(f'<rect x="{left}" y="{top - 2}" width="{right - left}" height="3" rx="1.5" fill="{CREAM}"/>')
    bx0, by0, bx1, by1 = BODY
    parts.append(f'<rect x="{bx0}" y="{by0}" width="{bx1 - bx0}" height="{by1 - by0}" rx="1.5" fill="{WALL}"/>')
    for x0, y0, x1, y1 in WINDOWS:
        parts.append(f'<rect x="{x0:g}" y="{y0}" width="{x1 - x0:g}" height="{y1 - y0}" rx="1.2" fill="{WINDOW}"/>')
    dx0, dy0, dx1, dy1 = DOOR_BOX
    r = (dx1 - dx0) / 2
    parts.append(
        f'<path d="M{dx0} {dy1}V{dy0}a{r:g} {r:g} 0 0 1 {dx1 - dx0} 0V{dy1}z" fill="{DOOR}"/>'
    )
    gx0, gy0, gx1, gy1 = GROUND
    parts.append(f'<rect x="{gx0}" y="{gy0}" width="{gx1 - gx0}" height="{gy1 - gy0}" rx="1.5" fill="{CREAM}"/>')
    parts.append("</svg>")
    return "\n".join(parts) + "\n"


def png(path: str, size: int = 1024, scale: int = 4) -> None:
    s = size * scale
    u = s / GRID

    def box(b):
        return [b[0] * u, b[1] * u, b[2] * u, b[3] * u]

    # Tile: diagonal gradient masked by a rounded square.
    v = Image.linear_gradient("L")  # 0 at the top, 255 at the bottom
    grad = ImageChops.add(v, v.rotate(90), scale=2.0).resize((s, s))
    top = Image.new("RGBA", (s, s), TILE_TOP)
    tile = Image.composite(Image.new("RGBA", (s, s), TILE_BOTTOM), top, grad)
    mask = Image.new("L", (s, s), 0)
    ImageDraw.Draw(mask).rounded_rectangle([0, 0, s - 1, s - 1], radius=TILE_RADIUS * u, fill=255)
    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    img.paste(tile, (0, 0), mask)
    d = ImageDraw.Draw(img)

    left, right, top_y, bottom = AWNING
    for x0, x1, c in stripes():
        r = (x1 - x0) / 2
        d.rectangle(box((x0, top_y, x1, bottom)), fill=c)
        d.ellipse(box((x0, bottom - r, x1, bottom + r)), fill=c)
    d.rounded_rectangle(box((left, top_y - 2, right, top_y + 1)), radius=1.5 * u, fill=CREAM)
    d.rounded_rectangle(box(BODY), radius=1.5 * u, fill=WALL)
    for w in WINDOWS:
        d.rounded_rectangle(box(w), radius=1.2 * u, fill=WINDOW)
    dx0, dy0, dx1, dy1 = DOOR_BOX
    r = (dx1 - dx0) / 2
    d.rectangle(box((dx0, dy0, dx1, dy1)), fill=DOOR)
    d.ellipse(box((dx0, dy0 - r, dx1, dy0 + r)), fill=DOOR)
    d.rounded_rectangle(box(GROUND), radius=1.5 * u, fill=CREAM)

    img.resize((size, size), Image.LANCZOS).save(path)


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit("usage: appicon.py OUTPUT.png OUTPUT.svg")
    png(sys.argv[1])
    with open(sys.argv[2], "w", encoding="utf-8", newline="\n") as f:
        f.write(svg())
