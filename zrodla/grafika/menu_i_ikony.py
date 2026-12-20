"""Ramka i ikonki menu, obłoczki dymu, motyl, ikona programu (także dla Windows).

    python3 zrodla/grafika/menu_i_ikony.py
"""
import io
import struct
from PIL import Image, ImageDraw, ImageFont
from klatki import ROOT, FUR, OLIVE, leaf_mask, nearest

A = ROOT / 'zrodla/program/assets'
lum = lambda c: .3 * c[0] + .59 * c[1] + .11 * c[2]

# ---------- ramka menu (PixelLab) w kolorach kotka ----------
src = Image.open(ROOT / 'pixel-art/menu/ramka_pixellab.png').convert('RGBA')
GREEN = OLIVE + [(150, 158, 92)]
px = src.load()
for y in range(src.height):
    for x in range(src.width):
        r, g, b, a = px[x, y]
        if a < 128:
            px[x, y] = (0, 0, 0, 0)
            continue
        L = lum((r, g, b))
        if g > r * .93 and g > b * 1.15 and not (L > 150):
            c = GREEN[0 if L < 50 else 1 if L < 90 else 2 if L < 125 else 3]
        elif 21 <= x <= 88 and 23 <= y <= 118 and L < 75:
            c = (49, 35, 32)                       # spokojne tło pod napisami
        else:
            c = min(FUR, key=lambda p: abs(lum(p) - L))
        px[x, y] = (*c, 255)
box = src.getbbox()
EXTRA = 8                                          # poszerzenie w dwóch pustych miejscach górnej belki
cols = [x for x in range(box[0], box[2]) for _ in range(EXTRA + 1 if x in (46, 68) else 1)]
wide = Image.new('RGBA', (len(cols), src.height))
for i, x in enumerate(cols):
    wide.paste(src.crop((x, 0, x + 1, src.height)), (i, 0))
CUT = 69                                           # wiersz bez ozdób: program go powtarza
wide.crop((0, box[1], wide.width, CUT)).save(A / 'menu_gora.png')
wide.crop((0, CUT, wide.width, CUT + 1)).save(A / 'menu_srodek.png')
wide.crop((0, CUT + 1, wide.width, box[3])).save(A / 'menu_dol.png')
print('ramka', wide.width, 'gora', CUT - box[1], 'dol', box[3] - CUT - 1)

# ---------- małe rysunki ----------
COL = {'c': FUR[0], 't': FUR[2], 'm': FUR[4], 'd': FUR[10], 'G': OLIVE[1], 'L': OLIVE[2], 'H': GREEN[3], 'r': (206, 92, 88),
       'k': OLIVE[0]}


def art(rows, name=None):
    im = Image.new('RGBA', (max(map(len, rows)), len(rows)))
    for y, row in enumerate(rows):
        for x, ch in enumerate(row):
            if ch in COL:
                im.putpixel((x, y), (*COL[ch], 255))
    if name:
        im.save(A / f'{name}.png')
    return im


ICONS = {
    'poglaszcz': ['.rr..rr.', 'rcrrrrrr', 'rrrrrrrr', 'rrrrrrrr', '.rrrrrr.', '..rrrr..', '...rr...'],
    'spac': ['..ccc...', '.cct....', 'cct.....', 'cct.....', 'cct....c', '.cctttc.', '..cccc..'],
    'obudz': ['c..c..c.', '.c...c..', '..ccc...', 'c.ccc.c.', '..ccc...', '.c...c..', 'c..c..c.'],
    'czytaj': ['GGG.GGG.', 'GccGccG.', 'GttGttG.', 'GccGccG.', 'GttGttG.', 'GGGGGGG.', '...G....'],
    'przeciagnij': ['..cc.cc..', '..cc.cc..', 'cc.....cc', 'cc.ccc.cc', '..ccccc..', '.ccccccc.', '.ccccccc.', '..cc.cc..'],
    'pobaw': ['cc...cc.', 'cHc.cHc.', 'cHcdcHc.', '.ccdcc..', '..tdt...', '.tHdHt..', '.tt.tt..'],
    'wiekszy': ['...cc...', '...cc...', '...cc...', 'cccccccc', 'cccccccc', '...cc...', '...cc...', '...cc...'],
    'mniejszy': ['cccccccc', 'cccccccc'],
    'tempo_0': ['........', '........', '........', '........', 'cc......', 'cc......', 'cc......'],
    'tempo_1': ['........', '........', '...cc...', '...cc...', 'cc.cc...', 'cc.cc...', 'cc.cc...'],
    'tempo_2': ['......cc', '......cc', '...cc.cc', '...cc.cc', 'cc.cc.cc', 'cc.cc.cc', 'cc.cc.cc'],
    'tempo_3': ['cc......', 'cccc....', 'cccccc..', 'cccccccc', 'cccccc..', 'cccc....', 'cc......'],
    'nadol': ['...cc...', '...cc...', '...cc...', 'cc.cc.cc', '.cccccc.', '..cccc..', '...cc...', 'tttttttt'],
    'start_on': ['tttttt.H', 't.....HH', 't....HH.', 'tH..HH..', 'tHHHH.t.', 't.HH..t.', 'tttttt..'],
    'start_off': ['ttttttt.', 't.....t.', 't.....t.', 't.....t.', 't.....t.', 't.....t.', 'ttttttt.'],
    'zamknij': ['cc...cc.', 'ccc.ccc.', '.ccccc..', '..ccc...', '.ccccc..', 'ccc.ccc.', 'cc...cc.'],
}
for k, rows in ICONS.items():
    art(rows, f'ico_{k}')
