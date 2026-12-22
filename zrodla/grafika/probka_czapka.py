"""Czapka świąteczna: rysunek, podglądy i grafiki do programu (czapka.go).

    python3 zrodla/grafika/probka_czapka.py          (podglądy: pixel-art/probki/*czapka*)
    python3 zrodla/grafika/probka_czapka.py zasoby   (czapka.png, czapka_lot.png i czapka.json do programu)

Czapka jest liczona z kształtu, więc obraca się z głową bez poszarpanych krawędzi. Stożek jest ZA kotkiem,
a futerko i pompon PRZED nim, dzięki czemu uszy zostają na wierzchu bez żadnego maskowania.
"""
import json
import math
import random
import sys
from collections import Counter
from functools import lru_cache
from PIL import Image, ImageDraw
from klatki import FUR
from probka_aureoli import A, M, frames
from probka_pomysly import BG, FPS, OUT, Film, Puf, index, length

S = 8                                               # nadpróbkowanie
N = 64                                              # płótno czapki; środek futerka w (32, 40)
CX, CY = 32, 40
RED = {'o': (58, 20, 26), 'd': (112, 32, 36), 'm': (158, 46, 44), 'l': (192, 74, 58)}
GREEN = {'o': (32, 36, 24), 'd': (52, 56, 34), 'm': (80, 88, 48), 'l': (118, 126, 70)}
WHITE = {'o': FUR[6], 'd': FUR[2], 'm': FUR[0], 'l': (252, 238, 220)}

# kształty: (szerokość futerka, punkty osi stożka z promieniami, promień pompona)
SHAPES = {
    'mala': (8.5, [(0, -1, 8), (.6, -6, 6.6), (2, -11, 4.6), (5, -14.5, 3), (8.5, -14, 1.8), (10.5, -11.5, 1.2)], 2.9),
    'duza': (11, [(0, -1, 10.5), (.5, -7, 9), (2, -14, 6.6), (6, -19, 4.4), (11.5, -19.5, 2.8), (15.5, -15.5, 1.8)], 3.7),
    'stojaca': (8.5, [(0, -1, 8), (-.3, -6, 6.4), (.2, -11, 4.6), (1.4, -16, 2.8), (3.2, -20, 1.4)], 2.9),
}


def spline(pts, n=14):
    out, P = [], [pts[0]] + pts + [pts[-1]]
    for i in range(1, len(P) - 2):
        for k in range(n):
            u = k / n
            out.append(tuple(.5 * (2 * b + (c - a) * u + (2 * a - 5 * b + 4 * c - d) * u * u + (3 * b - a - 3 * c + d) * u ** 3)
                             for a, b, c, d in zip(*P[i - 1:i + 3])))
    return out + [pts[-1]]


def shrink(im):
    """Zmniejszenie S razy: w każdym polu wygrywa najczęstszy kolor."""
    out, src = Image.new('RGBA', (N, N)), im.load()
    for y in range(N):
        for x in range(N):
            c = Counter(src[x * S + i, y * S + j] for i in range(0, S, 2) for j in range(0, S, 2)).most_common(1)[0][0]
            if c[3]:
                out.putpixel((x, y), c)
    return out


