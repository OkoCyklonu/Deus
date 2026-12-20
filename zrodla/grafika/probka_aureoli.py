"""Podgląd aureoli z run nad głową czytającego kotka; w programie rysuje ją aureola.go (wersja 2).

    python3 zrodla/grafika/probka_aureoli.py <folder>

aureola_wersje.gif: dwie szerokości na jasnym i ciemnym tle.
aureola_scena.gif:  wersja 2 od wyjęcia książki do odłożenia, runy zapalają się po kolei.
"""
import bisect
import json
import math
import sys
from PIL import Image, ImageChops, ImageDraw, ImageFilter, ImageFont
from klatki import ROOT

A = ROOT / 'zrodla/program/assets'
M = json.loads((A / 'anims.json').read_text())
W, H, Z, FPS = 100, 106, 4, 10
LIGHT_BG, DARK_BG = (236, 232, 226), (38, 44, 54)
CORE, MID, GLOW = (190, 255, 178), (74, 190, 106), (40, 176, 96)
# wymyślone znaki 3x5, nie prawdziwy alfabet; powtarzają się co 6, dzięki czemu pętla się domyka
RUNES = ['#.##.###.#..#..', '.#.#.#.#..#.###', '#.##.#.#.#.##.#', '##.#.###.#..#.#', '.#.###.#.#.##.#', '#..##.#.##.##..']
N = 24
# c: środek (px klatki „czyta”), r: półosie
KINDS = {'1  szeroka': dict(c=(47, 9), r=(31, 9)),
         '2  jeszcze szersza': dict(c=(47, 11), r=(36, 10))}
TILT = math.radians(-5)                        # tyle ma linia oczu i linia czubków uszu
RIM = (22, 70, 44)                             # ciemna obwódka: runy czytelne też na jasnym futrze


def frames(n):
    m, im = M[n], Image.open(A / f'{n}_a.png').convert('RGBA')
    return [im.crop((i * m['w'], 0, (i + 1) * m['w'], m['h'])) for i in range(m['frames'])]


def at(f):
    """Lewy górny róg klatki na płótnie (kotek wyśrodkowany, stoi na dole)."""
    return (W - f.width) // 2, H - 3 - f.height


CZYTA = frames('czyta')
OX, OY = at(CZYTA[0])


def even(r):
    """Kąty równo rozłożone po obwodzie elipsy, żeby runy nie tłoczyły się po bokach."""
    a = [2 * math.pi * i / 720 for i in range(721)]
    d = [0]
    for p, q in zip(a, a[1:]):
        d.append(d[-1] + math.hypot(r[0] * (math.cos(q) - math.cos(p)), r[1] * (math.sin(q) - math.sin(p))))
    return lambda u: a[bisect.bisect_left(d, u % 1 * d[-1])]


ANGLE = {k: even(v['r']) for k, v in KINDS.items()}


def halo(kind, turn, pulse, lit=1.0, left=1.0):
    """Dwie warstwy run: (tylna połowa, przednia połowa). turn: obrót 0-1, lit: ile run już się zapaliło, left: ile jeszcze nie zgasło (znikają w tej samej kolejności)."""
    k, out = KINDS[kind], []
    layers = [Image.new('RGBA', (W, H)) for _ in range(2)]
    for i in range(N):
        on = max(0, min(1, (lit * (N + 4) - i) / 4, (left * (N + 4) - (N - 1 - i)) / 4))
        if not on:
            continue
        t = ANGLE[kind](i / N + turn)
        dx, dy = k['r'][0] * math.cos(t), k['r'][1] * math.sin(t)
        x = OX + k['c'][0] + dx * math.cos(TILT) - dy * math.sin(TILT)
        y = OY + k['c'][1] + dx * math.sin(TILT) + dy * math.cos(TILT)
        depth = (math.sin(t) + 1) / 2              # 0 = z tyłu, 1 = z przodu
        wide = 3 if abs(math.sin(t)) > .5 else 2 if abs(math.sin(t)) > .2 else 1   # z boku widać je kantem
        col = tuple(round(a + (b - a) * depth) for a, b in zip(MID, CORE))
        alpha = round(255 * on * (.62 + .38 * depth) * (.86 + .14 * pulse))
        g, px = RUNES[i % 6], layers[math.sin(t) >= 0].load()
        for r in range(5):
            for c in range(wide):
                src = c if wide == 3 else (0, 2)[c] if wide == 2 else 1
                if g[r * 3 + src] == '#' or wide == 1:
                    q = round(x - wide / 2) + c, round(y - 2.5) + r
                    if 0 <= q[0] < W and 0 <= q[1] < H:
                        px[q] = (*col, alpha)
    for im in layers:                              # poświata: miękka, ale w pikselach sztuki
        a = im.getchannel('A')
        near, far = a.filter(ImageFilter.GaussianBlur(1.1)), a.filter(ImageFilter.GaussianBlur(3))
        m = Image.new('L', (W, H))
        m.putdata([min(170, round((.75 * p + .9 * q) * (.65 + .35 * pulse))) for p, q in zip(near.getdata(), far.getdata())])
        g = Image.new('RGBA', (W, H), (*GLOW, 0))
        g.putalpha(m)
        out.append(Image.alpha_composite(g, im))
    return out


