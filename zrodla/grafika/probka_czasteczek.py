"""Próbka (nie ma jej w programie): cząsteczki dymu wokół całego ogona, najgęściej przy końcówce.

    python3 zrodla/grafika/probka_czasteczek.py <plik.gif> [kreski|plomien]

Domyślnie kłębki; „kreski” = pionowe kreseczki 1 px, które lecąc skracają się i ciemnieją;
„plomien” = kreseczki z obu stron ogona zbiegają się w czubek nad końcówką.

Kolumny: mało / średnio / dużo. Wiersze: siedzi, idzie.
"""
import json
import math
import random
import sys
from PIL import Image, ImageDraw, ImageFont
from klatki import ROOT, FUR

A = ROOT / 'zrodla/program/assets'
M = json.loads((A / 'anims.json').read_text())
W, H, Z, FPS, T = 100, 110, 4, 15, 8           # okno kotka w px sztuki, powiększenie, długość pętli
BG = (126, 150, 160)
LIGHT = sorted(FUR, key=sum, reverse=True)     # od najjaśniejszego
# n: cząsteczek na sekundę, r: promień kłębka, up: prędkość w górę, spark: udział pojedynczych drobinek
KINDS = {'mało': dict(n=9, r=(.8, 1.8), life=(.8, 1.7), up=(8, 13), spark=.5),
         'średnio': dict(n=20, r=(1, 2.6), life=(.9, 2.0), up=(9, 15), spark=.4),
         'dużo': dict(n=38, r=(1.2, 3.6), life=(1.0, 2.3), up=(10, 17), spark=.3)}
MODE = sys.argv[2] if len(sys.argv) > 2 else ''
FLAME, LINES = MODE == 'plomien', MODE in ('kreski', 'plomien')
if LINES:                                      # r = długość kreski w px
    KINDS = {'mało': dict(n=10, r=(2, 3.4), life=(.7, 1.5), up=(12, 19), spark=0),
             'średnio': dict(n=22, r=(2, 4.4), life=(.7, 1.7), up=(12, 21), spark=0),
             'dużo': dict(n=42, r=(2, 5.4), life=(.8, 1.9), up=(13, 23), spark=0)}
if FLAME:
    for k, n in zip(KINDS.values(), (18, 36, 64)):
        k.update(n=n, up=(17, 27), top=18)     # top = ile px nad końcówką ogona jest czubek
# ogon w klatce: zakres x, zakres y (końcówka, nasada)
SCENES = [('siedzi', 5.5, (0, 22), (40, 76), -2), ('idzie', 6, (52, 82), (3, 46), 7)]


def frames(n):
    m, im = M[n], Image.open(A / f'{n}_a.png').convert('RGBA')
    return [im.crop((i * m['w'], 0, (i + 1) * m['w'], m['h'])) for i in range(m['frames'])]


def is_body(name, x, y):
    """Czy piksel klatki to głowa, łapki albo tułów (pierwszy plan), a nie ogon."""
    def edge(steps):                           # (od wiersza, granica x)
        return [b for a, b in steps if y >= a][-1]
    if name == 'siedzi':
        return x >= edge([(0, 15), (38, 16), (39, 17), (40, 18), (41, 19), (42, 21), (44, 22), (45, 26), (50, 25),
                          (71, 21), (72, 20)])
    return x <= edge([(0, 53), (22, 52), (25, 50), (27, 49), (30, 47), (33, 45), (36, 57), (46, 99)])


def tail_rows(name, f, xs, ys):
    """Wiersze ogona od końcówki do nasady: (y, lewy brzeg, prawy brzeg)."""
    a, out = f.getchannel('A').load(), []
    for y in range(*ys):
        r = [x for x in range(*xs) if a[x, y] and not is_body(name, x, y)]
        if r:
            out.append((y, r[0], r[-1]))
    return out


def ball(px, cx, cy, r, alpha, c):
    d = max(1, round(2 * r))
    d = 4 if d == 3 else d                     # średnica 3 wychodzi jako plusik albo kwadrat
    x0, y0, m = round(cx - d / 2), round(cy - d / 2), (d - 1) / 2
    for y in range(d):
        for x in range(d):
            if (d < 3 or (x - m) ** 2 + (y - m) ** 2 <= d * d / 4 - .3) and 0 <= x0 + x < W and 0 <= y0 + y < H:
                q = x0 + x, y0 + y
                px[q] = tuple(round(u + (v - u) * alpha) for u, v in zip(px[q], c))


def line(px, x, y, n, c):
    for i in range(max(1, round(n))):
        if 0 <= x < W and 0 <= y + i < H:
            px[x, y + i] = c