@lru_cache(None)
def hat(shape='mala', deg=0, sway=0, color='red'):
    """(tył, przód): deg = pochylenie głowy (w prawo dodatnie), sway = o ile px czubek odchylił się od osi."""
    w, axis, pom = SHAPES[shape]
    C = RED if color == 'red' else GREEN
    a = math.radians(deg)
    n = len(axis) - 1
    axis = [(x + sway * (i / n) ** 2, y - abs(sway) * .15 * (i / n) ** 2, r) for i, (x, y, r) in enumerate(axis)]

    def at(x, y):
        return (CX + x * math.cos(a) - y * math.sin(a)) * S, (CY + x * math.sin(a) + y * math.cos(a)) * S

    def dot(d, x, y, r, c):
        X, Y = at(x, y)
        d.ellipse((X - r * S, Y - r * S, X + r * S, Y + r * S), fill=(*c, 255))
    back, front = Image.new('RGBA', (N * S, N * S)), Image.new('RGBA', (N * S, N * S))
    d, f = ImageDraw.Draw(back), ImageDraw.Draw(front)
    line = spline(axis)
    for c, k, off in (('o', 1, 0), ('d', -.0, 0), ('m', -1.0, -1.0), ('l', None, 0)):
        for x, y, r in line:
            if c == 'l':
                if r > 2.4:
                    dot(d, x - r * .45, y - r * .1, r * .28, C[c])
            else:
                dot(d, x + off * min(1, r / 4), y + off * .3, max(.5, r + k), C[c])
    # futerko: rząd kłębków na łuku czoła
    m = max(5, round(w / 1.7))
    puffs = [(-w + 2 * w * i / (m - 1), 1.6 * (abs(i / (m - 1) * 2 - 1)) ** 2, 2.35 + .35 * (i % 2)) for i in range(m)]
    px, py = axis[-1][0] + .6, axis[-1][1] + pom * .45
    for c, k, ox, oy in (('o', .8, 0, .25), ('d', 0, 0, 0), ('m', -.55, -.35, -.5), ('l', -1.6, -.5, -1.0)):
        for x, y, r in puffs:
            dot(f, x + ox, y + oy, r + k, WHITE[c])
        dot(f, px + ox * 1.4, py + oy * 1.2, pom + (k if c != 'l' else -1.7), WHITE[c])
    back, front = shrink(back), shrink(front)
    # kosmyk na czubku głowy nie może wystawać przez czapkę: środek stożka idzie też na wierzch
    b, g = back.load(), front.load()
    for y in range(N):
        for x in range(N):
            dx, dy = x + .5 - CX, y + .5 - CY
            u, v = dx * math.cos(a) + dy * math.sin(a), dy * math.cos(a) - dx * math.sin(a)
            if v > 1:                               # nic czerwonego pod futerkiem, widać to, gdy czapka spadnie
                b[x, y] = (0, 0, 0, 0)
            if abs(u - .5) < w * .55 and v < -1 and b[x, y][3] and not g[x, y][3]:
                g[x, y] = b[x, y]
    return back, front


def wear(im, x, y, back, front):
    """Kotek w czapce: (x, y) to środek futerka na klatce. Zwraca obraz z zapasem 20 px po bokach i u góry."""
    out = Image.new('RGBA', (im.width + 40, im.height + 20))
    X, Y = x + 20 - CX, y + 20 - CY
    for q, X0, Y0 in ((back, X, Y), (im, 20, 20), (front, X, Y)):
        big = Image.new('RGBA', out.size)
        big.paste(q, (round(X0), round(Y0)))
        out.alpha_composite(big)
    return out


# ---------- gdzie jest głowa ----------
def register(f, ref, box, r=7):
    """Przesunięcie głowy względem klatki ref, liczone po wzorach na czole."""
    A_, B = f.convert('RGBa').load(), ref.convert('RGBa').load()
    best = None
    for dx in range(-r, r + 1):
        for dy in range(-r, r + 1):
            e = n = 0
            for y in range(box[1], box[3]):
                for x in range(box[0], box[2]):
                    if 0 <= x + dx < f.width and 0 <= y + dy < f.height:
                        e += sum(abs(i - j) for i, j in zip(A_[x + dx, y + dy], B[x, y]))
                        n += 1
            if n and (best is None or e / n < best[0]):
                best = e / n, dx, dy
    return best[1], best[2]


