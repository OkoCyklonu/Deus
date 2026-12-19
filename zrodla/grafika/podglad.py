"""GIF ze wszystkimi nowymi animacjami w jednym ciągu: python3 zrodla/grafika/podglad.py <plik.gif>"""
import json
import sys
from pathlib import Path
from PIL import Image

A = Path(__file__).resolve().parents[1] / 'program/assets'
m = json.loads((A / 'anims.json').read_text())
fr, du, W, H, cx = [], [], 170, 112, 110.0


MOTH = Image.open(A / 'motylek.png').convert('RGBA')
DYM = Image.open(A / 'dym.png').convert('RGBA')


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
    if 'puff' in v and 4 <= i < 10:
        b = DYM.crop(((i - 4) * 16, 0, (i - 4) * 16 + 16, 14))
        c.paste(b, (round(x + v['puff'][0]) - 8 + (i - 4) * 2, round(H - 4 - v['puff'][1]) - 7 - (i - 4) * 2), b)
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
