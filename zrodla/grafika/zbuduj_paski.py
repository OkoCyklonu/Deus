"""Składa wszystkie animacje (poza chodem, patrz chod.py) z klatek PixelLab i wpisuje je do anims.json.

    python3 zrodla/grafika/zbuduj_paski.py

Pierwsza i ostatnia klatka są podmieniane na dokładną pozę spoczynkową (siedzi, spi, stoi),
żeby przejścia nie skakały. Pola "in"/"out" mówią, o ile pikseli sztuki poza początkowa
i końcowa leżą od środka paska; program przesuwa o tyle okno.
"""
import json
from pathlib import Path
from PIL import Image, ImageChops, ImageDraw, ImageFilter
from klatki import ROOT, FUR, OLIVE, leaf_mask, nearest

ART = ROOT / 'pixel-art'
ASSETS = ROOT / 'zrodla/program/assets'
CW, CH = 512, 256              # wspólne płótno; 512 -> 202, 256 -> 101 px sztuki
OX = 128
TONGUE, MOUTH = (196, 98, 92), (70, 24, 28)

STOI = ART / 'stoi-pixellab/stoi_baza.png'
# Pętle spoczynkowe. eyes: elipsy oczu na surowej klatce (x, y, rx, ry).
#   Wariant a ma oczy z klatki 0 (zawsze otwarte), wariant b zostawia mrugnięcie generatora;
#   "lids" dorysowuje mrugnięcie tam, gdzie generator go nie dał.
LOOPS = {
    'siedzi': dict(fps=5.5, eyes=[(133, 117, 18, 17), (176, 120.5, 11.5, 16)], lids={3: 'half', 4: 'closed', 5: 'half'}),
    'tylem': dict(fps=5),
    'lezy': dict(fps=5, eyes=[(95, 214, 19, 15), (139, 198, 12, 18)], blink=True),
    'czyta': dict(fps=5, eyes=[(139, 148, 17, 15), (183, 144, 13, 16)], blink=True),
    'spi': dict(fps=4),
    'lewituje': dict(fps=6, air=True, fly=True),
    'zagladanie': dict(src='zaglada', fps=5, eyes=[(157, 163, 16, 14), (186, 140, 9, 15)], blink=True, wall=190),
}
# Na arkuszu koncepcyjnym kotek nie wszędzie jest narysowany w tej samej wielkości (siedzący ma
# głowę większą o ok. 15%). Mnożniki wyrównują głowy; w przejściach skala zmienia się płynnie.
SCALE = {'siedzi': .88, 'tylem': 1.04, 'czyta': 1.05, 'lezy': .95}
W8 = list(range(9))
KS_K = {1: .88, 2: .88, 3: .88, 4: .88, 5: .94, 6: 1.04}  # kotek maleje tu dopiero, gdy otwiera książkę
MACH = [0, 1, 2, 3, 4, 5, 4, 3, 2, 3, 4, 5, 6, 7, 8]
ZAS = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12]
# (klatka, sy): klatka pośrednia, ta sama poza przygnieciona w pionie do podłogi, żeby głowa opadała płynnie
ZASYPIA = [0, 1, 2, (2, .95), 3, (3, .95), 4, (4, .95), 5, 6, 7, 8, 9, 10, 11, 12]
KLADZIE = [0, 1, 2, (2, .925), 3, (3, .945), 4, 5, (5, .96), 6, 7, 8]
ZAS_DY = {2: 2, 3: 10, 4: 19, 5: 28, 6: 8, 7: -2, 8: -3, 9: -3, 10: -2, 11: -1}  # kot unosił się nad podłogę
MYJE = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16]
WST = list(range(9))
ANIMS = {
    'przeciaga': dict(src='przeciaganie-pixellab/klatki', seq=list(range(17)), a='stoi', b='stoi',
                      ms=[200, 130, 130, 130, 170] + [200] * 7 + [170, 130, 130, 130, 300]),
    'staje': dict(src='stoi-pixellab/zatrzymanie', seq=list(range(9)), dx=26, dy={i: -3 for i in range(1, 9)}, a='idzie', b='stoi',
                  ms=[110, 110, 110, 110, 110, 110, 110, 110, 250]),
    'wstaje': dict(src='wstaje-pixellab/klatki', seq=WST, a='siedzi', b='stoi',
                   ms=[130, 130, 110, 110, 110, 120, 120, 120, 250]),
    'siada': dict(src='wstaje-pixellab/klatki', seq=WST[::-1], a='stoi', b='siedzi',
                  ms=[200, 120, 120, 120, 110, 110, 110, 130, 130]),
    'ziewa': dict(src='ziewa-pixellab/klatki', seq=list(range(9)), a='siedzi', b='siedzi', mouth=True,
                  ms=[150, 220, 150, 240, 300, 300, 220, 260, 150]),
    'zasypia': dict(src='zasypia-pixellab/klatki', seq=ZASYPIA, dy=ZAS_DY, a='siedzi', b='spi',
                    # skrajne klatki są krótkie, bo te same pozy widać też tuż przed i tuż po pasku
                    ms=[60, 130, 170, 140, 150, 120, 130, 110, 120, 120, 120, 130, 140, 150, 160, 60]),
    'budzi': dict(src='zasypia-pixellab/klatki', seq=ZAS[::-1], dy=ZAS_DY, a='spi', b='siedzi',
                  ms=[250, 160, 150, 130, 110, 110, 110, 130, 160, 260, 260, 180, 150]),
    'myje': dict(src='myje-pixellab/klatki', seq=MYJE[:10] + MYJE[2:], a='siedzi', b='siedzi', mouth=True,
                 ms=[150, 150] + [190] * 16 + [170] * 4 + [160, 160, 160]),
}