def anchors():
    """Środek futerka i pochylenie w każdej klatce siedzących animacji."""
    sit = frames('siedzi')[0], (34, 17, 55, 31), (42, 18), 4
    m, z, w = frames('macha'), frames('ziewa'), frames('myje')
    wave, yawn, wash = (m[3], (18, 16, 44, 32), (29, 18), -8), (z[4], (20, 9, 46, 20), (33, 11), -13), (w[5], (33, 18, 52, 38), (43.5, 20.5), 12)
    plan = {'siedzi': [sit] * 8, 'ucho': [sit] * 9,
            'macha': [sit] + [None] + [wave] * 10 + [None] + [sit] * 2,
            'ziewa': [sit] * 2 + [None] + [yawn] * 4 + [sit] * 2,
            'myje': [sit] * 2 + [wash] * 21 + [sit] * 2}
    plan['kicha'] = [sit] + [None] * 10 + [sit]
    by_hand = {('kicha', 1): (41, 15, -1), ('kicha', 2): (36.5, 12.5, -13), ('kicha', 3): (37, 12.5, -13),
               **{('kicha', i): (47, 20, 6) for i in range(4, 11)},('macha', 1): (35, 18.5, 1), ('macha', 12): (35, 18.5, 1), ('ziewa', 2): (33.5, 14, -6)}
    b = frames('motyl')
    look, same = (b[5], (18, 10, 46, 30), (30.5, 13), -18), {tuple(f.tobytes()): i for i, f in reversed(list(enumerate(b)))}
    first = [same[tuple(f.tobytes())] for f in b]   # te same klatki powtarzają się w pasku
    plan['motyl'] = [sit if i in (0, 1, 40) else look if 4 <= i <= 12 else None for i in first]
    hand = {2: (37, 17, 1), 3: (32.5, 14.5, -9), 17: (35.5, 15.5, -6), 18: (38, 17.5, 1)}
    by_hand.update({('motyl', i): hand[k] for i, k in enumerate(first) if k in hand})
    out = {}
    for name, refs in plan.items():
        for i, (f, q) in enumerate(zip(frames(name), refs)):
            if q is None:
                out[name, i] = by_hand[name, i]
            else:
                dx, dy = register(f, q[0], q[1])
                out[name, i] = q[2][0] + dx, q[2][1] + dy, q[3]
    return out


POS = anchors()
for i_, (up_, deg_) in enumerate([(0, 0), (0, -3), (1, -7), (0, -3), (0, -3), (1, -7), (0, -3), (0, 0), (0, 0)]):
    x_, y_, d_ = POS['ucho', i_]                    # opadające ucho pociąga czapkę, a wracające ją podrzuca
    POS['ucho', i_] = x_ - (up_ > 0), y_ + up_, d_ + deg_


# ---------- film ----------
def film(shape, color='red'):
    F = Film(116, 116, 112)
    acts = ['siedzi', 'macha', 'siedzi', 'myje', 'siedzi', 'ziewa', 'siedzi']
    T, t = [], .0
    for n in acts:
        d = length(n) if M[n].get('once') else 8 / M[n]['fps']
        T.append((t, n))
        t += d
    down = length('siada')
    first, last, end = down + .35, down + t - .2, down + t + .45
    C = 58                                          # tu siedzi kotek
    puffs, tip, v, old = [], 0., 0., None
    while F.t < end + length('wstaje') + .7:
        t = F.t
        F.begin()
        hatted = first + .15 <= t < last + .15
        if t < down:
            n, i = 'siada', index('siada', t)
        elif t < end:
            start, n = [q for q in T if q[0] <= t - down + 1e-6][-1]
            i = index(n, t - down - start) if n in acts and t - down < T[-1][0] + 8 / 5.5 else index('siedzi', t - down)
        else:
            n, i = 'wstaje', index('wstaje', t - end)
        f = frames_(n)[i]
        cx = C + M['siedzi']['in'] - (M[n].get('out', 0) if n == 'siada' else M[n].get('in', 0))
        X, Y = round(cx) - f.width // 2, F.floor - f.height
        if (n, i) in POS:
            x, y, deg = POS[n, i]
            hx = X + x
            # pompon dogania głowę jak na sprężynie
            if old is not None:
                v += (-(hx - old) * 6) * .5
            v += -tip * 90 / FPS - v * 7 / FPS
            tip = max(-4, min(4, tip + v / FPS * 1.2))
            old = hx
            head = X + x, Y + y
        if hatted:
            back, front = hat(shape, deg, round(tip), color)
            F.put(back, X + x - CX, Y + y - CY)
            F.put(f, X, Y)
            F.put(front, X + x - CX, Y + y - CY)
        else:
            F.put(f, X, Y)
        for at, seed in ((first, 3), (last, 8)):
            if t >= at and len(puffs) < 1 + (at == last):
                puffs.append(Puf(*((head[0] + 4, head[1] - 11, 19, 16) if shape == 'duza' else (head[0] + 2, head[1] - 8, 14, 12)), at, seed))
        for q in puffs:
            q.draw(F, t)
        F.end()
    F.save(f'czapka_{shape}' + ('_zielona' if color != 'red' else ''))


