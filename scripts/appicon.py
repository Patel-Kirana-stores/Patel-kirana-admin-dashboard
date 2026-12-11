"""Draws the app icon: a white shopfront on darkest brown (DESIGN.md §2-3).

Usage (from the repo root):
    python scripts/appicon.py apps/desktop/build/appicon.png
Then regenerate the Windows .ico:
    cd apps/desktop && wails3 task common:generate:icons
Needs Pillow. The icon has no letters: "PKS" is never shown to users.
"""

import sys

from PIL import Image, ImageDraw

BROWN = (0x24, 0x15, 0x0D, 255)
WHITE = (255, 255, 255, 255)
SIZE = 1024
SCALE = 4  # draw large, then downsample for smooth edges


def draw(path: str) -> None:
    s = SIZE * SCALE
    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    u = s / 32  # design grid: 32 x 32 units

    d.rounded_rectangle([0, 0, s - 1, s - 1], radius=7 * u, fill=BROWN)

    # Awning: a bar with five scallops hanging below it.
    left, right, top = 6 * u, 26 * u, 8 * u
    d.rectangle([left, top, right, top + 3 * u], fill=WHITE)
    width = (right - left) / 5
    for i in range(5):
        x0 = left + i * width
        d.pieslice([x0, top + 1 * u, x0 + width, top + 1 * u + width], 0, 180, fill=WHITE)

    # Shop body outline and door.
    stroke = 1.6 * u
    body = [7.5 * u, 15 * u, 24.5 * u, 25 * u]
    d.rectangle(body, outline=WHITE, width=round(stroke))
    d.rectangle([13.5 * u, 18.5 * u, 18.5 * u, 25 * u], fill=WHITE)

    img.resize((SIZE, SIZE), Image.LANCZOS).save(path)


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: appicon.py OUTPUT.png")
    draw(sys.argv[1])