# Generator gubi zieleń liścia: środek i promienie (x, y, rx, ry) na surowej klatce.
def _r(c, rx, ry):
    return {i: (x, y, rx, ry) for i, (x, y) in c.items()}


_WST = {1: (125, 188, 13, 10), **_r({2: (124.5, 186), 3: (125.5, 189.5), 4: (127, 182), 5: (126.5, 179.5),
                                    6: (126.5, 176)}, 11.5, 10)}
_ZAS = {**_r({1: (142, 191.5), 2: (141.5, 191.5), 3: (138, 190), 4: (130, 188)}, 14, 11.5), 5: (127, 182, 9, 8)}
LEAF = {
    'staje': _r({1: (120, 181), 2: (114.5, 181.5), 3: (108.5, 180), 4: (102.5, 178), 5: (98.5, 178), 6: (99, 178),
                 7: (99, 178)}, 10.5, 10.5),
    'wstaje': _WST, 'siada': _WST, 'zasypia': _ZAS, 'budzi': _ZAS,
    'ziewa': _r({1: (143.5, 191), 2: (144, 190), 3: (145, 189), 4: (145, 189), 5: (145, 189), 6: (144.5, 189),
                 7: (144, 191)}, 14, 12),
    'myje': _r({**{i: (139.5, 184) for i in range(2, 14)}, 14: (139, 185.5), 15: (141.5, 190)}, 14.5, 12.5),
}


# Okładka książki na klatkach ksiazka-pixellab (generator zrobił ją brązową).
BOOK = {
    2: [(84, 176), (98, 160), (102, 165), (102, 205), (92, 214), (84, 218)],
    3: [(90, 156), (95, 158), (96, 185), (88, 212), (82, 214), (81, 175), (88, 170)],
    4: [(130, 144), (157, 178), (162, 181), (150, 214), (138, 218), (124, 195), (133, 185), (131, 171), (124, 168)],
    5: [(153, 147), (180, 179), (190, 180), (184, 205), (176, 217), (167, 218), (150, 195), (153, 188), (154, 176), (146, 168)],
}


def paint_book(im, poly):
    m = Image.new('L', im.size)
    ImageDraw.Draw(m).polygon(poly, fill=255)
    px, M = im.load(), m.load()
    for y in range(im.height):
        for x in range(im.width):
            r, g, b, a = px[x, y]
            if M[x, y] and a and 36 < (r + g + b) / 3 < 112:
                px[x, y] = (r, round(r * .95), round(r * .55), a)


def paint_leaf(im, box):
    cx, cy, rx, ry = box[0], box[1], box[2] * .84, box[3] * .84
    px = im.load()
    for y in range(int(cy - ry), int(cy + ry) + 2):
        for x in range(int(cx - rx), int(cx + rx) + 2):
            r, g, b, a = px[x, y]
            if a and ((x - cx) / rx) ** 2 + ((y - cy) / ry) ** 2 <= 1 and 36 < (r + g + b) / 3 < 112:
                px[x, y] = (r, round(r * .95), round(r * .55), a)


