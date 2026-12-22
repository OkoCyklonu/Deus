"""Wizualizacje przypomnienia o wodzie (tylko GIF-y, nie ma tego w programie).

    python3 zrodla/grafika/probka_woda.py

Wynik: pixel-art/probki/pomysl_woda_{kubek,kregi,roslinka,chmurka}.gif: cztery wersje, każda z kliknięciem
       pixel-art/probki/pomysl_woda_wszystkie.gif: wszystkie obok siebie
       pixel-art/probki/pomysl_woda_sen.gif: kotek śpi, pergamin czeka, aż się obudzi, i znika sam
Czas pokazywania jest skrócony: w programie wisiałoby to ok. 20 s.
"""
import math
import sys
from PIL import Image, ImageDraw
from klatki import FUR
from probka_pomysly import A, ARROW, FPS, GREEN, HEART, OUT, Film, Puf, art, clamp, length, play, smooth

W, H, FLOOR, CX = 156, 124, 118, 74                 # szerokość jak okno kotka w programie
KX, KY = 131, 50                                    # środek pergaminu, obok głowy
BLUE = [(44, 84, 116), (84, 146, 182), (136, 196, 218), (212, 240, 244)]
PAPER = [(244, 218, 170), (228, 190, 132), (198, 150, 96), (150, 104, 66)]
INK = FUR[-1] if sum(FUR[-1]) < 160 else (48, 33, 30)
Zz = Image.open(A / 'z.png').convert('RGBA')
C = {'d': GREEN[0], 'g': GREEN[1], 'l': GREEN[2], 'h': GREEN[3], 'n': BLUE[0], 'w': BLUE[1], 'v': BLUE[2], 'u': BLUE[3],
     'k': INK, 'b': (128, 74, 50), 'c': (168, 104, 68), 'a': (98, 54, 40)}
SW, SH, IN = 34, 44, 30                             # pergamin: cały i wysokość kartki między rolkami

DROP = art(['..n..', '..n..', '.nvn.', 'nvuwn', 'nvwwn', '.nnn.'], C)
MUG = art(['.ddddddddddd....', 'dnnnnnnnnnnnd...', 'dnnnnnnnnnnnd...', 'dddddddddddddddd', 'dlhlggggggggd..d', 'dlhlggggggggd..d',
           'dllgggggggggd..d', 'dllgggggggggd.dd', 'dllggggggggdddd.', 'dllggggggggd....', 'dgggggggggdd....', '.ddddddddddd....'], C)
POT = art(['aaaaaaaaaaa', 'accbbbbbbba', 'aaaaaaaaaaa', '.acbbbbbba.', '.acbbbbbba.', '..acbbbba..', '..aaaaaaa..'], C)


def dot(im, x, y, c, a=255):
    x, y = round(x), round(y)
    if 0 <= x < im.width and 0 <= y < im.height:
        im.putpixel((x, y), (*c, a))


def splash(im, x, y, u, big=1.):
    """Pluśnięcie u sekund po wpadnięciu kropli: korona z kropelek, które lecą łukiem i spadają."""
    if not 0 <= u < .6:
        return
    for vx, vy in ((-15, 34), (-8, 46), (0, 54), (8, 46), (15, 34), (-20, 22), (20, 22)):
        px, py = x + vx * big * u, y - vy * big * u + 95 * u * u
        if py <= y + 1:
            dot(im, px, py, BLUE[3] if u < .15 else BLUE[2])
            if abs(vx) < 10 and u < .3:
                dot(im, px, py + 1, BLUE[1])


