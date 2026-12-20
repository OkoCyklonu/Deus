"""Deseczki z wyrytymi runami na ramce menu. Świecenie rysuje program (deseczki.go).

    python3 zrodla/grafika/deseczki.py

Zapisuje deski z cieniem do programu (deska_lewa.png, deska_prawa.png), a w pixel-art/probki/: ramka_deseczki_zwykla.png i ramka_deseczki_swieci.png (sama ramka,
przezroczyste tło) oraz deseczki_koncept.png (menu z napisami, obie wersje i zbliżenie desek).
"""
import random
from PIL import Image, ImageDraw, ImageFilter
from klatki import ROOT

A = ROOT / 'zrodla/program/assets'
OUT = ROOT / 'pixel-art/probki'
ITEMS = ['poglaszcz', 'spac', 'pobaw', 'czytaj', 'przeciagnij', 'tempo_1', 'wiekszy', 'mniejszy', 'start_off', 'zamknij']
# te same znaki i kolory co w aureola.go
RUNES = ['#.##.###.#..#..', '.#.#.#.#..#.###', '#.##.#.#.#.##.#', '##.#.###.#..#.#', '.#.###.#.#.##.#', '#..##.#.##.##..']
NEAR, GLOW = (190, 255, 178), (40, 176, 96)
# drewno w kolorach kotka i ramki, od cienia do światła
LINE, DARK, CUT = (40, 27, 26), (74, 54, 47), (40, 27, 26)
W0, W1, W2, W3 = (93, 68, 56), (124, 93, 76), (154, 120, 99), (186, 146, 121)
W, H = 13, 47

# lewa deska i prawa: środek x i góra na ramce, runy, ziarno słojów
PLANKS = [dict(x=4, y=64, signs=(0, 3, 1, 5, 2), seed=4), dict(x=97, y=39, signs=(4, 2, 0, 1, 3), seed=11)]