SIT_N = None


def fly_eyes(im):
    """Otwarte oczy w locie: przeniesione z siedzącej pozy i obrócone zgodnie z przechyleniem głowy."""
    global SIT_N
    if SIT_N is None:
        SIT_N = Image.open(ART / 'bazy-256/siedzi_wyrownany.png').convert('RGBA')
    for sx, sy, rx, ry, tx, ty in ((133, 132, 16, 17, 153, 96), (172, 134, 10.5, 15, 188, 111)):
        c = SIT_N.crop((sx - 30, sy - 30, sx + 30, sy + 30))
        m = Image.new('L', (60, 60))
        ImageDraw.Draw(m).ellipse((30 - rx, 30 - ry, 30 + rx, 30 + ry), fill=255)
        c, m = (q.resize((240, 240), 0).rotate(-20, Image.BICUBIC).resize((60, 60), Image.BOX) for q in (c, m))
        rgb = Image.merge('RGBA', (*c.split()[:3], Image.new('L', c.size, 255)))
        im.paste(rgb, (tx - 30, ty - 30), m)


def fly_edit(im, i):
    if i >= 5:
        fly_eyes(im)


ANIMS.update({
    'macha': dict(src='macha-pixellab/klatki', seq=MACH, a='siedzi', b='siedzi', mouth=True,
                  ms=[90, 120] + [140] * 10 + [130, 130, 130]),
    'kladzie': dict(src='kladzie-pixellab/klatki', seq=KLADZIE, a='siedzi', b='lezy',
                    ms=[60, 90, 110, 100, 110, 100, 120, 120, 110, 120, 130, 60]),
    'podnosi': dict(src='kladzie-pixellab/klatki', seq=W8[::-1], a='lezy', b='siedzi',
                    ms=[130, 120, 120, 140, 130, 130, 120, 120, 120]),
    'ksiazka': dict(src='ksiazka-pixellab/klatki', k=KS_K, seq=W8, a='siedzi', b='czyta',
                    ms=[130, 160, 180, 180, 200, 200, 180, 160, 160]),
    'odklada': dict(src='ksiazka-pixellab/klatki', k=KS_K, seq=W8[::-1], a='czyta', b='siedzi',
                    ms=[130, 130, 150, 170, 170, 160, 160, 140, 120]),
    'wzlatuje': dict(src='wzlatuje-pixellab/klatki', edit=fly_edit, seq=W8, a='siedzi', b='lewituje',
                     ms=[130, 180, 170, 160, 150, 150, 150, 150, 150]),
    'laduje': dict(src='wzlatuje-pixellab/klatki', edit=fly_edit, seq=W8[::-1], a='lewituje', b='siedzi',
                   ms=[110, 110, 110, 110, 120, 130, 140, 150, 120]),
    # klatki robione od póz już wyrównanych, stąd scaled; powrót to osobny ruch, nie film od tyłu
    'odwraca': dict(src='odwraca-pixellab/klatki-v2', seq=W8, a='siedzi', b='tylem', scaled=True,
                    ms=[120, 140, 140, 130, 130, 130, 130, 140, 140]),
    'wraca': dict(src='wraca-pixellab/klatki', seq=W8, a='tylem', b='siedzi', scaled=True,
                  ms=[140, 200, 150, 130, 130, 130, 130, 140, 130]),
    'wychyla': dict(src='wychyla-pixellab/klatki', seq=W8[1:], dy={2: 40, 3: 34, 4: 24, 5: 6}, b='zagladanie',
                    wall=190, ms=[100, 220, 260, 200, 140, 130, 130, 130]),
    'chowa': dict(src='wychyla-pixellab/klatki', seq=W8[:0:-1], dy={2: 40, 3: 34, 4: 24, 5: 6}, a='zagladanie',
                  wall=190, ms=[100, 90, 90, 90, 90, 90, 90, 100]),
})
# Nowe ruchy (od póz wyrównanych): zostawiamy samego kota, bez ptaszka i kulek dorysowanych przez generator.
def solo(im, i):
    clean(im, 3000)


def no_sparks(im, i):
    """Usuwa cienkie kreski, które generator narysował nad łapką przy uchu."""
    if 2 <= i <= 6:
        box = (70, 60, 104, 101)
        a = im.getchannel('A')
        opened = a.filter(ImageFilter.MinFilter(5)).filter(ImageFilter.MaxFilter(5))
        a.paste(ImageChops.darker(a, opened).crop(box), box[:2])
        im.putalpha(a)


