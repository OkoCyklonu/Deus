"""Przypomnienie o wodzie z roślinką: poprawiona rolka i pomysły eksperymentalne (tylko podglądy).

    python3 zrodla/grafika/probka_roslinka.py [pergaminy|wszystkie] [arkusz.png]
    python3 zrodla/grafika/probka_roslinka.py zasoby      (pergamin z pnączem do programu)

Wynik: pixel-art/probki/roslinka_{rolka,chmurka,mysl,runy,banka,konewka}.gif, roslinka_wszystkie.gif
       pixel-art/probki/roslinka_{choragiew,zwoj,pnacze,dymny,nocny}.gif, roslinka_pergaminy.gif: wygląd pergaminu
       pixel-art/probki/menu_woda.png: menu z nową pozycją
Roślinka odżywa raz i już zostaje zielona. Czas jest skrócony: w programie wisi ok. 20 s.
"""
import json
import math
import sys
from PIL import Image, ImageDraw, ImageFont
from klatki import FUR
from probka_aureoli import CORE, MID, RUNES
from probka_pomysly import A, ARROW, FPS, GREEN, HEART, OUT, Film, Puf, art, clamp, length, play, smooth
from probka_woda import (BLUE, C, CX, FLOOR, H, INK, KX, KY, PAPER, W, chmurka, dot, roslinka, scroll, seated)

NAMES = {'rolka': '1. rolka', 'chmurka': '2. chmurka', 'mysl': '3. myśl', 'runy': '4. runy', 'banka': '5. bańka', 'konewka': '6. konewka'}
T0, CLICK, WAIT = 1.2, 8.2, 1.                      # WAIT: roślinka czeka, aż dym się rozejdzie
ROLL = 1.2                                          # rolka: tyle wisi zwinięta


def plant(s):
    """Roślinka, która po podlaniu zostaje zielona; s < 0: jeszcze zwiędła."""
    return roslinka(max(0, min(s, 3.5)))


def alive(s):
    return smooth((s - 1.4) / .4)


def balls(im, list_, tones=Puf.TONES):
    """Kłęby dymu w tonach „pufa”: cienie pod spodem, światła na wierzchu."""
    for k, off, c in tones:
        for x, y, r in list_:
            R, ox, oy = r * k, x - r * off * .8, y - r * off
            for yy in range(math.ceil(oy - R), math.floor(oy + R) + 1):
                w = max(0, R * R - (yy - oy) ** 2) ** .5
                for xx in range(math.ceil(ox - w), math.floor(ox + w) + 1):
                    dot(im, xx, yy, c)


def closed():
    """Zwinięta rolka przewiązana zieloną wstążką."""
    im = Image.new('RGBA', (34, 17))
    q = ImageDraw.Draw(im)
    q.rectangle((2, 3, 31, 12), fill=PAPER[1], outline=INK)
    for x in range(3, 31):
        for y, c in ((4, PAPER[0]), (5, PAPER[0]), (8, PAPER[2] if x % 5 else PAPER[1]), (10, PAPER[2]), (11, PAPER[3])):
            dot(im, x, y, c)
    for x in (0, 32):
        q.rectangle((x, 5, x + 1, 10), fill=INK)
        dot(im, x, 7, GREEN[2])
        dot(im, x + 1, 8, GREEN[1])
    bow = art(['.dd.....dd.', 'dhld...dlhd', 'dlggdddggld', '.dddhlhddd.', '...dlgld...', '...dgdgd...', '..dgd.dgd..', '..dd...dd..'], C)
    q.rectangle((15, 4, 18, 11), fill=GREEN[1])
    q.line((14, 4, 14, 11), fill=GREEN[0])
    q.line((19, 4, 19, 11), fill=GREEN[0])
    im.alpha_composite(bow, (11, 5))
    return im


ROLLED = closed()