art(['....cH', '.HHHcH', 'HHHcHH', 'HHcHH.', 'HcHH..', 'c.....'], 'listek')

# motyl: trzy fazy skrzydeł, 11x8
FLY = [['.GG.....GG.', 'GLLG...GLLG', 'GLHLGdGLHLG', 'GLcHLdLHcLG', '.GLLLdLLLG.', '..GHLdLHG..', '.GLLG.GLLG.', '..GG...GG..'],
       ['...G...G...', '..GLG.GLG..', '..GHLdLHG..', '..GcHdHcG..', '...GLdLG...', '...GHdHG...', '..GLG.GLG..', '...G...G...'],
       ['....G.G....', '....GLG....', '....LdL....', '....HdH....', '....LdL....', '....GdG....', '....GLG....', '.....G.....']]
strip = Image.new('RGBA', (33, 8))
for i, f in enumerate(FLY):
    strip.paste(art(f), (i * 11, 0))
strip.save(A / 'motylek.png')

# obłoczek dymu: rośnie, jaśnieje i rozpada się, 6 faz 16x14
BLOBS = [[(8, 8, 2.2)], [(7, 8, 3), (10, 7, 2.4)], [(6, 8, 3.4), (10, 8, 3.4), (8, 5, 3)],
         [(5, 8.5, 3.6), (11, 8.5, 3.4), (8, 5, 3.6)], [(4, 9, 2.6), (12, 8, 2.4), (8, 3.6, 2.3)],
         [(3.5, 7, 1.9), (12.5, 7, 1.7), (9, 3, 1.6)]]
strip = Image.new('RGBA', (96, 14))
for i, bl in enumerate(BLOBS):
    for y in range(14):
        for x in range(16):
            d = [(x + .5 - bx) ** 2 + (y + .5 - by) ** 2 - r * r for bx, by, r in bl]
            if min(d) > 0:
                continue
            bx, by, r = bl[d.index(min(d))]
            shade = (x + .5 - bx + y + .5 - by) / r    # światło z lewej góry
            c = FUR[(0 if shade < -.2 else 1 if shade < .7 else 2) + (1 if i > 3 else 0)]
            strip.putpixel((i * 16 + x, y), (*c, 255))
strip.save(A / 'dym.png')

# kłębek dymu z kichnięcia: okrągły, rośnie i maleje, 7 faz 11x11; chmurka powstaje z wielu kłębków
strip = Image.new('RGBA', (77, 11))
for i, r in enumerate((1.5, 2.5, 3.5, 4.5, 4.5, 3.5, 2.3)):
    for y in range(11):
        for x in range(11):
            dx, dy = x - 5, y - 5
            if dx * dx + dy * dy > r * r + .3:
                continue
            away = ((dx + r * .35) ** 2 + (dy + r * .4) ** 2) ** .5 / r    # światło z lewej góry
            strip.putpixel((i * 11 + x, y), (*FUR[0 if away < .85 else 1 if away < 1.2 else 2], 255))
strip.save(A / 'klebek.png')