# ---------- kichnięcie i trzepnięcie uchem ----------
class Fly:
    """Czapka zdmuchnięta z głowy: łuk do przodu, pełny obrót, małe odbicie i stoi na podłodze."""
    G, VX, VY, MID = 300, 36, -78, 9                # px/s², px/s; MID: środek czapki nad futerkiem

    def __init__(self, x, y, deg, floor, t0):
        a = math.radians(deg)
        self.x, self.y, self.deg, self.t0 = x + self.MID * math.sin(a), y - self.MID * math.cos(a), deg, t0
        self.low = floor - 4 - self.MID             # środek czapki stojącej na podłodze
        h = self.low - self.y
        self.fall = (-self.VY + (self.VY ** 2 + 2 * self.G * h) ** .5) / self.G
        self.hop, self.lands = .22, t0 + self.fall
        self.x1 = self.x + self.VX * self.fall

    def at(self, t):
        """Środek futerka, obrót i wychylenie czubka."""
        s, tip = t - self.t0, 0
        if s < self.fall:
            u = s / self.fall
            x, y, deg = self.x + self.VX * s, self.y + self.VY * s + self.G * s * s / 2, self.deg + (366 - self.deg) * u ** .9
            tip = -3
        else:
            r = s - self.fall
            k = min(1, r / self.hop)
            x, y, deg = self.x1 + 3 * k, self.low - 5 * 4 * k * (1 - k), 6 * (1 - k)
            tip = 4 * math.exp(-3.2 * r) * math.cos(r * 15)
        a = math.radians(deg)
        return x - self.MID * math.sin(a), y + self.MID * math.cos(a), round(deg / 6) * 6, round(tip)