# dwie rundy łapania: po pierwszej motyl odlatuje kawałek i wraca
_LAP, _LAP_MS = [4, 5, 6, 7, 8, 9, 10, 11, 12, 9, 10, 11, 12], [170, 150, 170, 170, 190, 170, 150, 150, 170, 170, 150, 150, 170]
MOT = [0, 1, 2, 3, *_LAP, 13, 14, 2, 3, *_LAP, 9, 10, 11, 12, 13, 14, 15, 16]
MOT_MS = [260, 260, 240, 190, *_LAP_MS, 240, 340, 350, 230, *_LAP_MS, 170, 150, 150, 170, 180, 220, 240, 200]
SKA = [0, 1, 2, 3, 4, 5, 4, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16]
ANIMS.update({
    # puff: skąd leci obłoczek (surowe px); program wypuszcza go na piątej klatce paska
    'kicha': dict(src='kicha-pixellab/klatki', seq=[0, 1, 2, 2, 3, 4, 5, 6, 5, 6, 7, 8], a='siedzi', b='siedzi',
                  scaled=True, edit=solo, puff=(200, 176), ms=[160, 200, 260, 260, 90, 260, 120, 120, 120, 160, 200, 160]),
    # drapanie się (przednią i tylną łapką): nieużywane w programie, paski tylko w pixel-art/animacje
    'drapie': dict(src='drapie_przod-pixellab/klatki', unused=True, seq=[0, 1, 2, 3, 2, 3, 4, 5, 4, 5, 6, 3, 6, 5, 4, 3, 2, 7, 8],
                   a='siedzi', b='siedzi', scaled=True, edit=no_sparks,
                   ms=[140, 150, 130] + [95] * 13 + [130, 150, 140]),
    'drapie_tylna': dict(src='drapie-pixellab/klatki', unused=True, seq=[0, 1, 6, 3, 6, 4, 6, 5, 6, 3, 6, 4, 6, 5, 6, 3, 7, 8], a='siedzi',
                   b='siedzi', scaled=True, ms=[140, 150, 110] + [75] * 13 + [150, 140]),
    'ucho': dict(src='ucho-pixellab/klatki', seq=[0, 1, 2, 6, 1, 3, 6, 7, 8], a='siedzi', b='siedzi', scaled=True,
                 ms=[80, 55, 70, 55, 55, 80, 60, 90, 120]),
    # fly: tor motyla (surowe px), po jednym punkcie na klatkę; motyla rysuje program
    'motyl': dict(src='motyl-pixellab/klatki', seq=MOT, a='siedzi', b='siedzi', scaled=True, edit=solo,
                  ms=MOT_MS,
                  fly={0: (252, 14), 1: (244, 32), 2: (227, 40), 3: (212, 37), 4: (190, 32), 5: (172, 38), 6: (161, 32),
                       7: (166, 20), 8: (182, 18), 9: (197, 30), 10: (204, 46), 11: (210, 60), 12: (214, 44),
                       13: (222, 37), 14: (237, 30), 15: (248, 20), 16: (256, 8)}),
    # move: o ile px sztuki kot przesuwa się do przodu w trakcie klatki
    'skacze': dict(src='skacze-pixellab/klatki', seq=SKA, a='stoi', b='stoi', scaled=True,
                   move={8: 8, 9: 18, 10: 18, 11: 4},
                   ms=[180, 170, 150] + [130] * 7 + [130, 150, 100, 120, 120, 110, 150, 170, 150, 200]),
})
_L = lambda d, rx=13, ry=11: _r(d, rx, ry)
LEAF_NEW = {
    'kicha': _L({1: (140, 193), 2: (138, 189), 3: (146, 204), 4: (146, 204), 5: (145, 203), 6: (144, 202), 7: (143, 201)}),
    'drapie': _L({1: (137, 201), 2: (133, 202), 3: (133, 202), 4: (134, 202), 5: (133, 202), 6: (134, 202), 7: (137, 201)}),
    'drapie_tylna': _L({1: (142, 198), 3: (142, 195), 4: (142, 195), 5: (142, 195), 6: (142, 197), 7: (142, 198)}),
    'ucho': _L({i: (142, 199) for i in range(1, 8)}),
    'motyl': _L({1: (142, 199), 2: (144, 195), 4: (148, 188), 5: (156, 181), 6: (155, 182), 7: (151, 186), 8: (149, 187),
                 9: (148, 188), 10: (153, 183), 11: (155, 181), 12: (151, 186), 13: (146, 191), 15: (145, 198)}),
    'skacze': _L({1: (129, 182), 2: (126, 188), 3: (121, 187), 4: (124, 188), 5: (130, 190), 6: (134, 194), 7: (134, 189),
                  8: (118, 139), 9: (115, 137), 10: (114, 147), 11: (116, 181), 12: (124, 196), 13: (130, 199),
                  14: (128, 185)}, 11, 11),
}
_KL = {1: (144, 192.5, 14, 12), 2: (124.5, 190, 14, 11), 3: (102, 213, 12, 8)}
_KS = {1: (144, 191.5, 14, 12), 2: (142, 188, 11, 11), 3: (145, 181, 11, 5)}
_WZ = {1: (152, 186.5, 12, 7), 3: (158, 183, 11, 8), **_r({4: (160.5, 175.5), 5: (160, 175.5), 6: (160, 175.5),
                                                          7: (160, 175.5)}, 12, 10.5)}
