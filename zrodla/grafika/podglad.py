"""GIF ze wszystkimi nowymi animacjami w jednym ciągu: python3 zrodla/grafika/podglad.py <plik.gif>"""
import json
import sys
from pathlib import Path
from PIL import Image

A = Path(__file__).resolve().parents[1] / 'program/assets'
m = json.loads((A / 'anims.json').read_text())
fr, du, W, H, cx = [], [], 170, 112, 110.0


def put(n, i, x, ms, dy=0):
    v = m[n]
    f = Image.open(A / f'{n}_a.png').convert('RGBA').crop((i * v['w'], 0, (i + 1) * v['w'], v['h']))
    c = Image.new('RGB', (W, H), (236, 232, 226))
    c.paste((205, 196, 186), (0, H - 4, W, H))
    c.paste(f, (round(x) - v['w'] // 2, H - 4 - v['h'] + dy), f)
    fr.append(c.resize((W * 3, H * 3), 0).quantize(64, dither=0))
    du.append(round(ms))


def once(n):
    global cx
    cx -= m[n]['in']
    for i in range(m[n]['frames']):
        put(n, i, cx, m[n]['ms'][i])
    cx += m[n]['out']


def loop(n, k=1):
    for i in range(k * m[n]['frames']):
        put(n, i % m[n]['frames'], cx - m[n]['in'], 1000 / m[n]['fps'], -4 if n == 'lewituje' and 2 < i < 13 else 0)


for step in ('siedzi', 'macha', 'siedzi', 'ksiazka', 'czyta', 'czyta', 'odklada', 'kladzie', 'lezy', 'podnosi', 'odwraca',
             'tylem', 'wraca', 'myje', 'wzlatuje', 'lewituje', 'lewituje', 'laduje', 'ziewa', 'zasypia', 'spi', 'spi',
             'budzi', 'wstaje', 'przeciaga', 'siada'):
    (once if m[step].get('once') else loop)(step)
fr[0].save(sys.argv[1], save_all=True, append_images=fr[1:], duration=du, loop=0)
print(len(fr), 'klatek', sum(du) / 1000, 's')