def scene(cat, bg, kind=None, turn=0, pulse=0, lit=1.0, left=1.0):
    c = Image.new('RGBA', (W, H), (*bg, 255))
    body = Image.new('RGBA', (W, H))
    body.paste(cat, at(cat))
    if not kind:
        return Image.alpha_composite(c, body)
    back, front = halo(kind, turn, pulse, lit, left)
    c.alpha_composite(back)
    c.alpha_composite(body)                        # tył pierścienia za głową, przód przed uszami i czołem
    a = front.getchannel('A').point(lambda v: 255 if v > 150 else 0).filter(ImageFilter.MaxFilter(3))
    a = ImageChops.multiply(a, body.getchannel('A')).point(lambda v: v * 150 // 255)
    rim = Image.new('RGBA', (W, H), (*RIM, 0))
    rim.putalpha(a)
    c.alpha_composite(rim)
    c.alpha_composite(front)
    return c


def save(path, fr, du):
    fr = [f.convert('RGB') for f in fr]
    strip = Image.new('RGB', (fr[0].width, fr[0].height * 3))
    for i in range(3):
        strip.paste(fr[i * len(fr) // 3], (0, i * fr[0].height))
    pal = strip.quantize(255, dither=0)
    fr = [f.quantize(palette=pal, dither=0) for f in fr]
    fr[0].save(path, save_all=True, append_images=fr[1:], duration=du, loop=0)
    print(path, len(fr), 'klatek')


def versions(path):
    font = ImageFont.truetype('DejaVuSans.ttf', 18)
    n, out = 64, []                                # 6,4 s: 4 obiegi czytania, ćwierć obrotu
    for i in range(n):
        sheet = Image.new('RGB', (W * Z * len(KINDS), H * Z * 2 + 34), (24, 26, 30))
        d = ImageDraw.Draw(sheet)
        for j, k in enumerate(KINDS):
            d.text((W * Z * j + 16, 5), k, font=font, fill=(230, 230, 230))
            for r, bg in enumerate((LIGHT_BG, DARK_BG)):
                s = scene(CZYTA[i // 2 % 8], bg, k, i / n / 4, (math.sin(4 * math.pi * i / n) + 1) / 2)
                sheet.paste(s.convert('RGB').resize((W * Z, H * Z), 0), (W * Z * j, 34 + H * Z * r))
        out.append(sheet)
    save(path, out, 100)


def story(path):
    kind, out, du, t = '2  jeszcze szersza', [], [], 0

    def put(cat, ms, lit, left=1.0):
        nonlocal t
        p = (math.sin(t * 2) + 1) / 2
        s = [scene(cat, bg, kind if lit > 0 else None, t / 25.6, p, lit, left).convert('RGB') for bg in (LIGHT_BG, DARK_BG)]
        im = Image.new('RGB', (W * Z * 2, H * Z))
        for i, q in enumerate(s):
            im.paste(q.resize((W * Z, H * Z), 0), (W * Z * i, 0))
        out.append(im)
        du.append(ms)
        t += ms / 1000

    for n in ('siedzi', 'ksiazka'):
        for i, f in enumerate(frames(n)):
            put(f, M[n].get('ms', [120] * 99)[i], 0)
    for i in range(80):
        put(CZYTA[i // 2 % 8], 100, min(1, (i + 1) / 18), min(1, (80 - i) / 14))
    for i, f in enumerate(frames('odklada')):
        put(f, M['odklada']['ms'][i], 0)
    save(path, out, du)


if __name__ == '__main__':
    versions(f'{sys.argv[1]}/aureola_wersje.gif')
    story(f'{sys.argv[1]}/aureola_scena.gif')