def surface(im, x, y, w, t, u):
    """Tafla wody: faluje, a po kropli fala rozchodzi się od środka."""
    for i in range(w):
        d = abs(i - w // 2)
        wave = math.sin(i * .9 + t * 4) > .5
        if 0 <= u < .8:
            wave = abs(d - u * 12) < 1.2
        dot(im, x + i, y, BLUE[3] if wave else BLUE[2])
        dot(im, x + i, y + 1, BLUE[1])


def kubek(t):
    im = Image.new('RGBA', (24, IN))
    u = t % 1.9 - .95
    if -.6 < u < 0:
        im.alpha_composite(DROP, (6, round(13 * ((u + .6) / .6) ** 2)))
    im.alpha_composite(MUG, (3, 16))
    surface(im, 4, 17, 11, t, u)
    splash(im, 9, 16, u)
    return im


def kregi(t):
    im = Image.new('RGBA', (24, IN))
    u = t % 2.2 - 1
    q = ImageDraw.Draw(im)
    q.ellipse((2, 17, 21, 27), fill=BLUE[1], outline=BLUE[0])
    q.ellipse((4, 18, 19, 25), fill=BLUE[2])
    for late in (0, .3, .6):
        s = u - late
        if 0 <= s < .9:
            r = 1.5 + s * 7
            q.ellipse((11.5 - r, 22 - r * .5, 11.5 + r, 22 + r * .5), outline=BLUE[3] if s < .6 else (174, 220, 234))
    if -.6 < u < 0:
        im.alpha_composite(DROP, (9, round(18 * ((u + .6) / .6) ** 2)))
    splash(im, 11, 21, u, 1.15)
    return im


DRY = {'d': (84, 62, 38), 'g': (112, 86, 48), 'l': (146, 114, 62), 'h': (172, 138, 80)}
HALF = {k: tuple((a + b) // 2 for a, b in zip(DRY[k], C[k])) for k in DRY}
PLANT = [art(['........gggg.....', '.....dddg..gd....', '....dlg.g..dld...', '...dhd..g..dlld..', '...dhd..g...dhd..', '...ddd..g...dhd..',
              '....d...g....d...', '........g........'], DRY),
         art(['...dddd...dddd...', '..dhlllg.glllhd..', '.dhlllggggglllhd.', '.dddddd.g.dddddd.', '........g........', '........g........',
              '..dddd..g........', '.dhllggggg.......', '..dddd..g........', '........g........', '........g........'], HALF),
         art(['..ddd.......ddd..', '.dhlld.....dllhd.', '.dhlhgd...dghlhd.', '..dlhlgd.dglhld..', '...dglhd.dhlgd...', '....ddggdggdd....',
              '......ddgdd......', '........g........', '..ddd...g........', '.dhlld..g........', '..dglhd.g........', '...ddgggg........',
              '.....dddg........', '........g........'], C)]


def roslinka(t):
    """Zwiędła roślinka dostaje kroplę i się prostuje (cały obieg 4,4 s)."""
    im = Image.new('RGBA', (24, IN))
    t %= 4.4
    k = 1 if 1.4 < t < 1.6 or 4.2 < t else 2 if 1.6 <= t <= 4.2 else 0
    p = PLANT[k]
    if 1.6 <= t < 1.72:                             # przez chwilę wyciąga się wyżej, niż stoi
        p = p.resize((p.width, p.height + 1), 0)
    im.alpha_composite(p, (3, 23 - p.height))
    im.alpha_composite(POT, (6, 22))
    if .5 < t < 1.1:
        im.alpha_composite(DROP, (12, round(16 * ((t - .5) / .6) ** 2)))
    splash(im, 14, 21, t - 1.1, .7)
    if 1.9 < t < 3.4:
        for i, (px, py) in enumerate(((2, 4), (21, 5), (19, 16))):
            if math.sin(t * 7 + i * 2) > 0:
                for dx, dy in ((0, 0), (1, 0), (-1, 0), (0, 1), (0, -1)):
                    dot(im, px + dx, py + dy, (255, 252, 230) if not dx and not dy else GREEN[3])
    return im


def scroll(inside, s):
    """Pergamin: dwie rolki, poszarpane brzegi. Rozwija się w s = 0..0,45."""
    h = max(2, round(IN * smooth(s / .45)))
    im = Image.new('RGBA', (SW, h + 14))
    q = ImageDraw.Draw(im)
    top = 7
    q.rectangle((4, top - 1, SW - 5, top + h), fill=PAPER[0], outline=INK)
    for y in range(top, top + h):                   # cień przy brzegach i pod rolką
        for x in (5, SW - 6):
            dot(im, x, y, PAPER[1])
        if y % 3 == 0:
            dot(im, 6, y, PAPER[1])
            dot(im, SW - 7, y + 1, PAPER[1])
    for x in range(5, SW - 5):
        dot(im, x, top, PAPER[2])
        if x % 2:
            dot(im, x, top + 1, PAPER[1])
            dot(im, x, top + h - 1, PAPER[1])
    for side, y in ((0, 6), (1, 11), (0, 20), (1, 24)):   # naddarcia
        if y < h - 2:
            x, d = (4, 1) if side == 0 else (SW - 5, -1)
            im.putpixel((x, top + y), (0, 0, 0, 0))
            im.putpixel((x, top + y + 1), (0, 0, 0, 0))
            for a, b in ((d, 0), (d, 1), (0, -1), (0, 2)):
                dot(im, x + a, top + y + b, INK)
    if h > 4:
        c = inside.crop((0, 0, 24, h - 2))
        im.alpha_composite(c, (5, top + 1))
    for y in (0, h + 7):                            # rolki z drewnianymi gałkami
        q.rectangle((2, y, SW - 3, y + 6), fill=PAPER[1], outline=INK)
        for x in range(3, SW - 3):
            dot(im, x, y + 1, PAPER[0])
            dot(im, x, y + 5, PAPER[2])
            if x % 4 == 1:
                dot(im, x, y + 3, PAPER[2])
        for x in (0, SW - 2):
            q.rectangle((x, y + 1, x + 1, y + 5), fill=INK)
            dot(im, x + (x > 0) * 0, y + 3, GREEN[2])
            dot(im, x + 1, y + 3, GREEN[1])
    return im


CB = [(0, 6, 5), (6, 3, 6), (13, 2, 7), (20, 4, 6), (25, 7, 4), (9, 7, 5), (17, 7, 5)]


def chmurka(s):
    """Bez pergaminu: z dymu zostaje chmurka, z której pada do szklanki, aż będzie pełna."""
    im = Image.new('RGBA', (38, 48))
    fill = clamp((s - .7) / 3.6)
    gx, gy, gw, gh = 11, 28, 16, 18
    level = round((gh - 4) * fill)
    for y in range(gh):                             # szklanka
        inset = y // 7
        for x in range(inset, gw - inset):
            wall = x in (inset, gw - 1 - inset) or y >= gh - 1
            if wall:
                dot(im, gx + x, gy + y, (190, 214, 220))
            elif y >= gh - 1 - level:
                deep = y - (gh - 1 - level)
                dot(im, gx + x, gy + y, BLUE[3] if deep == 0 and math.sin(x + s * 5) > 0 else BLUE[2] if deep < 2 else BLUE[1])
            else:
                dot(im, gx + x, gy + y, (150, 180, 190), 50)
        if 2 < y < gh - 4:
            dot(im, gx + inset + 2, gy + y, (236, 248, 250), 150)
    water = gy + gh - 1 - level
    if fill < 1:                                    # deszcz
        for i in range(5):
            u = (s * 1.7 + i * .37) % 1
            x, y = 14 + (i * 7) % 11, 16 + u * (water - 16)
            if s > .4 and y < water:
                dot(im, x, y, BLUE[2])
                dot(im, x, y + 1, BLUE[1])
        splash(im, 14 + (int(s * 1.7) * 7) % 11, water - 1, (s * 1.7 % 1) / 1.7, .5)
    else:                                           # pełna: błyszczy
        u = (s - 4.3) % 1.2
        if u < .5:
            for dx, dy in ((0, 0), (1, 0), (-1, 0), (0, 1), (0, -1), (2, 0), (-2, 0), (0, 2), (0, -2)):
                if abs(dx) + abs(dy) <= 1 + (.12 < u < .38):
                    dot(im, 27 + dx, 27 + dy, (255, 255, 245))
    for k, off, c in Puf.TONES:                     # chmurka z tych samych tonów co dym
        for i, (x, y, r) in enumerate(CB):
            x, y = x + 6 + math.sin(s * 1.3 + i) * .6, y + 5
            R = r * k
            for yy in range(math.ceil(y - r * off - R), math.floor(y - r * off + R) + 1):
                w = max(0, R * R - (yy - y + r * off) ** 2) ** .5
                for xx in range(math.ceil(x - r * off * .8 - w), math.floor(x - r * off * .8 + w) + 1):
                    dot(im, xx, yy, c)
    return im


KINDS = {'kubek': lambda s: scroll(kubek(s), s), 'kregi': lambda s: scroll(kregi(s), s),
         'roslinka': lambda s: scroll(roslinka(s), s), 'chmurka': chmurka}


def show(F, t, t0, t1, kind):
    """Wyskakuje z dymu w t0, lewituje i znika w dymie w t1."""
    if t0 + Puf.COVER <= t < t1 + Puf.COVER:
        s = t - t0 - Puf.COVER
        im = KINDS[kind](s)
        F.put(im, KX - im.width / 2, KY - im.height / 2 + math.sin(s * 2) * 2.4)
    for p in F.pufs:
        p.draw(F, t)


def pufs(t0, t1):
    return [Puf(KX, KY, 15, 18, t0, 3, 33), Puf(KX, KY, 15, 18, t1, 8, 33)]


def seated(name, t, loop=True):
    """Klatka i przesunięcie, przy którym poza stoi w tym samym miejscu co siedzenie."""
    dx = {'siedzi': 0, 'macha': 3, 'ucho': 1, 'budzi': 5}[name]
    return play(name, t, loop), CX + dx


def woda(kind):
    F = Film(W, H, FLOOR)
    t0, click = 1.2, 7.6
    F.pufs = pufs(t0, click)
    wave = click + .35
    end = wave + length('macha')
    while F.t < end + 1.6:
        t = F.t
        F.begin()
        if 0 <= t - t0 - .15 < length('ucho'):      # nadstawia ucho, gdy karteczka się pojawia
            f, x = seated('ucho', t - t0 - .15, False)
        elif wave <= t < end:
            f, x = seated('macha', t - wave, False)
        else:
            f, x = seated('siedzi', t if t < wave else t - end)
        F.cat(f or play('siedzi', 0), x)
        show(F, t, t0, click, kind)
        s = t - wave - .2
        if 0 < s < 1.8:
            F.put(HEART, CX + 14, 34 - 9 * s, min(1, s / .3, (1.8 - s) / .7))
        k = smooth((t - click + 1.3) / .9)
        if click - 1.3 < t < click + 1:
            F.put(ARROW, 160 + (KX + 2 - 160) * k + max(0, t - click - .3) * 80, 100 + (KY + 4 - 100) * k + (0 <= t - click < .15))
        F.end()
    F.save('woda_' + kind)
    return F


def sen():
    F = Film(W, H, FLOOR)
    wake = 4.
    up = wake + length('budzi')
    t0 = up + .9
    F.pufs = pufs(t0, t0 + 4.4)
    while F.t < t0 + 6.4:
        t = F.t
        F.begin()
        if t < wake:
            lift = 7 + math.sin(t * 1.6) * 2
            lift *= smooth((wake - t) / 1.2)
            f = play('spi', t)
            F.put(f, CX + 2 - f.width // 2, FLOOR - f.height - lift)
            for i in range(3):
                s = t - .3 - i * 1.2
                if 0 < s < 2.4:
                    F.put(Zz, CX + 12 + math.sin(s * 2.5) * 2, FLOOR - 62 - lift - 7 * s, min(1, s / .3, (2.4 - s) / .8))
        else:
            f, x = seated('budzi', t - wake, False) if t < up else seated('siedzi', t - up)
            F.cat(f or play('siedzi', 0), x)
        show(F, t, t0, t0 + 4.4, 'kubek')
        F.end()
    F.save('woda_sen')
    return F


def together(films):
    """Wszystkie wersje obok siebie, 2x2."""
    w, h = W * 2, H * 2
    out = []
    for four in zip(*(f.out for f in films)):
        im = Image.new('RGB', (w * 2 + 4, h * 2 + 4), (20, 20, 23))
        for i, q in enumerate(four):
            im.paste(q.resize((w, h), 0), (i % 2 * (w + 4), i // 2 * (h + 4)))
        out.append(im)
    pal = Image.new('RGB', (out[0].width, out[0].height * 6))
    for i, t in enumerate((1.5, 2.4, 4.5, 7.8, 8.5, 9)):   # razem z dymem, który się rozpływa, i serduszkiem
        pal.paste(out[int(t * FPS)], (0, i * out[0].height))
    ImageDraw.Draw(pal).rectangle((0, 0, 60, 60), fill=(222, 72, 72))
    pal = pal.quantize(256, method=Image.Quantize.MEDIANCUT)
    out = [f.quantize(palette=pal, dither=0) for f in out]
    out[0].save(OUT / 'pomysl_woda_wszystkie.gif', save_all=True, append_images=out[1:], duration=1000 // FPS, loop=0)


if __name__ == '__main__':
    films = [woda(k) for k in KINDS]
    together(films)
    sen()
    if len(sys.argv) > 1:                           # klatki do obejrzenia, bez kotka
        ts = (.15, .6, 1.0, 1.15, 1.5, 2.2, 3., 4.3)
        s = Image.new('RGB', (len(ts) * 40 * 5, 4 * 50 * 5), (45, 45, 50))
        for r, k in enumerate(KINDS.values()):
            for c, t in enumerate(ts):
                q = k(t)
                q = q.resize((q.width * 5, q.height * 5), 0)
                s.paste(q, (c * 200 + 5, r * 250 + 5), q)
        s.save(sys.argv[1])
