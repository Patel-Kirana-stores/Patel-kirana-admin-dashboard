"""Draws the Patel Kirana Stores logo mark (DESIGN.md §2).

A "PK" monogram in white on a flat brand-brown tile. The letters are drawn
from plain shapes (no font), so the mark is ours and renders the same in
every output. One geometry, two outputs:

    python scripts/appicon.py apps/desktop/build/appicon.png apps/desktop/frontend/src/assets/logo-mark.svg

Then regenerate the Windows .ico:
    cd apps/desktop && wails3 task common:generate:icons
Needs Pillow.
"""

import sys

from PIL import Image, ImageDraw

GRID = 64  # design grid: 64 x 64 units
TILE = "#3D2416"  # brand-700
INK = "#FFFFFF"
TILE_RADIUS = 14
DX = -1.25  # centres the pair of letters on the tile

# Shapes in drawing order: (kind, colour, geometry).
#   rect: (x0, y0, x1, y1)   poly: [(x, y), ...]   half: (cx, cy, r) right half-disc
SHAPES = [
    # P: stem, then the bowl (a "D" in ink with its counter cut out in tile colour)
    ("rect", INK, (12, 17, 18, 47)),
    ("rect", INK, (18, 17, 23, 36)),
    ("half", INK, (23, 26.5, 9.5)),
    ("rect", TILE, (18, 23, 23, 30)),
    ("half", TILE, (23, 26.5, 3.5)),
    # K: stem, upper arm, lower leg (edges of each stroke are parallel)
    ("rect", INK, (36, 17, 42, 47)),
    ("poly", INK, [(42, 26.5), (46.75, 17), (53.75, 17), (42, 40.5)]),
    ("poly", INK, [(42.5, 39.5), (46.36, 32.68), (54.5, 47), (47, 47)]),
]


def _x(x: float) -> float:
    return x + DX


def svg() -> str:
    parts = [
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">',
        f'<rect width="64" height="64" rx="{TILE_RADIUS}" fill="{TILE}"/>',
    ]
    for kind, colour, g in SHAPES:
        if kind == "rect":
            x0, y0, x1, y1 = g
            parts.append(f'<rect x="{_x(x0):g}" y="{y0:g}" width="{x1 - x0:g}" height="{y1 - y0:g}" fill="{colour}"/>')
        elif kind == "half":
            cx, cy, r = g
            parts.append(
                f'<path d="M{_x(cx):g} {cy - r:g}a{r:g} {r:g} 0 0 1 0 {2 * r:g}z" fill="{colour}"/>'
            )
        else:
            pts = " ".join(f"{_x(x):g},{y:g}" for x, y in g)
            parts.append(f'<polygon points="{pts}" fill="{colour}"/>')
    parts.append("</svg>")
    return "\n".join(parts) + "\n"


def png(path: str, size: int = 1024, scale: int = 4) -> None:
    s = size * scale
    u = s / GRID
    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([0, 0, s - 1, s - 1], radius=TILE_RADIUS * u, fill=TILE)
    for kind, colour, g in SHAPES:
        if kind == "rect":
            x0, y0, x1, y1 = g
            d.rectangle([_x(x0) * u, y0 * u, _x(x1) * u, y1 * u], fill=colour)
        elif kind == "half":
            cx, cy, r = g
            d.pieslice([(_x(cx) - r) * u, (cy - r) * u, (_x(cx) + r) * u, (cy + r) * u], -90, 90, fill=colour)
        else:
            d.polygon([(_x(x) * u, y * u) for x, y in g], fill=colour)
    img.resize((size, size), Image.LANCZOS).save(path)


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit("usage: appicon.py OUTPUT.png OUTPUT.svg")
    png(sys.argv[1])
    with open(sys.argv[2], "w", encoding="utf-8", newline="\n") as f:
        f.write(svg())
