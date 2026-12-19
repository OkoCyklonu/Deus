"""Składa wszystkie animacje jednorazowe z klatek PixelLab i wpisuje je do anims.json.

    python3 zrodla/grafika/zbuduj_paski.py

Pierwsza i ostatnia klatka są podmieniane na dokładną pozę spoczynkową (siedzi, spi, stoi),
żeby przejścia nie skakały. Pola "in"/"out" mówią, o ile pikseli sztuki poza początkowa
i końcowa leżą od środka paska; program przesuwa o tyle okno.
"""
import json
from pathlib import Path
from PIL import Image, ImageFilter
from klatki import ROOT, FUR, OLIVE, leaf_mask, nearest

ART = ROOT / 'pixel-art'
ASSETS = ROOT / 'zrodla/program/assets'
CW, CH = 512, 256              # wspólne płótno; 512 -> 202, 256 -> 101 px sztuki
OX = 128
TONGUE, MOUTH = (196, 98, 92), (70, 24, 28)

STOI = ART / 'stoi-pixellab/stoi_baza.png'
ZAS = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12]
ZAS_DY = {2: 2, 3: 12, 4: 22, 5: 24, 6: 10, 7: -2, 8: -3, 9: -3, 10: -2, 11: -1}  # kot unosił się nad podłogę
MYJE = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16]
WST = list(range(9))
ANIMS = {
    'przeciaga': dict(src='przeciaganie-pixellab/klatki', seq=list(range(17)), a='stoi', b='stoi',
                      ms=[200, 130, 130, 130, 170] + [200] * 7 + [170, 130, 130, 130, 300]),
    'staje': dict(src='stoi-pixellab/zatrzymanie', seq=list(range(9)), dx=26, dy={i: -3 for i in range(1, 9)}, a='idzie', b='stoi',
                  ms=[110, 110, 110, 110, 110, 110, 110, 110, 250]),
    'wstaje': dict(src='wstaje-pixellab/klatki', seq=WST, a='siedzi', b='stoi',
                   ms=[130, 130, 110, 110, 110, 120, 120, 120, 250]),
    'siada': dict(src='wstaje-pixellab/klatki', seq=WST[::-1], a='stoi', b='siedzi',
                  ms=[200, 120, 120, 120, 110, 110, 110, 130, 130]),
    'ziewa': dict(src='ziewa-pixellab/klatki', seq=list(range(9)), a='siedzi', b='siedzi', mouth=True,
                  ms=[150, 220, 150, 240, 300, 300, 220, 260, 150]),
    'zasypia': dict(src='zasypia-pixellab/klatki', seq=ZAS, dy=ZAS_DY, a='siedzi', b='spi',
                    ms=[200, 260, 420, 420, 220, 170, 130, 130, 150, 180, 200, 220, 300]),
    'budzi': dict(src='zasypia-pixellab/klatki', seq=ZAS[::-1], dy=ZAS_DY, a='spi', b='siedzi',
                  ms=[250, 160, 150, 130, 110, 110, 110, 130, 160, 260, 260, 180, 150]),
    'myje': dict(src='myje-pixellab/klatki', seq=MYJE[:10] + MYJE[2:], a='siedzi', b='siedzi', mouth=True,
                 ms=[150, 150] + [190] * 16 + [170] * 4 + [160, 160, 160]),
}

# Generator gubi zieleń liścia: środek i promienie (x, y, rx, ry) na surowej klatce.
def _r(c, rx, ry):
    return {i: (x, y, rx, ry) for i, (x, y) in c.items()}


_WST = {1: (125, 188, 13, 10), **_r({2: (124.5, 186), 3: (125.5, 189.5), 4: (127, 182), 5: (126.5, 179.5),
                                    6: (126.5, 176)}, 11.5, 10)}
_ZAS = {**_r({1: (142, 191.5), 2: (141.5, 191.5), 3: (138, 190), 4: (130, 188)}, 14, 11.5), 5: (127, 182, 9, 8)}
LEAF = {
    'staje': _r({1: (120, 181), 2: (114.5, 181.5), 3: (108.5, 180), 4: (102.5, 178), 5: (98.5, 178), 6: (99, 178),
                 7: (99, 178)}, 10.5, 10.5),
    'wstaje': _WST, 'siada': _WST, 'zasypia': _ZAS, 'budzi': _ZAS,
    'ziewa': _r({1: (143.5, 191), 2: (144, 190), 3: (145, 189), 4: (145, 189), 5: (145, 189), 6: (144.5, 189),
                 7: (144, 191)}, 14, 12),
    'myje': _r({**{i: (139.5, 184) for i in range(2, 14)}, 14: (139, 185.5), 15: (141.5, 190)}, 14.5, 12.5),
}


def paint_leaf(im, box):
    cx, cy, rx, ry = box[0], box[1], box[2] * .84, box[3] * .84
    px = im.load()
    for y in range(int(cy - ry), int(cy + ry) + 2):
        for x in range(int(cx - rx), int(cx + rx) + 2):
            r, g, b, a = px[x, y]
            if a and ((x - cx) / rx) ** 2 + ((y - cy) / ry) ** 2 <= 1 and 36 < (r + g + b) / 3 < 112:
                px[x, y] = (r, round(r * .95), round(r * .55), a)


def clean(im, least=60):
    """Usuwa pyłki: oderwane plamki mniejsze niż `least` pikseli."""
    px, (w, h) = im.load(), im.size
    left = {(x, y) for y in range(h) for x in range(w) if px[x, y][3]}
    while left:
        s = left.pop()
        comp, st = [s], [s]
        while st:
            x, y = st.pop()
            for n in ((x+1, y), (x-1, y), (x, y+1), (x, y-1), (x+1, y+1), (x-1, y-1), (x+1, y-1), (x-1, y+1)):
                if n in left:
                    left.remove(n)
                    comp.append(n)
                    st.append(n)
        if len(comp) < least:
            for q in comp:
                px[q] = (0, 0, 0, 0)


