"""Odmowa pobudki: śpiący kotek macha ogonem i śpi dalej (tylko podgląd).

    python3 zrodla/grafika/probka_ogon.py [arkusz.png]

Wynik: pixel-art/probki/ogon_odmowa.gif     (cała scena: klik = odmowa, drugi klik = pobudka)
       pixel-art/probki/ogon_wersje.gif     (samo machnięcie z bliska: jedno, dwa, leniwe)
Bez nowych grafik z generatora: na czas machnięcia końcówkę ogona rysuje kod (oś, grubość i cieniowanie jak
w „spi”), reszta kotka to zwykłe klatki snu.
"""
import math
import sys
from PIL import Image, ImageDraw
from klatki import FUR
from probka_pomysly import ARROW, BG, FPS, HEART, OUT, Film, clamp, play, smooth
from probka_woda import CX, FLOOR, H, W, Zz, dot, seated

PAD = 18                                            # zapas z lewej na odchylony ogon
EDGE = {38: 11, 39: 12, 40: 14, 41: 14, 42: 15, 43: 15, 44: 15, 45: 14, 46: 15, 47: 15, 48: 15, 49: 15, 50: 18}   # dokąd sięga ogon


def is_tail(x, y):
    return 38 <= y and x < EDGE.get(y, 23 if y > 50 else 0)


def spine(u):
    """Oś końcówki ogona: (x, y, kierunek, grubość, 0-1 wzdłuż). u = 0: zwinięta jak we śnie, 1: odrzucona w bok."""
    x, y, out, n, long = 25., 56.3, [], 90, 45
    for i in range(n):
        t = i / (n - 1)
        a = math.pi + math.radians((165 - 100 * u) * smooth(t * 1.02) + 34 * u * math.sin(t * 6.2 - 1.6) * t)
        out.append((x, y, a, 6.7 * min(1, (1.02 - t) / .5) ** .8 + .3, t))
        x += math.cos(a) * long / n
        y += math.sin(a) * long / n
    return out


def shade(o, t):
    """Kolor w poprzek ogona (o od -1 na zewnątrz do 1 od środka łuku), taki jak w klatkach snu."""
    k = smooth((t - .45) / .5)                      # ku końcowi jasny środek zajmuje całą szerokość
    lo, hi = .22 - .7 * k, .8 + .1 * k
    if o > hi:
        return FUR[3] if o < hi + .12 else FUR[6]
    if o > lo:
        return FUR[0] if t < .86 else FUR[2]
    d = (lo - o) / (1 + lo)
    return FUR[2] if d < .08 else FUR[5] if d < .34 else FUR[6] if d < .58 else FUR[8] if d < .88 else FUR[6]


def tail(size, u):
    im, sp = Image.new('RGBA', size), spine(u)
    for y in range(28, size[1]):
        for x in range(0, PAD + 27):
            best = None
            for px, py, a, w, t in sp:
                dx, dy = x - PAD - px, y - py
                d = math.hypot(dx, dy) / w
                if best is None or d < best[0]:
                    best = d, (-1 if dx * -math.sin(a) + dy * math.cos(a) < 0 else 1) * d, t
            d, o, t = best
            if d <= 1 + .07 * math.sin(t * 34 + 1):
                dot(im, x, y, shade(o, t))
    return im


TAILS = {}


def flick(f, deg):
    """Klatka snu z ogonem odrzuconym o deg (0-46)."""
    out = Image.new('RGBA', (f.width + 2 * PAD, f.height))
    u = round(deg / 46 * 20) / 20
    if u < .1:
        out.paste(f, (PAD, 0))
        return out
    head = Image.new('RGBA', out.size)
    for y in range(f.height):
        for x in range(f.width):
            q = f.getpixel((x, y))
            if q[3] and not is_tail(x, y):
                head.putpixel((x + PAD, y), q)
            elif q[3] and y < 56 and x >= 13 + max(0, y - 40) * .6:
                dot(out, x + PAD, y, FUR[12])       # policzek i cień, które się odsłaniają
    if u not in TAILS:
        TAILS[u] = tail(out.size, u)
    out.alpha_composite(TAILS[u])
    for y in range(50, f.height):                   # przejście w nieruchomą część ogona: poszarpane, bez szwu
        for x in range(14 + y * 7 % 5, 23):
            q = f.getpixel((x, y))
            if q[3]:
                out.putpixel((x + PAD, y), q)
    out.alpha_composite(head)
    return out