# ---------- brakujące napisy (ten sam krój co pozostałe) ----------
font = ImageFont.truetype('/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf', 12)
for k, t in {'pobaw': 'Pobaw się', 'start': 'Start z systemem', 'tempo_0': 'Tempo: spokojne',
             'tempo_1': 'Tempo: zwykłe', 'tempo_2': 'Tempo: żywe', 'tempo_3': 'Tempo: pokaz'}.items():
    w = round(font.getlength(t)) + 3
    im = Image.new('RGBA', (w, 17), (*FUR[0], 0))
    ImageDraw.Draw(im).text((1, 1), t, font=font, fill=(*FUR[0], 255))
    im.save(A / f'lbl_{k}.png')

# ---------- ikona programu: główka i liść ----------
cat = Image.open(ROOT / 'pixel-art/bazy-256/siedzi_wyrownany.png').convert('RGBA')


def small(box, n):
    c = cat.crop(box)
    leaf = leaf_mask(c).resize((n, n), Image.BOX).load()
    s = c.convert('RGBa').resize((n, n), Image.BOX).convert('RGBA')
    p = s.load()
    for y in range(n):
        for x in range(n):
            r, g, b, a = p[x, y]
            if a < 120:
                p[x, y] = (0, 0, 0, 0)
            elif leaf[x, y] > 110:
                L = (r + g + b) / 3
                p[x, y] = (*GREEN[1 if L < 56 else 2 if L < 84 else 3], 255)
            else:
                p[x, y] = (*nearest((r, g, b)), 255)
    return s


BUST, HEAD = (42, 36, 220, 214), (64, 36, 206, 178)
i64 = small(BUST, 64)
icons = {256: i64.resize((256, 256), 0), 64: i64, 48: small(BUST, 48), 32: small(HEAD, 32), 16: small(HEAD, 16)}
icons[256].save(A / 'icon.png')
i64.save(A / 'icon64.png')
icons[32].save(A / 'icon32.png')


def syso(path, machine, rel):
    """Plik zasobów COFF z ikoną: `go build` dołącza go sam do Deus.exe."""
    pngs = []
    for n in sorted(icons):
        b = io.BytesIO()
        icons[n].save(b, 'PNG')
        pngs.append((n, b.getvalue()))
    grp = struct.pack('<HHH', 0, 1, len(pngs)) + b''.join(
        struct.pack('<BBBBHHIH', n % 256, n % 256, 0, 0, 1, 32, len(d), i + 1) for i, (n, d) in enumerate(pngs))
    blobs = [d for _, d in pngs] + [grp]
    k = len(pngs)
    head = lambda n: struct.pack('<IIHHHH', 0, 0, 0, 0, 0, n)
    # korzeń(2) -> typ 3 (k ikon) i typ 14 (1 grupa) -> język -> dane
    t3 = 16 + 2 * 8
    t14 = t3 + 16 + k * 8
    lang = t14 + 16 + 8
    data = lang + (k + 1) * 24
    out = head(2) + struct.pack('<IIII', 3, t3 | 1 << 31, 14, t14 | 1 << 31)
    out += head(k) + b''.join(struct.pack('<II', i + 1, (lang + i * 24) | 1 << 31) for i in range(k))
    out += head(1) + struct.pack('<II', 1, (lang + k * 24) | 1 << 31)
    out += b''.join(head(1) + struct.pack('<II', 1033, data + i * 16) for i in range(k + 1))
    pos, body, relocs = data + (k + 1) * 16, b'', b''
    for i, d in enumerate(blobs):
        relocs += struct.pack('<IIH', len(out), 0, rel)
        out += struct.pack('<IIII', pos + len(body), len(d), 0, 0)
        body += d + b'\0' * (-len(d) % 8)
    raw = out + body
    raw += b'\0' * (-len(raw) % 4)
    start = 20 + 40
    sec = b'.rsrc\0\0\0' + struct.pack('<IIIIIIHHI', 0, 0, len(raw), start, start + len(raw), 0, len(blobs), 0, 0x40000040)
    sym = b'.rsrc\0\0\0' + struct.pack('<IhHBB', 0, 1, 0, 3, 0)
    hdr = struct.pack('<HHIIIHH', machine, 1, 0, start + len(raw) + len(relocs), 1, 0, 0)
    path.write_bytes(hdr + sec + raw + relocs + sym + struct.pack('<I', 4))


syso(ROOT / 'zrodla/program/ikona_windows_amd64.syso', 0x8664, 3)