_OD = {1: (136.5, 198.5, 13, 11), 2: (120, 197.5, 13, 11), 3: (96, 197.5, 11, 13), 4: (75, 199, 7, 13), 5: (72, 196, 5, 11)}
_WR = _r({3: (179, 204), 4: (171, 208.5), 5: (162.5, 208.5), 6: (157.5, 204), 7: (149, 202.5)}, 12.5, 11)
LEAF.update({
    'siedzi': _r({i: (144, 192) for i in range(9)}, 14.5, 12.5),
    'macha': _r({i: (144, 191.7) for i in range(1, 8)}, 14.5, 12.5),
    'lewituje': _r({i: (160.5, 174.5) for i in range(8)}, 11.5, 10.5),
    'kladzie': _KL, 'podnosi': _KL, 'ksiazka': _KS, 'odklada': _KS, 'wzlatuje': _WZ, 'laduje': _WZ,
    'odwraca': _OD, 'wraca': _WR,
})


LEAF.update(LEAF_NEW)


def open_eyes(im, base, eyes):
    """Wkleja oczy z klatki bazowej, żeby w zwykłej pętli kot nie mrugał."""
    m = Image.new('L', im.size)
    d = ImageDraw.Draw(m)
    for x, y, rx, ry in eyes:
        d.ellipse((x - rx, y - ry, x + rx, y + ry), fill=255)
    im.paste(base, (0, 0), m)


def lids(im, eyes, how):
    d = ImageDraw.Draw(im)
    fur, line = (74, 54, 47, 255), (40, 27, 26, 255)
    for x, y, rx, ry in eyes:
        if how == 'closed':
            d.ellipse((x - rx, y - ry, x + rx, y + ry), fill=fur)
            d.arc((x - rx + 1, y - ry * .55, x + rx - 1, y + ry * .62), 15, 165, fill=line, width=4)
        else:
            d.pieslice((x - rx, y - ry, x + rx, y + ry), 180, 360, fill=fur)
            d.line((x - rx + 1, y, x + rx - 1, y), fill=line, width=4)


def clean(im, least=60):
    """Usuwa pyłki: oderwane plamki mniejsze niż `least` pikseli."""
    px, (w, h) = im.load(), im.size
    left = {(x, y) for y in range(h) for x in range(w) if px[x, y][3]}
    while left:
        s = left.pop()
        comp, st = [s], [s]
        while st:
            x, y = st.pop()
            for n in ((x+1, y), (x-1, y), (x, y+1), (x, y-1), (x+1, y+1), (x-1, y-1), (x+1, y-1), (x-1, y+1)):
                if n in left:
                    left.remove(n)
                    comp.append(n)
                    st.append(n)
        if len(comp) < least:
            for q in comp:
                px[q] = (0, 0, 0, 0)


def mask(im, test):
    m = Image.new('L', im.size)
    m.putdata([255 if q[3] and test(*q[:3]) else 0 for q in im.getdata()])
    return m.resize((202, 101), Image.BOX).load()


