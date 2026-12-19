"""Wycina pozę z arkusza w pełnej jakości (tylko Pillow), bez szachownicy.

    python3 zrodla/grafika/wytnij.py <nazwa_pozy> <plik_wyjściowy.png>
"""
import sys
from collections import deque
from pathlib import Path
from PIL import Image

ROOT = Path(__file__).resolve().parents[2]
NAMES = ['siedzi', 'spi', 'lewituje', 'lezy', 'czyta', 'zagladanie', 'macha', 'idzie', 'tylem']


def components(points):
    left = set(points)
    while left:
        s = left.pop()
        comp, st = [s], [s]
        while st:
            x, y = st.pop()
            for n in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
                if n in left:
                    left.remove(n)
                    comp.append(n)
                    st.append(n)
        yield comp


def defringe(im):
    """Zdejmuje jasną, szarawą obwódkę, która została po szachownicy."""
    p, (w, h) = im.load(), im.size
    for _ in range(5):
        kill = []
        for y in range(h):
            for x in range(w):
                r, g, b, a = p[x, y]
                if not a:
                    continue
                edge = any(not (0 <= x + i < w and 0 <= y + j < h) or not p[x + i, y + j][3]
                           for i, j in ((1, 0), (-1, 0), (0, 1), (0, -1)))
                # futro i dym są ciepłe (r-b duże); resztki tła są jasne i prawie szare
                if edge and (r + g + b) / 3 > 120 and r - b < 45:
                    kill.append((x, y))
        for q in kill:
            p[q] = (0, 0, 0, 0)
        if not kill:
            break
    edge = [(x, y) for y in range(h) for x in range(w) if p[x, y][3] and
            any(not (0 <= x + i < w and 0 <= y + j < h) or not p[x + i, y + j][3]
                for i, j in ((1, 0), (-1, 0), (0, 1), (0, -1)))]
    for q in edge:  # ostatni, wymieszany z tłem piksel
        p[q] = (0, 0, 0, 0)


def cut(name):
    im = Image.open(ROOT / 'koncepty/koncept_4_arkusz_poz.png').convert('RGBA')
    W, H = im.size
    p = im.load()
    light = [(x, y) for y in range(H) for x in range(W)
             if min(p[x, y][:3]) > 185 and max(p[x, y][:3]) - min(p[x, y][:3]) < 14]
    for comp in components(light):  # tło + prześwity; najmniejsze (błysk w oku) zostają
        if len(comp) > 14 or any(x in (0, W - 1) or y in (0, H - 1) for x, y in comp):
            for q in comp:
                p[q] = (0, 0, 0, 0)
    r, c = divmod(NAMES.index(name), 3)
    best = []
    for comp in components([(x, y) for y in range(H) for x in range(W) if p[x, y][3]]):
        xs, ys = [q[0] for q in comp], [q[1] for q in comp]
        cell = ((min(ys) + max(ys)) / 2 // (H / 3), (min(xs) + max(xs)) / 2 // (W / 3))
        if cell == (r, c) and len(comp) > len(best):
            best = comp
    out = Image.new('RGBA', im.size)
    o = out.load()
    for q in best:
        o[q] = p[q]
    defringe(out)
    return out.crop(out.getbbox())


if __name__ == '__main__':
    im = cut(sys.argv[1])
    im.save(sys.argv[2])
    print(sys.argv[1], im.size)
