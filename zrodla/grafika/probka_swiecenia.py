"""Podgląd: kiedy świecą runy na deseczkach menu (GIF; w programie robi to deseczki.go, z tymi samymi czasami).

    python3 zrodla/grafika/probka_swiecenia.py   ->  pixel-art/probki/deseczki_swiecenie.gif

Po otwarciu menu runy zapalają się od góry i gasną; świecą też, dopóki kursor jest na „Poczytaj”.
Zamknięcie jest natychmiastowe, bez efektu. Rozmiar jak na ekranie przy skali 2.
"""
import json
import math
from PIL import Image, ImageDraw
from deseczki import A, ITEMS, OUT, menu, with_planks

FPS = 20
OPEN, HOVER_IN, HOVER_OUT, CLOSE, END = 1.2, 4.3, 6.5, 8.2, 9.2
# otwarcie: start, odstęp między runami, rozjaśnianie jednej, pełny blask, gaśnięcie
START, STEP, RISE, HOLD, FADE = .12, .09, .16, .45, .8
HOV_STEP, HOV_RISE, HOV_FADE = .04, .12, .35        # najechanie na „Poczytaj”: szybciej

W, H = 340, 548
FX, FY = (W - 232) // 2, 36                         # lewy górny róg ramki
CX, CY = W // 2 - 100, H - 220 - 4                  # płótno kotka 100x110, skala 2
READ = ITEMS.index('czytaj')
ROW = FY + 62 + READ * 22

clamp = lambda v: max(0., min(1., v))
smooth = lambda v: clamp(v) ** 2 * (3 - 2 * clamp(v))


def level(t, i):
    s = t - OPEN - START
    full = 4 * STEP + RISE + HOLD                   # wszystkie gasną razem
    a = smooth((s - i * STEP) / RISE) * (1 - smooth((s - full) / FADE))
    b = smooth((t - HOVER_IN - i * HOV_STEP) / HOV_RISE) * (1 - smooth((t - HOVER_OUT) / HOV_FADE))
    b *= .92 + .08 * math.sin((t - HOVER_IN) * 2 * math.pi / 1.6 + math.pi / 2)
    return round(max(a, b), 2)


# kursor: (czas, x, y)
PATH = [(0, 300, 470), (.8, 178, 480), (OPEN + 1.9, 178, 480), (HOVER_IN, 168, ROW + 18), (HOVER_IN + .25, 160, ROW + 12),
        (HOVER_OUT - .2, 160, ROW + 12), (HOVER_OUT, 165, ROW + 26), (HOVER_OUT + .5, 200, ROW + 100),
        (7.4, 200, ROW + 100), (7.9, 318, 440), (CLOSE + .4, 318, 440), (END, 300, 470)]


def cursor(t):
    for (a, x0, y0), (b, x1, y1) in zip(PATH, PATH[1:]):
        if t <= b:
            k = smooth((t - a) / (b - a))
            return x0 + (x1 - x0) * k, y0 + (y1 - y0) * k
    return PATH[-1][1:]


META = json.loads((A / 'anims.json').read_text())['siedzi']
CAT = Image.open(A / 'siedzi_a.png').convert('RGBA')
SMOKE = Image.open(A / 'dym.png').convert('RGBA')
LEAF = Image.open(A / 'listek.png').convert('RGBA')
ARROW = [(0, 0), (0, 15), (4, 12), (7, 18), (9, 17), (7, 11), (11, 11)]
cache = {}


def menu_at(lit, hover):
    if (lit, hover) not in cache:
        im = with_planks(lit)
        if hover is not None:                       # podświetlenie jak w menu.go, pod napisami
            y = 31 + hover * 11
            d = ImageDraw.Draw(im)
            top = with_planks(lit)
            d.rectangle((19, y, 96, y + 10), fill=(118, 126, 70, 255))
            d.rectangle((18, y + 1, 97, y + 9), fill=(118, 126, 70, 255))
            d.rectangle((19, y + 1, 96, y + 9), fill=(80, 88, 48, 255))
            for box in ((0, 0, 18, im.height), (97, 0, im.width, im.height)):  # deski zostają na wierzchu
                im.paste(top.crop(box), box[:2])
        big = menu(im)
        if hover is not None:
            big.alpha_composite(LEAF.resize((LEAF.width * 2, LEAF.height * 2), 0), (232 - 36 - 18, 62 + hover * 22 + 5))
        cache[lit, hover] = big
    return cache[lit, hover]


def scene(t):
    im = Image.new('RGBA', (W, H), (45, 45, 50, 255))
    w, h = META['w'], META['h']
    f = int(t * META['fps']) % META['frames']
    im.alpha_composite(CAT.crop((f * w, 0, f * w + w, h)).resize((w * 2, h * 2), 0),
                       (CX + (100 - w) // 2 * 2, CY + (110 - h - 1) * 2))
    x, y = cursor(t)
    if OPEN <= t < CLOSE:
        for side in (0, 1):
            for i in range(3):
                a = (t + 3.6 * (i + .5 * side) / 3) % 3.6 / 3.6
                px = 52 + math.sin(a * 5 + i * 2) * 5
                px = 232 - px if side else px
                p = SMOKE.crop((int(a * 6) * 16, 0, int(a * 6) * 16 + 16, 14)).resize((32, 28), 0)
                p.putalpha(p.getchannel('A').point(lambda v: round(v * min(1, min(a, 1 - a) * 4) * .65)))
                im.alpha_composite(p, (FX + round((px - 16) / 2) * 2, max(0, FY + round((-2 - smooth(a) * 20) / 2) * 2)))
        row = int((y - FY - 62) // 22)
        hover = row if 0 <= row < len(ITEMS) and FX + 36 <= x < FX + 196 else None
        im.alpha_composite(menu_at(tuple(level(t, i) for i in range(5)), hover), (FX, FY))
    d = ImageDraw.Draw(im)
    for c in (OPEN, CLOSE):                         # kółko w chwili kliknięcia
        if -.1 <= t - c < .25:
            q = 7 + (t - c + .1) * 24
            d.ellipse((x - q, y - q, x + q, y + q), outline=(243, 214, 187, 255), width=2)
    d.polygon([(x + a, y + b) for a, b in ARROW], fill=(20, 20, 20, 255), outline=(255, 255, 255, 255))
    return im.convert('RGB')


if __name__ == '__main__':
    fr = [scene(i / FPS) for i in range(round(END * FPS))]
    # wspólna paleta, żeby kolory nie migotały między klatkami
    pick = [fr[round(t * FPS)] for t in (.2, OPEN + .5, OPEN + 1.0, OPEN + 1.5, HOVER_IN + 1, HOVER_OUT + .2)]
    sheet = Image.new('RGB', (W * len(pick), H))
    for i, q in enumerate(pick):
        sheet.paste(q, (i * W, 0))
    pal = min((sheet.quantize(256, method=m) for m in (Image.Quantize.MEDIANCUT, Image.Quantize.MAXCOVERAGE)),
              key=lambda p: sum(abs(a - b) for a, b in zip(sheet.resize((300, 80), 0).tobytes(), p.convert('RGB').resize((300, 80), 0).tobytes())))
    q = [f.quantize(palette=pal, dither=Image.Dither.NONE) for f in fr]
    q[0].save(OUT / 'deseczki_swiecenie.gif', save_all=True, append_images=q[1:], duration=1000 // FPS, loop=0, optimize=False)