def rolka(im, s, e):
    k = smooth((s - ROLL) / 1.) * (1 - smooth(e / .4))
    # wstążka puszcza tuż przed rozwinięciem i wraca po zwinięciu
    q = ROLLED if k <= .02 else scroll(plant(s - ROLL - 1.1), .45 * solve(k))
    im.alpha_composite(q, (32 - q.width // 2, 32 - q.height // 2))


def solve(k):
    """Odwrotność smooth: scroll() liczy je drugi raz."""
    a, b = 0., 1.
    for _ in range(20):
        m = (a + b) / 2
        a, b = (m, b) if smooth(m) < k else (a, m)
    return a


def chmurka_(im, s, e):
    c = chmurka(s).crop((0, 0, 38, 17))
    s -= WAIT
    im.alpha_composite(plant(s), (20, 30))
    for i in range(9):                              # pada, dopóki roślinka nie odżyje
        late = i * .13
        u = (s - .2 - late) % .62 / .62
        if .2 + late < s < 1.9 + late * .5:
            x, y = 24 + (i * 5) % 17, 20 + u * 32
            dot(im, x, y, BLUE[2])
            dot(im, x, y + 1, BLUE[1])
    im.alpha_composite(c, (13, 4))


def mysl(im, s, e):
    """Kotek myśli o roślince: dymek myśli z prawdziwego dymu."""
    ring = []
    for i in range(13):
        a = i * 2 * math.pi / 13
        ring.append((33 + math.cos(a) * 14.5, 31 + math.sin(a) * 16, 6 + 1.1 * math.sin(i * 2.6 + s * 1.5)))
    ring += [(9 + math.sin(s * 1.6) * .7, 45, 3.4), (3 + math.sin(s * 1.6 + 1) * .7, 51, 2.1)]
    balls(im, ring)
    ImageDraw.Draw(im).ellipse((18, 14, 48, 48), fill=(250, 232, 212))
    im.alpha_composite(plant(s - WAIT), (21, 16))


def runy(im, s, e):
    """Lewitująca doniczka w kręgu run, takich jak przy czytaniu: zapalają się, gdy roślinka odżywa."""
    s -= WAIT
    on, up = alive(s), math.sin(s * 2.6) * 1.2
    layers = [Image.new('RGBA', im.size) for _ in range(2)]
    for i in range(11):
        a = i * 2 * math.pi / 11 + s * .5
        x, y, near = 32 + 20 * math.cos(a), 44 + 6 * math.sin(a), (math.sin(a) + 1) / 2
        lit = .3 + .7 * clamp(on * 14 - i)
        col = tuple(round((p + (q - p) * near)) for p, q in zip(MID, CORE))
        g, wide = RUNES[i % 6], abs(math.sin(a)) > .35
        L = layers[near >= .5]
        for r in range(5):
            for c in range(3):
                if g[r * 3 + c] == '#' and (wide or c == 1):
                    for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                        px, py = round(x) + c - 1 + dx, round(y) + r - 2 + dy
                        if 0 <= px < 64 and 0 <= py < 64 and L.getpixel((px, py))[3] < 90:
                            dot(L, px, py, (40, 176, 96), round(80 * lit))
        for r in range(5):
            for c in range(3):
                if g[r * 3 + c] == '#' and (wide or c == 1):
                    dot(L, x + c - 1, y + r - 2, col, round(255 * lit * (.55 + .45 * near)))
    im.alpha_composite(layers[0])
    im.alpha_composite(plant(s), (20, 15 + round(up)))
    im.alpha_composite(layers[1])


def banka(im, s, e):
    """Roślinka w bańce z wody; po kliknięciu bańka pęka."""
    if e >= 0:                                      # kropelki lecą łukiem
        for i in range(26):
            a = i * 2 * math.pi / 26
            v = 34 + (i * 7) % 16
            if e < .7 - (i % 5) * .05:
                x, y = 32 + math.cos(a) * (20 + v * e), 32 + math.sin(a) * (20 + v * e) + 95 * e * e
                dot(im, x, y, BLUE[3] if i % 3 else BLUE[2])
                dot(im, x, y + 1, BLUE[1])
        return
    wob = math.sin(s * 3) * .8
    rx, ry = 21 + wob, 21 - wob
    for y in range(64):
        for x in range(64):
            d = ((x - 32) / rx) ** 2 + ((y - 32) / ry) ** 2
            if d <= 1:
                rim = d > .86
                light = (x - 32) * -.7 + (y - 32) * -.7
                c = (BLUE[3] if light > 4 else BLUE[2] if light > -8 else BLUE[1]) if rim else BLUE[2]
                dot(im, x, y, c, 235 if rim else 92 if y > 44 + math.sin(x * .5 + s * 4) * 1.2 else 58)
    im.alpha_composite(plant(s - WAIT), (20, 17))
    for x, y in ((21, 21), (20, 22), (19, 23), (19, 24), (22, 20), (23, 19), (18, 26)):
        dot(im, x, y, (246, 254, 255))
        dot(im, x + 1, y, (246, 254, 255), 190)
    for i in range(4):                              # pęcherzyki
        u = (s * .45 + i * .27) % 1
        dot(im, 18 + i * 9 + math.sin(u * 8 + i) * 1.5, 48 - u * 26, BLUE[3], round(230 * (1 - u)))


CAN = art(['.......ddddd.....', '......d.....d....', 'dd....ddddddddd..', 'dld...dhlgggggddd', '.dld..dhlgggggd.d', '..dld.dlgggggdd.d',
           '...dlddlggggggddd', '....dldlggggggd..', '.....ddlggggggd..', '......dgggggddd..', '......ddddddddd..'],
          {'d': (92, 116, 132), 'g': (140, 170, 184), 'l': (180, 206, 214), 'h': (232, 244, 246)})
TIPPED = art(['...........dddd..', '.........dd...dd.', '......dddddd...d.', '.....dhlgggddd.d.', '.....dhlgggggddd.', 'd...ddlggggggdd..',
              'ddddlldlggggggd..', '.dlllldlgggggdd..', '..ddddddggggdd...', '........ddddd....'],
             {'d': (92, 116, 132), 'g': (140, 170, 184), 'l': (180, 206, 214), 'h': (232, 244, 246)})


def konewka(im, s, e):
    """Lewitująca konewka przechyla się i podlewa roślinkę."""
    s -= WAIT
    im.alpha_composite(plant(s - .35), (8, 30))
    k = smooth((s - .2) / .5) * (1 - smooth((s - 2.1) / .5))
    im.alpha_composite(TIPPED if k > .5 else CAN, (32 + round(2 * (1 - k)), 10 + round(k * 2 + math.sin(s * 2.4) * 1.3)))
    if .65 < s < 2.4:
        for i in range(12):
            u = ((s - .65) * 1.9 + i / 12) % 1
            if (s - .65) * 1.9 > u and s - u / 1.9 < 2.05:
                x, y = 32 - 9 * u - (i % 3), 21 + 30 * u * u + 4 * u
                dot(im, x, y, BLUE[3] if i % 3 == 0 else BLUE[2])
                dot(im, x, y + 1, BLUE[1])


KINDS = {'rolka': rolka, 'chmurka': chmurka_, 'mysl': mysl, 'runy': runy, 'banka': banka, 'konewka': konewka}


# ---------- wygląd pergaminu ----------
# Każdy wzór: rysunek w całości, ile jego wierszy to góra i dół; środek odsłania się od góry.

def sheet(w, h, x0, x1, y0, y1, paper, shade, edge, tears=()):
    im = Image.new('RGBA', (w, h))
    q = ImageDraw.Draw(im)
    q.rectangle((x0, y0, x1, y1), fill=paper, outline=edge)
    for y in range(y0, y1 + 1):
        for x in (x0 + 1, x1 - 1):
            dot(im, x, y, shade)
        if y % 3 == 0:
            dot(im, x0 + 2, y, shade)
            dot(im, x1 - 2, y + 1, shade)
    for side, y in tears:
        x, d = (x0, 1) if side == 'l' else (x1, -1)
        for yy in (y, y + 1):
            im.putpixel((x, yy), (0, 0, 0, 0))
            dot(im, x + d, yy, edge)
        dot(im, x, y - 1, edge)
        dot(im, x, y + 2, edge)
    return im


def rod(im, x0, x1, y, h, fill, light, dark, edge):
    q = ImageDraw.Draw(im)
    q.rectangle((x0, y, x1, y + h - 1), fill=fill, outline=edge)
    q.line((x0 + 1, y + 1, x1 - 1, y + 1), fill=light)
    q.line((x0 + 1, y + h - 2, x1 - 1, y + h - 2), fill=dark)


WOOD = [(168, 122, 86), (134, 92, 66), (100, 66, 50)]


def choragiew(s, t):
    """Chorągiewka na drążku, dół w jaskółczy ogon."""
    im = sheet(40, 54, 6, 33, 5, 53, PAPER[0], PAPER[1], INK, (('l', 17), ('r', 26)))
    for x in range(6, 34):                          # wycięcie
        cut = 9 - round(abs(x - 19.5) * .68)
        for y in range(54 - max(0, cut), 54):
            im.putpixel((x, y), (0, 0, 0, 0))
        dot(im, x, 53 - max(0, cut), INK)
        dot(im, x, 52 - max(0, cut), PAPER[2] if 6 < x < 33 else INK)
    for y in range(9, 41, 3):                       # zielona nitka
        dot(im, 9, y, GREEN[2])
        dot(im, 30, y, GREEN[2])
    rod(im, 2, 37, 1, 6, WOOD[1], WOOD[0], WOOD[2], INK)
    for x in (0, 38):
        ImageDraw.Draw(im).rectangle((x, 1, x + 1, 6), fill=INK)
        dot(im, x, 3, GREEN[2])
        dot(im, x + 1, 4, GREEN[1])
    im.alpha_composite(t, (7, 11))
    return im, 8, 12


def zwoj(s, t):
    """Stary zwój bez drążków: góra zwija się w lewo, dół w prawo."""
    im = sheet(40, 50, 7, 33, 3, 46, PAPER[0], PAPER[1], INK, (('r', 14), ('l', 21), ('r', 31)))
    q = ImageDraw.Draw(im)
    for x0, x1, y, c in ((1, 33, 0, 3), (7, 39, 41, 35)):
        q.rounded_rectangle((x0, y, x1, y + 8), 3, fill=PAPER[1], outline=INK)
        q.line((x0 + 3, y + 1, x1 - 3, y + 1), fill=PAPER[0])
        q.line((x0 + 3, y + 7, x1 - 3, y + 7), fill=PAPER[2])
        q.rectangle((c - 1, y + 2, c + 2, y + 6), outline=PAPER[3], fill=PAPER[2])   # ślimak na końcu
        dot(im, c, y + 4, INK)
        dot(im, c + 1, y + 4, INK)
    for x, y in ((12, 12), (13, 12), (27, 36), (28, 36), (28, 35), (11, 33)):          # plamki
        dot(im, x, y, PAPER[1])
    im.alpha_composite(t, (8, 11))
    return im, 9, 9


def pnacze(s, t):
    """Pasuje do ramki menu: gałązki zamiast drążków, owinięte pnączem."""
    im = sheet(44, 54, 8, 35, 7, 46, FUR[0], FUR[1], FUR[8], (('l', 24),))
    for y, up in ((3, 0), (44, 1)):
        rod(im, 3, 40, y, 6, WOOD[1], WOOD[0], WOOD[2], INK)
        for x in range(4, 40, 9):                   # pnącze owija gałązkę
            for i in range(5):
                dot(im, x + i, y + 4 - i, GREEN[0] if i in (0, 4) else GREEN[2])
    leaf = art(['..ddd.', '.dhld.', 'dhlgd.', 'dlggd.', '.ddd..'], C)
    flip = leaf.transpose(Image.FLIP_LEFT_RIGHT)
    for q, x, y in ((leaf, 0, 0), (flip, 38, 1), (leaf, 35, 46), (flip, 2, 47), (flip, 20, 0)):
        im.alpha_composite(q, (x, y))
    for i, (x, y) in enumerate(((37, 9), (37, 10), (38, 11), (38, 12), (37, 13), (36, 14), (36, 15), (37, 16))):
        dot(im, x, y, GREEN[1] if i % 2 else GREEN[2])     # zwisający wąs
    im.alpha_composite(t, (10, 14))
    return im, 10, 11


def dymny(s, t):
    """Kartka utkana z dymu: górą i dołem kłębi się, boki się strzępią."""
    im = Image.new('RGBA', (44, 56))
    for y in range(8, 48):
        l = 7 + round(1.4 * math.sin(y * .55 + s * 2.2) + .8 * math.sin(y * 1.3 - s * 1.4))
        r = 36 + round(1.4 * math.sin(y * .5 - s * 2) + .8 * math.sin(y * 1.2 + s * 1.7))
        for x in range(l, r + 1):
            e = min(x - l, r - x)
            dot(im, x, y, FUR[4] if e == 0 else FUR[2] if e == 1 else FUR[1] if e == 2 else (250, 230, 208))
    im.alpha_composite(t, (10, 14))
    for y, sg in ((7, 1), (48, -1)):
        balls(im, [(6 + i * 5.4, y + sg * math.sin(i * 2.1 + s * 1.7) * .9, 4.6 + .9 * math.sin(i * 1.7 + 1)) for i in range(7)])
    return im, 13, 13


def nocny(s, t):
    """Ciemny pergamin w kolorze menu, ze świecącymi runami po bokach."""
    im = sheet(44, 54, 3, 40, 5, 48, (52, 38, 35), (66, 49, 43), FUR[4], (('l', 19), ('r', 33)))
    for side, x in ((0, 6), (1, 35)):
        for i in range(5):
            on = .45 + .55 * max(0, math.sin(s * 2 - i * .8 - side * 1.5))
            for k, ch in enumerate(RUNES[(i * 2 + side * 3) % 6]):
                if ch == '#':
                    dot(im, x + k % 3, 11 + i * 7 + k // 3, tuple(round(a + (b - a) * on) for a, b in zip((52, 90, 60), CORE)))
    for y in (1, 47):
        rod(im, 2, 41, y, 6, FUR[2], FUR[0], FUR[4], INK)
        for x in (0, 42):
            ImageDraw.Draw(im).rectangle((x, y, x + 1, y + 5), fill=GREEN[0])
            dot(im, x, y + 2, GREEN[3])
            dot(im, x + 1, y + 3, GREEN[2])
    # jasna obwódka, żeby roślinka nie ginęła
    a = t.getchannel('A')
    rim = Image.new('RGBA', t.size)
    for y in range(t.height):
        for x in range(t.width):
            if not a.getpixel((x, y)) and any(0 <= x + i < t.width and 0 <= y + j < t.height and a.getpixel((x + i, y + j))
                                              for i, j in ((1, 0), (-1, 0), (0, 1), (0, -1))):
                dot(rim, x, y, FUR[2])
    im.alpha_composite(rim, (10, 13))
    im.alpha_composite(t, (10, 13))
    return im, 9, 9


PAPERS = {'choragiew': choragiew, 'zwoj': zwoj, 'pnacze': pnacze, 'dymny': dymny, 'nocny': nocny}


def paper(im, s, e, make):
    """Zwinięty wisi, póki dym się nie rozejdzie, potem środek powoli się odsłania."""
    k = smooth((s - ROLL) / 1.1) * (1 - smooth(e / .4))
    q, a, b = make(s, plant(s - ROLL - 1.2))
    body = q.height - a - b
    n = round(body * k)
    out = Image.new('RGBA', (q.width, a + n + b))
    out.alpha_composite(q.crop((0, 0, q.width, a + n)))
    out.alpha_composite(q.crop((0, q.height - b, q.width, q.height)), (0, a + n))
    im.alpha_composite(out, (32 - out.width // 2, 32 - out.height // 2))


KINDS.update({k: (lambda im, s, e, make=v: paper(im, s, e, make)) for k, v in PAPERS.items()})
NAMES.update(choragiew='2. chorągiewka', zwoj='3. stary zwój', pnacze='4. pnącze (jak menu)', dymny='5. z dymu', nocny='6. nocny z runami')


def draw(kind, s, e=-1.):
    im = Image.new('RGBA', (64, 64))
    KINDS[kind](im, s, e)
    return im


def film(kind):
    paper = kind == 'rolka' or kind in PAPERS       # ma się najpierw zwinąć

    F = Film(W, H, FLOOR)
    gone = CLICK + (.45 if paper else 0)  # rolka najpierw się zwija
    size = (15, 9) if paper else (17, 19)
    smoke = [Puf(KX, KY, *size, T0, 3, 33)]
    if kind != 'banka':
        smoke.append(Puf(KX, KY, *size, gone, 8, 33))
    wave = CLICK + .35
    end = wave + length('macha')
    while F.t < end + 1.4:
        t = F.t
        F.begin()
        if 0 <= t - T0 - .15 < length('ucho'):
            f, x = seated('ucho', t - T0 - .15, False)
        elif wave <= t < end:
            f, x = seated('macha', t - wave, False)
        else:
            f, x = seated('siedzi', t if t < wave else t - end)
        F.cat(f or play('siedzi', 0), x)
        s = t - T0 - Puf.COVER
        if s >= 0 and t < (gone + .8 if kind == 'banka' else gone + Puf.COVER):
            F.put(draw(kind, s, t - CLICK), KX - 32 - (5 if kind == 'mysl' else 2 if kind == 'konewka' else 0), KY - 32 + math.sin(s * 2) * 2.2)
        for p in smoke:
            p.draw(F, t)
        u = t - wave - .2
        if 0 < u < 1.8:
            F.put(HEART, CX + 14, 34 - 9 * u, min(1, u / .3, (1.8 - u) / .7))
        k = smooth((t - CLICK + 1.3) / .9)
        if CLICK - 1.3 < t < CLICK + 1:
            F.put(ARROW, 160 + (KX + 2 - 160) * k + max(0, t - CLICK - .3) * 80, 100 + (KY + 4 - 100) * k + (0 <= t - CLICK < .15))
        F.end()
    return F


def gif(frames, name, ts=(1.5, 2.4, 3.4, 5.5, 8.3, 8.9, 9.6)):
    pal = Image.new('RGB', (frames[0].width, frames[0].height * len(ts)))
    for i, t in enumerate(ts):
        pal.paste(frames[int(t * FPS)], (0, i * frames[0].height))
    ImageDraw.Draw(pal).rectangle((0, 0, 60, 60), fill=(222, 72, 72))   # czerwień serduszka
    pal = pal.quantize(256, method=Image.Quantize.MEDIANCUT)
    out = [f.quantize(palette=pal, dither=0) for f in frames]
    out[0].save(OUT / f'roslinka_{name}.gif', save_all=True, append_images=out[1:], duration=1000 // FPS, loop=0)


FONT = ImageFont.truetype('/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf', 12)


def together(films, name):
    w, h, top = W * 2, H * 2, 20
    out = []
    for row in zip(*(f.out for f in films.values())):
        im = Image.new('RGB', (w * 3 + 8, (h + top) * 2 + 4), (20, 20, 23))
        for i, (q, kind) in enumerate(zip(row, films)):
            x, y = i % 3 * (w + 4), i // 3 * (h + top + 4)
            ImageDraw.Draw(im).text((x + 6, y + 3), NAMES[kind], font=FONT, fill=FUR[0])
            im.paste(q.resize((w, h), 0), (x, y + top))
        out.append(im)
    gif(out, name)


DROPS = {on: art(['...c....', '...c....', '..ccc...', '.cwccc..', '.cwccc..', '.ccccc..', '..ccc...'] if on else
              ['...t....', '...t....', '..t.t...', '.t...t..', '.t...t..', '.t...t..', '..ttt...'],
              {'c': BLUE[2], 'w': (240, 250, 252), 't': FUR[2]}) for on in (True, False)}


def menu():
    """Menu narysowane tak jak w menu.go, z nową pozycją włączoną i wyłączoną."""
    load = lambda n: Image.open(A / f'{n}.png').convert('RGBA')
    x2 = lambda q: q.resize((q.width * 2, q.height * 2), 0)
    keys = ['poglaszcz', 'spac', 'pobaw', 'czytaj', 'przeciagnij', 'tempo_1', 'WODA', 'wiekszy', 'mniejszy', 'start_on', 'zamknij']
    top, mid, low = x2(load('menu_gora')), load('menu_srodek'), x2(load('menu_dol'))
    h = 62 + len(keys) * 22 + 36
    sheet = Image.new('RGBA', (2 * 232 + 48, h + 32), (45, 45, 50, 255))
    for n, on in enumerate((True, False)):
        m = Image.new('RGBA', (232, h))
        m.alpha_composite(top)
        m.alpha_composite(mid.resize((232, h - top.height - low.height), 0), (0, top.height))
        m.alpha_composite(low, (0, h - low.height))
        t = load('lbl_tytul')
        m.alpha_composite(t, ((232 - t.width) // 2, 33))
        q = ImageDraw.Draw(m)
        q.rectangle((76, 54, 155, 55), fill=(93, 68, 56))
        # w połowie pustego miejsca (prawa odrobinę wyżej), te same liczby w deseczki.go: z lewej od liścia do dolnego zawijasa, z prawej od górnego zawijasa do liścia
        half = h // 2
        for side, x, y in (('lewa', 4, (57 + half - 42) // 2 - 24), ('prawa', 97, (33 + half - 60) // 2 - 27)):
            m.alpha_composite(x2(load('deska_' + side)), (x * 2, y * 2))
        for i, k in enumerate(keys):
            y = 62 + i * 22
            if k == 'WODA':
                q.rectangle((36, y + 2, 195, y + 19), fill=(80, 88, 48), outline=(118, 126, 70))
                ico, lab = DROPS[on], None
                q.text((64, y + 3), 'Picie wody: ' + ('wł.' if on else 'wył.'), font=FONT, fill=FUR[0])
            else:
                ico, lab = load('ico_' + k), load('lbl_' + ('start' if k == 'start_on' else k))
                m.alpha_composite(lab, (63, y + (22 - lab.height) // 2))
            m.alpha_composite(x2(ico), (42, y + (11 - ico.height) // 2 * 2))
        sheet.alpha_composite(m, (16 + n * 248, 16))
    sheet.convert('RGB').save(OUT / 'menu_woda.png')


def label(name, t):
    q = Image.new('RGBA', (round(FONT.getlength(t)) + 3, 17), (*FUR[0], 0))
    ImageDraw.Draw(q).text((1, 1), t, font=FONT, fill=(*FUR[0], 255))
    q.save(A / f'lbl_{name}.png')


def zasoby():
    """Pergamin z pnączem, klatki roślinki (20 na sekundę), dym i pozycja menu do programu (woda.go)."""
    empty = Image.new('RGBA', (24, 30))
    pnacze(0, empty)[0].save(A / 'pergamin.png', optimize=True)
    n = 71
    im = Image.new('RGBA', (24 * n, 30))
    for i in range(n):
        im.paste(plant(i / 20), (24 * i, 0))
    im.save(A / 'roslinka.png', optimize=True)
    pufs = [Puf(0, 0, 15, 9, 0, seed, 33) for seed in (3, 8)]
    (A / 'woda.json').write_text(json.dumps([[[round(v, 3) for v in b[2:]] for b in q.b] for q in pufs]))
    for on, name in ((True, 'woda_on'), (False, 'woda_off')):
        DROPS[on].save(A / f'ico_{name}.png')
        label(name, 'Picie wody: ' + ('wł.' if on else 'wył.'))


if __name__ == '__main__' and sys.argv[1:] == ['zasoby']:
    zasoby()
elif __name__ == '__main__':
    menu()
    ideas = [k for k in KINDS if k not in PAPERS]
    sets = {'pergaminy': ['rolka', *PAPERS], 'wszystkie': ideas}
    want = sys.argv[1] if len(sys.argv) > 1 else 'pergaminy'       # pergaminy | wszystkie
    films = {k: film(k) for k in sets[want]}
    for k, F in films.items():
        gif(F.out, k)
    together(films, want)
    if len(sys.argv) > 2:                           # klatki do obejrzenia
        ts = (.8, 1.65, 1.9, 2.4, 3.6, 5.5)
        s = Image.new('RGB', (len(ts) * 256, 6 * 256), (45, 45, 50))
        for r, k in enumerate(films):
            for c, t in enumerate(ts):
                q = draw(k, t).resize((256, 256), 0)
                s.paste(q, (c * 256, r * 256), q)
        s.save(sys.argv[2])