def mask(im, test):
    m = Image.new('L', im.size)
    m.putdata([255 if q[3] and test(*q[:3]) else 0 for q in im.getdata()])
    return m.resize((202, 101), Image.BOX).load()


def convert(path, dx=0, dy=0, mouth=False, leafbox=None):
    src = Image.open(path).convert('RGBA')
    clean(src)
    if leafbox:
        paint_leaf(src, leafbox)
    im = Image.new('RGBA', (CW, CH))
    im.paste(src, (OX + dx, dy))
    leaf = leaf_mask(im).resize((202, 101), Image.BOX).load()
    red = mask(im, lambda r, g, b: r > 130 and r - g > 70) if mouth else None
    dark = mask(im, lambda r, g, b: r < 130 and r - g > 26 and g < 32) if mouth else None
    im.putalpha(im.getchannel('A').filter(ImageFilter.MinFilter(3)))
    sm = im.convert('RGBa').resize((202, 101), Image.BOX).convert('RGBA')
    px = sm.load()
    for y in range(101):
        for x in range(202):
            r, g, b, a = px[x, y]
            if a <= 120:
                px[x, y] = (0, 0, 0, 0)
                continue
            if mouth and red[x, y] > 110:
                c = TONGUE
            elif mouth and dark[x, y] > 110:
                c = MOUTH
            elif leaf[x, y] > 110:
                lum = (r + g + b) / 3
                c = OLIVE[0 if lum < 56 else 1 if lum < 80 else 2]
            else:
                c = nearest((r, g, b))
            px[x, y] = (*c, 255)
    return sm


META = json.loads((ASSETS / 'anims.json').read_text())


def rest(name):
    """Pierwsza klatka pozy spoczynkowej i położenie jej środka."""
    if name == 'stoi':
        return None
    m = META[name]
    return Image.open(ASSETS / f'{name}_a.png').convert('RGBA').crop((0, 0, m['w'], m['h']))  # klatka 0


def align(frame, ref):
    """Nakłada `ref` na `frame` w najlepiej pasującym miejscu; zwraca klatkę i środek x."""
    bx, rb = frame.getbbox(), ref.getbbox()
    f, r = frame.convert('L').load(), ref.convert('L').load()
    fa, ra = frame.getchannel('A').load(), ref.getchannel('A').load()
    best = None
    y0 = bx[3] - ref.height                # ta sama podłoga
    for x0 in range(bx[0] - rb[0] - 4, bx[0] - rb[0] + 5):
        e = 0
        for y in range(rb[1], rb[3], 2):
            for x in range(rb[0], rb[2], 2):
                X, Y = x + x0, y + y0
                if 0 <= X < frame.width and 0 <= Y < frame.height:
                    e += abs(f[X, Y] - r[x, y]) if fa[X, Y] and ra[x, y] else 80 * (bool(fa[X, Y]) != bool(ra[x, y]))
        if best is None or e < best[0]:
            best = (e, x0)
    out = Image.new('RGBA', frame.size)
    out.paste(ref, (best[1], y0))
    return out, best[1] + ref.width // 2


stoi = convert(STOI)
b = stoi.getbbox()
STOI_X = (b[0] + b[2]) // 2

for name, A in ANIMS.items():
    cache, fr = {}, []
    for i in A['seq']:
        if i not in cache:
            cache[i] = convert(ART / A['src'] / f'{i}.png', A.get('dx', 0),
                               A.get('dy', {}).get(i, 0), A.get('mouth', False), LEAF.get(name, {}).get(i))
        fr.append(cache[i])
    pos = {}
    for key, k in (('a', 0), ('b', -1)):
        ref = A.get(key)
        if ref == 'stoi':
            fr[k], pos[key] = stoi, STOI_X
        elif ref:
            fr[k], pos[key] = align(fr[k], rest(ref))
        else:
            q = fr[k].getbbox()
            pos[key] = (q[0] + q[2]) // 2
    bb = [f.getbbox() for f in fr]
    x0, x1 = min(q[0] for q in bb) - 1, max(q[2] for q in bb) + 1
    y0, y1 = min(q[1] for q in bb) - 1, max(q[3] for q in bb)
    if (x1 - x0) % 2:
        x1 += 1
    w, h = x1 - x0, y1 - y0
    strip = Image.new('RGBA', (w * len(fr), h))
    for i, f in enumerate(fr):
        strip.paste(f.crop((x0, y0, x1, y1)), (i * w, 0))
    strip.save(ASSETS / f'{name}_a.png')
    strip.save(ART / f'animacje/{name}_a.png')
    mid = x0 + w // 2
    assert len(A['ms']) == len(fr), (name, len(A['ms']), len(fr))
    META[name] = {'w': w, 'h': h, 'frames': len(fr), 'fps': 8, 'blink': False, 'once': True,
                  'in': pos['a'] - mid, 'out': pos['b'] - mid, 'ms': A['ms']}
    green = [sum(1 for q in f.getdata() if q[3] and q[:3] in OLIVE) for f in fr]
    print(f"{name}: {w}x{h} klatek={len(fr)} in={pos['a']-mid} out={pos['b']-mid} czas={sum(A['ms'])/1000}s")
    print('   dol', [q[3] - y0 for q in bb], 'lisc', green)

txt = ',\n'.join(f' {json.dumps(k)}: {json.dumps(v)}' for k, v in META.items())
(ASSETS / 'anims.json').write_text('{\n' + txt + '\n}\n')