def film_moves(name):
    """Samo kichnięcie albo samo trzepnięcie uchem, w czapce."""
    F = Film(132, 116, 112)
    C, rnd = 58, random.Random(4)
    pre, T = 1.0, length(name)
    blow = pre + sum(M['kicha']['ms'][:4]) / 1000
    back_ = pre + T + 1.5                           # tyle kotek patrzy na czapkę, zanim ona zniknie
    end = back_ + 2.6 if name == 'kicha' else pre + T + 1.0
    fly, puffs, tip, v, old = None, [], 0., 0., None
    while F.t < end - 1e-6:
        t = F.t
        F.begin()
        n, i = (name, index(name, t - pre)) if pre <= t < pre + T else ('siedzi', index('siedzi', t if t < pre else t - pre - T))
        f = frames_(n)[i]
        X, Y = C + M['siedzi']['in'] - M[n]['in'] - f.width // 2, F.floor - f.height
        x, y, deg = POS[n, i]
        hx, hy = X + x, Y + y
        if old is not None:
            v += -(hx - old[0]) * 3 + (hy - old[1]) * 1.5
        v += -tip * 90 / FPS - v * 7 / FPS
        tip = max(-4, min(4, tip + v / FPS * 1.2))
        old = hx, hy
        if name == 'kicha' and fly is None and t >= blow - 1e-6:
            fly = Fly(hx, hy, deg, F.floor, t)
            px, py = C + M['siedzi']['in'] - M[n]['in'] + 28.4, F.floor - 30
            for k in range(12):
                F.puff(px, py, rnd.uniform(6, 44), rnd.uniform(-26, 12), rnd.uniform(.9, 1.7), k * .025)
        if fly and not puffs and t >= back_:
            puffs = [Puf(fly.x1 + 5, F.floor - 13, 18, 14, t, 3), Puf(hx + 4, hy - 11, 19, 16, t + .3, 8)]
        on_floor = fly and t < back_ + .15
        on_head = not fly or t >= back_ + .45
        if on_head:
            b, g = hat('duza', deg, round(tip))
            F.put(b, hx - CX, hy - CY)
            F.put(f, X, Y)
            F.put(g, hx - CX, hy - CY)
        else:
            F.put(f, X, Y)
        if on_floor:
            x, y, deg, sway = fly.at(t)
            for q in hat('duza', deg % 360, sway):
                F.put(q, x - CX, y - CY)
        for q in puffs:
            q.draw(F, t)
        F.end()
    F.save('czapka_' + name)


_cache = {}


def frames_(n):
    return _cache.setdefault(n, frames(n))


def sheet():
    """Warianty obok siebie i ruch głowy klatka po klatce."""
    k, w, h = 4, 104, 106
    var = [('mala', 'red'), ('duza', 'red'), ('stojaca', 'red'), ('duza', 'green')]
    o = Image.new('RGBA', (w * k * len(var), h * k), (*BG, 255))
    for j, (sh, c) in enumerate(var):
        x, y, d = POS['siedzi', 0]
        q = wear(frames_('siedzi')[0], x, y, *hat(sh, d, 0, c))
        o.alpha_composite(q.resize((q.width * k, q.height * k), 0), (j * w * k, 0))
    o.convert('RGB').save(OUT / 'czapka_warianty.png')


def zasoby():
    """Duża czerwona czapka: wiersz = pochylenie, kolumny = wychylenie czubka od -4 do 4, każde jako tył i przód."""
    degs = sorted({d for _, _, d in POS.values()} | {0})
    im = Image.new('RGBA', (N * 18, N * len(degs)))
    for r, d in enumerate(degs):
        for c in range(9):
            for k, q in enumerate(hat('duza', d, c - 4)):
                im.paste(q, ((2 * c + k) * N, r * N))
    im.save(A / 'czapka.png', optimize=True)
    im = Image.new('RGBA', (N * 10, N * 6))         # lot: obrót co 6 stopni
    for i in range(60):
        b, g = hat('duza', i * 6, -3)
        b = b.copy()
        b.alpha_composite(g)
        im.paste(b, (i % 10 * N, i // 10 * N))
    im.save(A / 'czapka_lot.png', optimize=True)
    pos = {n: [[round(POS[n, i][0]), round(POS[n, i][1]), degs.index(POS[n, i][2])] for i in range(M[n]['frames'])]
           for n in sorted({n for n, _ in POS})}
    pufs = [Puf(0, 0, 19, 16, 0, 8), Puf(0, 0, 18, 14, 0, 3)]
    (A / 'czapka.json').write_text(json.dumps({
        'rows': len(degs), 'level': degs.index(0), 'pos': pos,
        'puffs': [[[round(v, 3) for v in b[2:]] for b in q.b] for q in pufs]}))
    print(degs, {n: len(v) for n, v in pos.items()})


if __name__ == '__main__' and sys.argv[1:] == ['zasoby']:
    zasoby()
elif __name__ == '__main__':
    sheet()
    for s_, c_ in (('mala', 'red'), ('duza', 'red')):
        film(s_, c_)
    film_moves('kicha')
    film_moves('ucho')