# czas (s) i wychylenie; między nimi płynnie
MOVES = {'jedno': [(0, 0), (.22, 42), (.36, 46), (.56, 6), (.72, 0)],
         'dwa': [(0, 0), (.2, 42), (.32, 46), (.5, 8), (.68, 36), (.78, 38), (1.02, 4), (1.2, 0)],
         'leniwe': [(0, 0), (.45, 40), (.75, 46), (1.25, 10), (1.6, 0)]}
NAMES = {'jedno': '1. jedno szybkie', 'dwa': '2. dwa razy', 'leniwe': '3. leniwe'}


def angle(kind, s):
    m = MOVES[kind]
    for (a, p), (b, q) in zip(m, m[1:]):
        if a <= s < b:
            return p + (q - p) * smooth((s - a) / (b - a))
    return 0


def gif(frames, name, picks):
    pal = Image.new('RGB', (frames[0].width, frames[0].height * len(picks)))
    for i, t in enumerate(picks):
        pal.paste(frames[int(t * FPS)], (0, i * frames[0].height))
    ImageDraw.Draw(pal).rectangle((0, 0, 50, 50), fill=(222, 72, 72))
    pal = pal.quantize(256, method=Image.Quantize.MEDIANCUT)
    q = [f.quantize(palette=pal, dither=0) for f in frames]
    q[0].save(OUT / f'ogon_{name}.gif', save_all=True, append_images=q[1:], duration=1000 // FPS, loop=0)


def scene(kind='dwa'):
    F = Film(W, H, FLOOR)
    c1, c2 = 2.6, 6.4                               # odmowa, pobudka
    up = c2 + .5 + 2.15
    end = up + 1.9
    while F.t < end + 1.2:
        t = F.t
        F.begin()
        if t < c2 + .5:
            lift = (7 + math.sin(t * 1.6) * 2) * smooth((c2 + .5 - t) / .5)
            f = flick(play('spi', t), angle(kind, t - c1 - .1))
            F.put(f, CX + 2 - f.width // 2, FLOOR - f.height - lift)
            for i in range(6):
                s = t - .3 - i * 1.2
                if 0 < s < 2.4 and t < c2:
                    F.put(Zz, CX + 12 + math.sin(s * 2.5) * 2, FLOOR - 62 - lift - 7 * s, min(1, s / .3, (2.4 - s) / .8))
        else:
            f, x = seated('budzi', t - c2 - .5, False) if t < up else seated('macha', t - up, False) if t < end else seated('siedzi', t - end)
            F.cat(f or play('siedzi', 0), x)
        u = t - up - .2
        if 0 < u < 1.8:
            F.put(HEART, CX + 14, 34 - 9 * u, min(1, u / .3, (1.8 - u) / .7))
        k = smooth((t - c1 + 1.3) / .9)
        F.put(ARROW, 158 + (CX + 6 - 158) * k, 110 + (FLOOR - 34 - 110) * k + (0 <= t - c1 < .15 or 0 <= t - c2 < .15))
        F.end()
    gif(F.out, 'odmowa', (.5, 2.8, 3., 7.5, 9.5, 10.))


def close():
    from PIL import ImageFont
    font = ImageFont.truetype('/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf', 12)
    out = []
    for n in range(int(3.0 * FPS)):
        t = n / FPS
        im = Image.new('RGB', (3 * 350, 300), BG)
        for i, kind in enumerate(MOVES):
            q = flick(play('spi', t), angle(kind, t - .6)).crop((0, 0, 114, 68)).resize((342, 204), 0)
            im.paste(q, (i * 350, 60), q)
            ImageDraw.Draw(im).text((i * 350 + 12, 12), NAMES[kind], font=font, fill=FUR[0])
        out.append(im)
    gif(out, 'wersje', (0, .8, 1., 1.3))


if __name__ == '__main__':
    scene()
    close()
    if len(sys.argv) > 1:
        s = Image.new('RGB', (4 * 456, 2 * 272), BG)
        for i, a in enumerate((0, 8, 16, 24, 32, 40, 46, 0)):
            q = flick(play('spi', i * .25), a).crop((0, 0, 114, 68)).resize((456, 272), 0)
            s.paste(q, (i % 4 * 456, i // 4 * 272), q)
        s.save(sys.argv[1])