def convert(path, dx=0, dy=0, mouth=False, leafbox=None, edit=None, wall=None, k=1, sy=1):
    src = Image.open(path).convert('RGBA')
    if wall:
        src.paste((0, 0, 0, 0), (wall, 0, src.width, src.height))
    clean(src)
    if edit:
        edit(src)
    if 'ksiazka' in str(path) and int(Path(path).stem) in BOOK:
        paint_book(src, BOOK[int(Path(path).stem)])
    if leafbox:
        paint_leaf(src, leafbox)
    im = Image.new('RGBA', (CW, CH))
    if k != 1 or sy != 1:  # skalowanie względem środka podłogi (128, 252)
        size = round(src.width * k), round(src.height * k * sy)
        src = src.convert('RGBa').resize(size, Image.LANCZOS).convert('RGBA')
        src.putalpha(src.getchannel('A').point(lambda v: 255 if v >= 128 else 0))
    ox, oy = OX + dx + round(128 - 128 * k), dy + round(252 - 252 * k)
    if sy != 1:  # łapy zostają na podłodze
        oy += round((252 - dy) * k * (1 - sy))
    im.paste(src, (ox, oy))
    leaf = leaf_mask(im)
    if leafbox and 'ksiazka' not in str(path):  # tylko liść, bez koralików przy pasku
        x, y, rx, ry = (q * k for q in leafbox)
        y, ry = y * sy, ry * sy
        only = Image.new('L', im.size)
        ImageDraw.Draw(only).ellipse((ox + x - rx, oy + y - ry, ox + x + rx, oy + y + ry), fill=255)
        leaf = ImageChops.multiply(leaf, only)
    leaf = leaf.resize((202, 101), Image.BOX).load()
    red = mask(im, lambda r, g, b: r > 130 and r - g > 70) if mouth else None
    dark = mask(im, lambda r, g, b: r < 130 and r - g > 26 and g < 32) if mouth else None
    im.putalpha(im.getchannel('A').filter(ImageFilter.MinFilter(3)))
    sm = im.convert('RGBa').resize((202, 101), Image.BOX).convert('RGBA')
    px = sm.load()
    for y in range(101):
        for x in range(202):
            r, g, b, a = px[x, y]
            if a <= 120:
                px[x, y] = (0, 0, 0, 0)
                continue
            if mouth and red[x, y] > 110:
                c = TONGUE
            elif mouth and dark[x, y] > 110:
                c = MOUTH
            elif leaf[x, y] > 110:
                lum = (r + g + b) / 3
                c = OLIVE[0 if lum < 56 else 1 if lum < 80 else 2]
            else:
                c = nearest((r, g, b))
            px[x, y] = (*c, 255)
    return sm


# Ciemne plamki na jasnym pasie ogona (px paska), ślad po szwie z generatora.
SPECKS = {
    'wychyla': {4: [(35, 43)], 5: [(27, 46), (27, 47)], 6: [(22, 51), (22, 52)]},
    'zagladanie': {1: [(30, 51), (30, 50)], 2: [(27, 49)]},
}
SPECKS['chowa'] = {7 - i: q for i, q in SPECKS['wychyla'].items()}


def fix_tail(f, specks=()):
    """Zamalowuje dziurki (do 3 px) i plamki w ogonie kolorem jaśniejszego sąsiada z lewej lub prawej."""
    px, (w, h) = f.load(), f.size
    todo = set(specks)
    left = {(x, y) for y in range(h) for x in range(w) if not px[x, y][3]}
    while left:
        comp = [left.pop()]
        for x, y in comp:
            for n in ((x+1, y), (x-1, y), (x, y+1), (x, y-1)):
                if n in left:
                    left.remove(n)
                    comp.append(n)
        if len(comp) <= 3 and all(0 < x < w - 1 and 0 < y < h - 1 for x, y in comp):
            todo.update(comp)
    new = {}
    for x, y in todo:
        near = []
        for d in (-1, 1):
            X = x + d
            while (X, y) in todo:
                X += d
            near.append(px[X, y])
        new[x, y] = max((q for q in near if q[3]), key=lambda q: sum(q[:3]))
    for q, c in new.items():
        px[q] = c
    return f


META = json.loads((ASSETS / 'anims.json').read_text())


