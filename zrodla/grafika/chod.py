"""Chód: 8 klatek z PixelLab (256 px) -> pasek w skali i palecie kotka.

Wymaga tylko Pillow. Uruchom z głównego folderu projektu:
    python3 zrodla/grafika/chod.py <folder_wyjściowy>
"""
import struct
import sys
from pathlib import Path
from PIL import Image, ImageFilter

ROOT = Path(__file__).resolve().parents[2]
SRC = ROOT / 'pixel-art/chod-pixellab/klatki'
OUT = Path(sys.argv[1])
N = 8
# arkusz -> 96/465; klatki były wcześniej zmniejszone z 382 do 228 px wysokości
SCALE = (96 / 465) * (382 / 228)
SIZE = round(256 * SCALE)
# przesunięcie liścia względem klatki 0 (generator zgubił jego zieleń)
LEAF = (102.5, 166.5, 10.0, 8.5)
LEAF_SHIFT = [(0, 0), (-2, 3), (2, 3), (6, 1), (10, 3), (12, 5), (8, 3), (4, 0)]

raw = (ROOT / 'zrodla/grafika/palette.npy').read_bytes()[-384:]
v = struct.unpack('<48q', raw)
PAL = [v[i:i + 3] for i in range(0, 48, 3)]
FUR, OLIVE = PAL[:13], PAL[13:]


def nearest(c):
    return min(FUR, key=lambda p: sum((a - b) ** 2 for a, b in zip(c, p)))


def convert(i):
    im = Image.open(SRC / f'{i}.png').convert('RGBA')
    im.putalpha(im.getchannel('A').filter(ImageFilter.MinFilter(3)))  # jasna obwódka
    sm = im.convert('RGBa').resize((SIZE, SIZE), Image.BOX).convert('RGBA')
    px = sm.load()
    cx, cy, rx, ry = LEAF
    cx, cy = cx + LEAF_SHIFT[i][0], cy + LEAF_SHIFT[i][1]
    for y in range(SIZE):
        for x in range(SIZE):
            r, g, b, a = px[x, y]
            if a <= 120:
                px[x, y] = (0, 0, 0, 0)
                continue
            u, w = ((x + .5) / SCALE - cx) / rx, ((y + .5) / SCALE - cy) / ry
            if u * u + w * w <= 1:
                lum = (r + g + b) / 3
                c = OLIVE[0 if lum < 62 else 1 if lum < 92 else 2]
            else:
                c = nearest((r, g, b))
            px[x, y] = (*c, 255)
    return sm


frames = [convert(i) for i in range(N)]
boxes = [f.getbbox() for f in frames]
box = (min(b[0] for b in boxes) - 1, min(b[1] for b in boxes) - 1,
       max(b[2] for b in boxes) + 1, max(b[3] for b in boxes))
w, h = box[2] - box[0], box[3] - box[1]
strip = Image.new('RGBA', (w * N, h))
for i, f in enumerate(frames):
    strip.paste(f.crop(box), (i * w, 0))

# --- mruganie (wariant b): oczy w układzie klatki 0, głowa buja się o 1 px
EYES = [(15, 29, 26, 38), (4, 26, 8, 34)]
HEAD_DY = [0, 1, 0, -1, 0, 1, 0, -1]
LIDS = {4: 'half', 5: 'closed', 6: 'half'}
LID = (74, 54, 47)
LASH = (40, 27, 26)


def blink(im, i):
    im = im.copy()
    px = im.load()
    for x0, y0, x1, y1 in EYES:
        y0, y1 = y0 + HEAD_DY[i], y1 + HEAD_DY[i]
        cx, cy = (x0 + x1) / 2, (y0 + y1) / 2
        rx, ry = (x1 - x0) / 2 + .5, (y1 - y0) / 2 + .5
        half = LIDS[i] == 'half'
        for x in range(x0, x1 + 1):
            u = (x - cx) / rx
            lash = round(cy if half else cy + 1.2 + 2 * (1 - u * u))
            for y in range(y0, lash + 1 if half else y1 + 1):
                if u * u + ((y - cy) / ry) ** 2 <= 1 and px[x, y][3]:
                    px[x, y] = (*LID, 255)
            if abs(u) <= .95 and px[x, lash][3]:
                px[x, lash] = (*LASH, 255)
    return im


strip_b = strip.copy()
for i in LIDS:
    strip_b.paste(blink(strip.crop((i * w, 0, i * w + w, h)), i), (i * w, 0))
OUT.mkdir(parents=True, exist_ok=True)
strip.save(OUT / 'idzie_a.png')
strip_b.save(OUT / 'idzie_b.png')
print(f'w={w} h={h} klatki={N} dol_klatek={[b[3] for b in boxes]}')
