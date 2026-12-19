"""GIF ze wszystkimi nowymi animacjami w jednym ciągu: python3 zrodla/grafika/podglad.py <plik.gif>"""
import json
import math
import random
import sys
from pathlib import Path
from PIL import Image

A = Path(__file__).resolve().parents[1] / 'program/assets'
m = json.loads((A / 'anims.json').read_text())
fr, du, W, H, cx = [], [], 170, 112, 110.0


MOTH = Image.open(A / 'motylek.png').convert('RGBA')
KLEBEK = Image.open(A / 'klebek.png').convert('RGBA')
PUFFS, R = [], random.Random(4)


def put(n, i, x, ms, dy=0):
    v = m[n]
    f = Image.open(A / f'{n}_a.png').convert('RGBA').crop((i * v['w'], 0, (i + 1) * v['w'], v['h']))
    c = Image.new('RGB', (W, H), (236, 232, 226))
    c.paste((205, 196, 186), (0, H - 4, W, H))
    c.paste(f, (round(x) - v['w'] // 2, H - 4 - v['h'] + dy), f)
    if 'fly' in v:
        q, k = v['fly'][i], [0, 1, 2, 1][i % 4]
        b = MOTH.crop((k * 11, 0, k * 11 + 11, 8))
        c.paste(b, (round(x + q[0]) - 5, round(H - 4 - q[1]) - 4), b)
    if 'puff' in v and i == 4:
        for j in range(12):
            PUFFS.append([x + v['puff'][0], H - 4 - v['puff'][1], R.uniform(6, 44), R.uniform(-26, 12), -.025 * j, R.uniform(.9, 1.7)])
    while PUFFS and ms > 0:                       # dym ma własne, gęstsze klatki
        step = min(60, ms)
        ms -= step
        g = c.copy()
        for q in PUFFS:
            q[4] += step / 1000
            if q[4] < 0:
                continue
            k = math.exp(-3 * step / 1000)
            q[2], q[3] = q[2] * k, (q[3] + 5) * k - 5
            q[0] += q[2] * step / 1000
            q[1] += q[3] * step / 1000
            t = q[4] / q[5]
            if t < 1:
                b = KLEBEK.crop((int(t * 7) * 11, 0, int(t * 7) * 11 + 11, 11))
                b.putalpha(b.getchannel('A').point(lambda w: round(w * min(1, (1 - t) / .4))))
                g.paste(b, (round(q[0]) - 5, round(q[1]) - 5), b)
        PUFFS[:] = [q for q in PUFFS if q[4] < q[5]]
        fr.append(g.resize((W * 3, H * 3), 0).quantize(64, dither=0))
        du.append(round(step))
    if ms <= 0:
        return
    fr.append(c.resize((W * 3, H * 3), 0).quantize(64, dither=0))
    du.append(round(ms))


def once(n):
    global cx
    cx -= m[n]['in']
    for i in range(m[n]['frames']):
        cx -= m[n].get('move', [0] * 99)[i]
        put(n, i, cx, m[n]['ms'][i])
    cx += m[n]['out']


def loop(n, k=1):
    for i in range(k * m[n]['frames']):
        put(n, i % m[n]['frames'], cx - m[n]['in'], 1000 / m[n]['fps'], -4 if n == 'lewituje' and 2 < i < 13 else 0)


STEPS = sys.argv[2].split(',') if len(sys.argv) > 2 else (
    'siedzi', 'macha', 'siedzi', 'ksiazka', 'czyta', 'czyta', 'odklada', 'kladzie', 'lezy', 'podnosi', 'odwraca',
    'tylem', 'wraca', 'myje', 'wzlatuje', 'lewituje', 'lewituje', 'laduje', 'ziewa', 'zasypia', 'spi', 'spi',
    'budzi', 'wstaje', 'przeciaga', 'siada')
for step in STEPS:
    (once if m[step].get('once') else loop)(step)
fr[0].save(sys.argv[1], save_all=True, append_images=fr[1:], duration=du, loop=0)
print(len(fr), 'klatek', sum(du) / 1000, 's')