def rest(name):
    if name in META and name in LOOPS:
        m = META[name]
        return Image.open(ASSETS / f'{name}_a.png').convert('RGBA').crop((0, 0, m['w'], m['h'])), m['in']
    """Pierwsza klatka pozy spoczynkowej i położenie jej środka."""
    m = META[name]
    return Image.open(ASSETS / f'{name}_a.png').convert('RGBA').crop((0, 0, m['w'], m['h'])), 0


def align(frame, ref):
    """Nakłada `ref` na `frame` w najlepiej pasującym miejscu; zwraca klatkę i środek x."""
    bx, rb = frame.getbbox(), ref.getbbox()
    f, r = frame.convert('L').load(), ref.convert('L').load()
    fa, ra = frame.getchannel('A').load(), ref.getchannel('A').load()
    best = None
    y0 = bx[3] - rb[3]                     # ta sama podłoga
    for x0 in range(bx[0] - rb[0] - 5, bx[0] - rb[0] + 6):
        e = 0
        for y in range(rb[1], rb[3], 2):
            for x in range(rb[0], rb[2], 2):
                X, Y = x + x0, y + y0
                if 0 <= X < frame.width and 0 <= Y < frame.height:
                    e += abs(f[X, Y] - r[x, y]) if fa[X, Y] and ra[x, y] else 80 * (bool(fa[X, Y]) != bool(ra[x, y]))
        if best is None or e < best[0]:
            best = (e, x0)
    out = Image.new('RGBA', frame.size)
    out.paste(ref, (best[1], y0))
    return out, best[1] + ref.width // 2


FLOOR = convert(ART / 'siedzi-pixellab/klatki/0.png').getbbox()[3]
WALL_X = int((OX + 190) * 202 / CW)

for name, L in LOOPS.items():
    d = ART / f"{L.get('src', name)}-pixellab/klatki"
    base = Image.open(d / '0.png').convert('RGBA')
    eyes = L.get('eyes', [])
    strips = {'a': [], 'b': []}
    for i in range(8):
        def ed_a(im):
            if L.get('fly'):
                fly_eyes(im)
            if i and eyes:
                open_eyes(im, base, eyes)

        def ed_b(im):
            if L.get('fly') and i != 4:  # wariant b: mrugnięcie na klatce 4
                fly_eyes(im)
            if 'lids' in L:
                ed_a(im)
                if i in L['lids']:
                    lids(im, eyes, L['lids'][i])
        lb = LEAF.get(name, {}).get(i)
        strips['a'].append(convert(d / f'{i}.png', leafbox=lb, edit=ed_a, wall=L.get('wall'), k=SCALE.get(name, 1)))
        if eyes or L.get('fly'):
            strips['b'].append(convert(d / f'{i}.png', leafbox=lb, edit=ed_b, wall=L.get('wall'), k=SCALE.get(name, 1)))
    allf = strips['a'] + strips['b']
    bb = [f.getbbox() for f in allf]
    x0, x1 = min(q[0] for q in bb) - 1, max(q[2] for q in bb) + 1
    y0, y1 = min(q[1] for q in bb) - 1, max(q[3] for q in bb)
    if L.get('air'):
        y1 = FLOOR
    if L.get('wall'):
        y1 = WALL_FLOOR = bb[0][3]
    if L.get('wall'):
        x1 = WALL_X
    elif (x1 - x0) % 2:
        x1 += 1
    w, h = x1 - x0, y1 - y0
    for v, fr in strips.items():
        if fr:
            strip = Image.new('RGBA', (w * 8, h))
            for i, f in enumerate(fr):
                f = f.crop((x0, y0, x1, y1))
                strip.paste(fix_tail(f, SPECKS[name].get(i, ())) if L.get('wall') else f, (i * w, 0))
            strip.save(ASSETS / f'{name}_{v}.png')
            strip.save(ART / f'animacje/{name}_{v}.png')
    off = 0 if L.get('wall') else (bb[0][0] + bb[0][2]) // 2 - (x0 + w // 2)
    META[name] = {'w': w, 'h': h, 'frames': 8, 'fps': L['fps'], 'blink': bool(strips['b']), 'in': off, 'out': off}
    print(f'{name}: {w}x{h} srodek={off}', 'dol', {q[3] - y0 for q in bb}, 'lisc',
          [sum(1 for q in f.getdata() if q[3] and q[:3] in OLIVE) for f in strips['a']])

stoi = convert(STOI)
b = stoi.getbbox()
STOI_X = (b[0] + b[2]) // 2