def scene(name, fps, xs, ys, wind, k):
    F = frames(name)
    ox, oy = (W - F[0].width) // 2, H - F[0].height - 1
    rows = [tail_rows(name, f, xs, ys) for f in F]
    R, births, out = random.Random(5), [], []
    if FLAME:                                  # oś płomienia: średnie położenie końcówki ogona
        axis = ox + sum((r[0][1] + r[0][2]) / 2 for r in rows) / len(rows)
        apex = oy + sum(r[0][0] for r in rows) / len(rows) - k['top']
    for i in range(k['n'] * T):
        b = i / k['n']
        rs = rows[int(b * fps) % len(F)]
        h = R.random() ** .5               # 0 = nasada, 1 = końcówka; gęstość rośnie liniowo
        y, l, r = rs[round((1 - h) * (len(rs) - 1))]
        spark = R.random() < k['spark']
        births.append(dict(b=b, x=ox + (R.uniform(l - 1, r + 1) if R.random() < h * h else R.choice((l - 2, r + 2))), y=oy + y + 1, spark=spark,
                           r=0 if spark else R.uniform(*k['r']) * (.55 + .45 * h),
                           life=R.uniform(*k['life']) * (.6 + .4 * h) * (1.25 if spark else 1),
                           up=R.uniform(*k['up']) * (1.3 if spark else 1), ph=R.uniform(-.6, .6),
                           front=R.random() < (.6 if spark else .35)))
        if FLAME:
            p = births[-1]
            h = R.random() ** .8
            y, l, r = rs[round((1 - h) * (len(rs) - 1))]
            left = l > xs[0] + 1 and R.random() < .5       # przy nasadzie z lewej jest już tułów
            p['x'] = ox + (l - R.uniform(1, 5) if left else r + R.uniform(1, 5))
            p['y'] = oy + y
            if R.random() < .4:                            # wypełnienie: prosto z końcówki ogona
                y, l, r = rs[R.randrange(6)]
                p['x'], p['y'] = ox + R.uniform(l - 3, r + 3), oy + y
            mid = 1 - min(1, abs(p['x'] - axis) / 14)      # im bliżej osi, tym wyżej doleci
            p['end'] = apex + R.uniform(0, 14) * (1.1 - mid)
            p['life'] = max(.35, (p['y'] - p['end']) / p['up'])
            p['front'] = R.random() < .6
    solid = [{(ox + x, oy + y) for y in range(f.height) for x in range(f.width)
              if f.getpixel((x, y))[3] and is_body(name, x, y)} for f in F]
    for n in range(T * FPS):
        t = n / FPS
        c = Image.new('RGB', (W, H), BG)
        f = F[int(t * fps + 1e-6) % len(F)]
        for front in (False, True):
            px = c.load()
            for p in births:                   # okresowo, więc GIF zapętla się bez szwu
                age = (t - p['b']) % T
                if p['front'] != front or age >= p['life']:
                    continue
                q = age / p['life']
                # wspólna fala zależna od wysokości: cały słup wije się jak ogon
                rise = p['up'] * age
                x = p['x'] + wind * age + math.sin(rise * .22 - t * math.pi + p['ph']) * 3 * q
                y = p['y'] - rise
                if FLAME:
                    left = max(0, (y - apex) / max(1, p['y'] - apex))      # 1 = start, 0 = czubek
                    x = axis + (p['x'] - axis) * left ** .8 + math.sin(rise * .25 - t * math.pi + p['ph']) * 1.2 * q
                if LINES:
                    line(px, round(x), round(y), p['r'] * (1 - (.6 if FLAME else .8) * q),
                         LIGHT[((0, 1, 2, 3, 5) if FLAME else (0, 2, 4, 6, 8))[int(q * 5)]])
                    continue
                r = p['r'] * (.5 + 2 * q if q < .3 else 1.1 - 1.0 * (q - .3))
                alpha = (.85, .7, .5, .3)[min(3, int(q * 4))]          # skokowo, po pikselartowemu
                ball(px, round(x), round(y), r, alpha, LIGHT[min(4, int(q * 4) + (0 if p['spark'] else 1))])
            if not front:
                c.paste(f, (ox, oy), f)
                clean = c.copy()
        body, px, orig = solid[int(t * fps + 1e-6) % len(F)], c.load(), clean.load()
        for q in body:                         # głowa, łapki i tułów zawsze przed cząsteczkami
            px[q] = orig[q]
        out.append(c)
    return out


font = ImageFont.truetype('/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf', 16)
cols = [[scene(*s, k) for s in SCENES] for k in KINDS.values()]
gif = []
for n in range(T * FPS):
    o = Image.new('RGB', (W * Z * 3, 26 + H * Z * 2), (49, 35, 32))
    d = ImageDraw.Draw(o)
    for c, title in enumerate(KINDS):
        d.text((c * W * Z + W * Z / 2, 13), title, font=font, fill=LIGHT[0], anchor='mm')
        for r in range(2):
            o.paste(cols[c][r][n].resize((W * Z, H * Z), 0), (c * W * Z, 26 + r * H * Z))
    gif.append(o.quantize(128, dither=0))
gif[0].save(sys.argv[1], save_all=True, append_images=gif[1:], duration=round(1000 / FPS), loop=0)