def plank(signs, seed):
    """Deseczka W x H i maska run."""
    rnd = random.Random(seed)
    im, cut = Image.new('RGBA', (W, H)), Image.new('L', (W, H))
    px = im.load()
    # poszarpane końce i lekko nierówne boki
    top = [rnd.choice((0, 1, 1, 2)) for _ in range(W)]
    bot = [rnd.choice((0, 1, 1, 2)) for _ in range(W)]
    top[0] = top[-1] = bot[0] = bot[-1] = 3
    nick = {(0, y) for y in (rnd.randrange(8, 18),)} | {(W - 1, y) for y in (rnd.randrange(24, 36),)}
    nick |= {(x, y + 1) for x, y in nick}
    inside = lambda x, y: 0 <= x < W and top[x] <= y < H - bot[x] and (x, y) not in nick
    grain = {}
    for x in range(2, W - 2):                       # słoje: długie pionowe kreski
        y = rnd.randrange(0, 9)
        while y < H:
            n = rnd.randrange(5, 13)
            c = rnd.choice((W0, W2, W2, None))
            for k in range(n):
                grain[x, y + k] = c
            y += n + rnd.randrange(3, 10)
    for y in range(H):
        for x in range(W):
            if not inside(x, y):
                continue
            edge = not (inside(x - 1, y) and inside(x + 1, y) and inside(x, y - 1) and inside(x, y + 1))
            if edge:
                c = LINE
            elif not inside(x - 2, y) or not inside(x, y - 2):
                c = W3                              # światło z lewej góry
            elif not inside(x + 2, y) or not inside(x, y + 2):
                c = W0
            else:
                c = grain.get((x, y)) or W1
            px[x, y] = (*c, 255)
    for y in (4, H - 5):                            # gwoździki
        px[W // 2, y] = (*LINE, 255)
        px[W // 2 - 1, y] = (*(230, 196, 167), 255)
    x0, y0 = (W - 3) // 2, 7
    for i, s in enumerate(signs):
        for k, ch in enumerate(RUNES[s]):
            if ch == '#':
                cut.putpixel((x0 + k % 3, y0 + i * 7 + k // 3), 255)
    c = cut.load()
    for y in range(1, H - 1):                       # spokojne drewno pod runami, jasna krawędź rowka po prawej i na dole
        for x in range(x0 - 1, x0 + 4):
            if 6 <= y <= H - 7 and px[x, y][:3] in (W0, W2):
                px[x, y] = (*W1, 255)
            if not c[x, y] and (c[x - 1, y] or c[x, y - 1]) and px[x, y][:3] != LINE:
                px[x, y] = (*W2, 255)
    for y in range(H):
        for x in range(W):
            if c[x, y]:
                px[x, y] = (*CUT, 255)
    return im, cut


def frame(n):
    top, mid, bot = (Image.open(A / f'menu_{q}.png').convert('RGBA') for q in ('gora', 'srodek', 'dol'))
    h = (62 + n * 22 + 36 + 1) // 2
    im = Image.new('RGBA', (top.width, h))
    im.paste(top, (0, 0))
    for y in range(top.height, h - bot.height):
        im.paste(mid, (0, y))
    im.paste(bot, (0, h - bot.height))
    return im


def with_planks(lit):
    """lit: jasność pięciu run od góry (0-1), albo jedna dla wszystkich."""
    lit = list(lit) if isinstance(lit, (list, tuple)) else [float(lit)] * 5
    im = frame(len(ITEMS))
    signs = Image.new('L', im.size)
    for P in PLANKS:
        p, cut = plank(P['signs'], P['seed'])
        shadow = Image.new('RGBA', im.size)          # cień deski na ramce
        shadow.paste((*LINE, 255), (P['x'] + 1, P['y'] + 1), p)
        a = Image.composite(shadow.getchannel('A'), Image.new('L', im.size), im.getchannel('A'))
        im.paste(LINE, (0, 0), a)
        im.alpha_composite(p, (P['x'], P['y']))
        for i, v in enumerate(lit):
            box = (0, 7 + i * 7, W, 12 + i * 7)
            signs.paste(cut.crop(box).point(lambda q: round(q * v)), (P['x'], P['y'] + box[1]))
    if any(lit):
        close, wide = (signs.filter(ImageFilter.GaussianBlur(s)).load() for s in (1.1, 3))
        glow = Image.new('RGBA', im.size)
        for y in range(im.height):
            for x in range(im.width):
                glow.putpixel((x, y), (*GLOW, min(170, round(.75 * close[x, y] + .9 * wide[x, y]))))
        im.alpha_composite(glow)
        im.paste((*NEAR, 255), (0, 0), signs)
    return im


def menu(im):
    """Menu jak w programie: 2 piksele ekranu na piksel ramki, z ikonkami i napisami."""
    big = im.resize((im.width * 2, im.height * 2), 0)
    t = Image.open(A / 'lbl_tytul.png').convert('RGBA')
    big.alpha_composite(t, ((big.width - t.width) // 2, 33))
    ImageDraw.Draw(big).rectangle((big.width // 2 - 40, 54, big.width // 2 + 39, 55), fill=(93, 68, 56, 255))
    for i, k in enumerate(ITEMS):
        y = 62 + i * 22
        ic = Image.open(A / f'ico_{k}.png').convert('RGBA')
        big.alpha_composite(ic.resize((ic.width * 2, ic.height * 2), 0), (42, y + (11 - ic.height) // 2 * 2))
        lb = Image.open(A / f"lbl_{'start' if k.startswith('start') else k}.png").convert('RGBA')
        big.alpha_composite(lb, (63, y + (22 - lb.height) // 2))
    return big


if __name__ == '__main__':
    mid = Image.open(A / 'menu_srodek.png').convert('RGBA').getchannel('A')
    for P, n in zip(PLANKS, ('lewa', 'prawa')):
        p, _ = plank(P['signs'], P['seed'])
        out = Image.new('RGBA', (W + 1, H + 1))
        out.paste((*LINE, 255), (1, 1), p)
        for x in range(W + 1):                      # cień pada tylko na ramkę
            if not mid.getpixel((P['x'] + x, 0)):
                out.paste((0, 0, 0, 0), (x, 0, x + 1, H + 1))
        out.alpha_composite(p)
        out.save(A / f'deska_{n}.png')
    both = [with_planks(False), with_planks(True)]
    for im, n in zip(both, ('zwykla', 'swieci')):
        im.save(OUT / f'ramka_deseczki_{n}.png')
    m = [menu(im) for im in both]
    m = [q.resize((q.width * 2, q.height * 2), 0) for q in m]
    z = 12
    zoom = [im.crop((P['x'] - 3, P['y'] - 3, P['x'] + W + 4, P['y'] + H + 3)) for P in PLANKS for im in both]
    zoom = [q.resize((q.width * z, q.height * z), 0) for q in zoom]
    gap = 24
    sheet = Image.new('RGBA', (sum(q.width for q in m) + sum(q.width for q in zoom) + gap * 7, m[0].height + 2 * gap), (45, 45, 50, 255))
    x = gap
    for q in m + zoom:
        sheet.alpha_composite(q, (x, (sheet.height - q.height) // 2))
        x += q.width + gap
    sheet.convert('RGB').save(OUT / 'deseczki_koncept.png')
    print(sheet.size)