for name, A in ANIMS.items():
    cache, fr = {}, []
    ka, kb = (1, 1) if A.get('scaled') else (SCALE.get(A.get(q), 1) for q in 'ab')
    last = max(q for q in A['seq'] if isinstance(q, int))
    if A['seq'][0] > A['seq'][-1]:
        ka, kb = kb, ka
    for q in A['seq']:
        i, sy = q if isinstance(q, tuple) else (q, 1)
        if q not in cache:
            k = A.get('k', {}).get(i, ka + (kb - ka) * i / last)
            cache[q] = convert(ART / A['src'] / f'{i}.png', A.get('dx', 0),
                               A.get('dy', {}).get(i, 0), A.get('mouth', False), LEAF.get(name, {}).get(i), wall=A.get('wall'), k=k, sy=sy,
                               edit=(lambda im, i=i: A['edit'](im, i)) if A.get('edit') else None)
            if sy != 1:  # zaokrąglenie nie może opuścić klatki pod podłogę
                low = max(0, cache[q].getbbox()[3] - FLOOR)
                cache[q] = ImageChops.offset(cache[q], 0, -low)
        fr.append(cache[q])
    pos = {}
    if A.get('wall'):  # przy krawędzi ekranu: pasek kończy się równo na ścianie
        ref = rest('zagladanie')[0]
        k = 0 if A.get('a') else -1
        f = Image.new('RGBA', fr[k].size)
        f.paste(ref, (WALL_X - ref.width, WALL_FLOOR - ref.height))
        fr[k] = f
    for key, k in (('a', 0), ('b', -1)):
        if A.get('wall'):
            break
        ref = A.get(key)
        if ref == 'stoi':
            fr[k], pos[key] = stoi, STOI_X
        elif ref:
            img, off = rest(ref)
            fr[k], c = align(fr[k], img)
            pos[key] = c + off
        else:
            q = fr[k].getbbox()
            pos[key] = (q[0] + q[2]) // 2
    bb = [f.getbbox() or (WALL_X - 2, 80, WALL_X, 90) for f in fr]
    x0, x1 = min(q[0] for q in bb) - 1, max(q[2] for q in bb) + 1
    y0, y1 = min(q[1] for q in bb) - 1, max(q[3] for q in bb)
    if (x1 - x0) % 2:
        x1 += 1
    if A.get('wall'):
        x1, y1 = WALL_X, WALL_FLOOR
    w, h = x1 - x0, y1 - y0
    assert w <= 100 and h <= 109, (name, w, h)  # tyle mieści okno
    strip = Image.new('RGBA', (w * len(fr), h))
    for i, f in enumerate(fr):
        f = f.crop((x0, y0, x1, y1))
        strip.paste(fix_tail(f, SPECKS[name].get(i, ())) if A.get('wall') else f, (i * w, 0))
    strip.save(ART / f'animacje/{name}_a.png')
    if A.get('unused'):
        META.pop(name, None)
        continue
    strip.save(ASSETS / f'{name}_a.png')
    mid = x0 + w // 2
    assert len(A['ms']) == len(fr), (name, len(A['ms']), len(fr))
    META[name] = {'w': w, 'h': h, 'frames': len(fr), 'fps': 8, 'blink': False, 'once': True,
                  'in': pos.get('a', mid) - mid, 'out': pos.get('b', mid) - mid, 'ms': A['ms']}
    def art(q):                             # surowe px -> px sztuki od środka paska i nad podłogą
        return [round((OX + q[0]) * 202 / CW - mid, 1), round((252 - q[1]) * 101 / CH, 1)]
    if 'fly' in A:
        META[name]['fly'] = [art(A['fly'][i]) for i in A['seq']]
    if 'puff' in A:
        META[name]['puff'] = art(A['puff'])
    if 'move' in A:
        META[name]['move'] = [A['move'].get(i, 0) for i in A['seq']]
    green = [sum(1 for q in f.getdata() if q[3] and q[:3] in OLIVE) for f in fr]
    print(f"{name}: {w}x{h} klatek={len(fr)} in={META[name]['in']} out={META[name]['out']} czas={sum(A['ms'])/1000}s")
    print('   dol', [q[3] - y0 for q in bb], 'lisc', green)

txt = ',\n'.join(f' {json.dumps(k)}: {json.dumps(v)}' for k, v in META.items())
(ASSETS / 'anims.json').write_text('{\n' + txt + '\n}\n')
