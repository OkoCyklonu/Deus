"""Klatki z PixelLab -> pasek animacji w skali i palecie kotka (tylko Pillow).

    python3 zrodla/grafika/klatki.py <folder_klatek> <nazwa> <folder_wyjściowy> [wysokość_kota]

<folder_klatek>: 0.png, 1.png, ... na jednakowym płótnie.
wysokość_kota: ile px miał kot z arkusza (382 px) po zmniejszeniu przed wysłaniem (domyślnie 200).
"""
import struct
import sys
from pathlib import Path
from PIL import Image, ImageFilter

ROOT = Path(__file__).resolve().parents[2]
v = struct.unpack('<48q', (ROOT / 'zrodla/grafika/palette.npy').read_bytes()[-384:])
PAL = [v[i:i + 3] for i in range(0, 48, 3)]
FUR, OLIVE = PAL[:13], PAL[13:]


def nearest(c):
    return min(FUR, key=lambda p: sum((a - b) ** 2 for a, b in zip(c, p)))


def leaf_mask(im):
    """Oliwkowe piksele liścia; generator osłabia zieleń, więc szukamy po proporcjach barw."""
    m = Image.new('L', im.size)
    m.putdata([255 if a and r < 165 and g > 35 and (g + 1) / (r + 1) > .76 and (b + 1) / (g + 1) < .79 else 0
               for r, g, b, a in im.getdata()])
    return m.filter(ImageFilter.MedianFilter(5)).filter(ImageFilter.MaxFilter(3))


def convert(path, scale):
    im = Image.open(path).convert('RGBA')
    size = (round(im.width * scale), round(im.height * scale))
    leaf = leaf_mask(im).resize(size, Image.BOX).load()
    im.putalpha(im.getchannel('A').filter(ImageFilter.MinFilter(3)))  # jasna obwódka
    sm = im.convert('RGBa').resize(size, Image.BOX).convert('RGBA')
    px = sm.load()
    for y in range(size[1]):
        for x in range(size[0]):
            r, g, b, a = px[x, y]
            if a <= 120:
                px[x, y] = (0, 0, 0, 0)
                continue
            if leaf[x, y] > 110:
                lum = (r + g + b) / 3
                c = OLIVE[0 if lum < 56 else 1 if lum < 80 else 2]
            else:
                c = nearest((r, g, b))
            px[x, y] = (*c, 255)
    return sm


if __name__ == '__main__':
    src, name, out = Path(sys.argv[1]), sys.argv[2], Path(sys.argv[3])
    cat = float(sys.argv[4]) if len(sys.argv) > 4 else 200
    files = sorted(src.glob('*.png'), key=lambda p: int(p.stem))
    frames = [convert(p, 96 / 465 * 382 / cat) for p in files]
    bb = [f.getbbox() for f in frames]
    box = (min(b[0] for b in bb) - 1, min(b[1] for b in bb) - 1,
           max(b[2] for b in bb) + 1, max(b[3] for b in bb))
    w, h = box[2] - box[0], box[3] - box[1]
    strip = Image.new('RGBA', (w * len(frames), h))
    for i, f in enumerate(frames):
        strip.paste(f.crop(box), (i * w, 0))
    out.mkdir(parents=True, exist_ok=True)
    strip.save(out / f'{name}_a.png')
    print(f'{name}: w={w} h={h} klatki={len(frames)}')
    print('  dol:', [b[3] - box[1] for b in bb])
    print('  srodek x klatki 0 wzgledem srodka paska:', (bb[0][0] + bb[0][2]) / 2 - box[0] - w / 2)
