"""Próbka (nie ma jej w programie): dym z końcówki ogona. python3 zrodla/grafika/probka_dymu.py <plik.gif>

Kolumny: teraz / delikatny / wyraźny. Wiersze: siedzi, idzie.
"""
import json
import math
import random
import sys
from PIL import Image, ImageDraw, ImageFont
from klatki import ROOT, FUR

A = ROOT / 'zrodla/program/assets'
M = json.loads((A / 'anims.json').read_text())
W, H, Z, FPS, T = 100, 110, 3, 15, 8           # okno kotka w px sztuki, powiększenie, długość pętli
BG = (126, 150, 160)
KINDS = {'teraz': None,
         'delikatny': dict(every=.24, r=(.5, 1.3), life=(1.1, 1.8), alpha=.8),
         'wyraźny': dict(every=.12, r=(.8, 2.6), life=(1.3, 2.3), alpha=.85)}


def frames(n):
    m, im = M[n], Image.open(A / f'{n}_a.png').convert('RGBA')
    return [im.crop((i * m['w'], 0, (i + 1) * m['w'], m['h'])) for i in range(m['frames'])]


def tip(f, right):
    """Najwyższy piksel ogona (skrajna część paska)."""
    a = f.getchannel('A').load()
    xs = range(round(f.width * .70), f.width) if right else range(0, round(f.width * .18))
    return next((x, y) for y in range(0 if right else round(f.height * .45), f.height) for x in xs if a[x, y] and any(
        0 <= x + d < f.width and a[x + d, min(f.height - 1, y + 2)] for d in (-2, -1, 0, 1, 2)))


def ball(px, cx, cy, r, alpha, c):
    r = min((.4, 1, 2.2, 3), key=lambda q: abs(q - r))    # tylko promienie, które w pikselach wychodzą okrągłe
    for y in range(int(cy - r - 1), int(cy + r + 2)):
        for x in range(int(cx - r - 1), int(cx + r + 2)):
            if 0 <= x < W and 0 <= y < H and (x - cx) ** 2 + (y - cy) ** 2 <= r * r + .25:
                px[x, y] = tuple(round(u + (v - u) * alpha) for u, v in zip(px[x, y], c))


def scene(name, fps, right, wind, kind):
    F = frames(name)
    tips = [tip(f, right) for f in F]
    R, parts, out = random.Random(3), [], []
    births = []
    if kind:
        n = round(T / kind['every'])
        births = [(i * T / n, R.uniform(*kind['r']), R.uniform(*kind['life']), R.uniform(0, 6.3), R.uniform(-2, 2),
                   R.uniform(5, 9)) for i in range(n)]
    for k in range(T * FPS):
        t = k / FPS
        i = int(t * fps + 1e-6) % len(F)
        f = F[i]
        c = Image.new('RGB', (W, H), BG)
        ox, oy = (W - f.width) // 2, H - f.height - 1
        px = c.load()
        for b, r, life, ph, dx, up in births:    # okresowo, więc GIF zapętla się bez szwu
            age = (t - b) % T
            if age >= life:
                continue
            j = int(((t - age) % T) * fps + 1e-6) % len(F)
            q = age / life
            x = ox + tips[j][0] + dx * q + math.sin(ph + age * 3) * 1.8 * q + wind * age
            y = oy + tips[j][1] + 1 - up * age
            size = r * (.6 + 1.1 * q if q < .5 else 1.15 - .5 * (q - .5))
            ball(px, round(x), round(y), size, kind['alpha'] * min(1, q / .12) * (1 - q) ** .7, FUR[1 if q < .3 else 2 if q < .65 else 3])
        c.paste(f, (ox, oy), f)
        out.append(c)
    return out


font = ImageFont.truetype('/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf', 15)
rows = [[scene(n, fps, right, wind, k) for k in KINDS.values()]
        for n, fps, right, wind in (('siedzi', 5, False, -5), ('idzie', 6, True, 7))]
gif = []
for k in range(T * FPS):
    o = Image.new('RGB', (W * Z * 3, 24 + H * Z * 2), (49, 35, 32))
    d = ImageDraw.Draw(o)
    for c, title in enumerate(KINDS):
        d.text((c * W * Z + W * Z / 2, 12), title, font=font, fill=FUR[0], anchor='mm')
        for r in range(2):
            o.paste(rows[r][c][k].resize((W * Z, H * Z), 0), (c * W * Z, 24 + r * H * Z))
    gif.append(o.quantize(96, dither=0))
gif[0].save(sys.argv[1], save_all=True, append_images=gif[1:], duration=round(1000 / FPS), loop=0)
