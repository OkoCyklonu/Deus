"""Wizualizacje pomysłów (tylko GIF-y, nie ma tego w programie), bez nowych klatek z generatora.

    python3 zrodla/grafika/probka_pomysly.py [usmiech] [motyl] [lisc] [prezent]
    python3 zrodla/grafika/probka_pomysly.py zasoby     (liść, motyl z książki i prezent do programu)

Wynik: pixel-art/probki/pomysl_*.gif
"""
import json
import math
import random
import sys
from PIL import Image, ImageFilter
from klatki import FUR, OLIVE, ROOT
from probka_aureoli import A, CORE, GLOW, M, OX, OY, RIM, frames, halo
from probka_aureoli import H as HH, W as HW

BG, Z, FPS = (45, 45, 50), 3, 20
GREEN = OLIVE + [(150, 158, 92)]
OUT = ROOT / 'pixel-art/probki'
clamp = lambda v: max(0., min(1., v))
smooth = lambda v: clamp(v) ** 2 * (3 - 2 * clamp(v))


def strip(name, n):
    im = Image.open(A / name).convert('RGBA')
    w = im.width // n
    return [im.crop((i * w, 0, i * w + w, im.height)) for i in range(n)]


def art(rows, pal):
    im = Image.new('RGBA', (max(map(len, rows)), len(rows)))
    for y, r in enumerate(rows):
        for x, ch in enumerate(r):
            if ch in pal:
                im.putpixel((x, y), (*pal[ch], 255))
    return im


def fade(im, a):
    im = im.copy()
    im.putalpha(im.getchannel('A').point(lambda v: round(v * clamp(a))))
    return im


MOTH, PUFF, HEART = strip('motylek.png', 3), strip('klebek.png', 7), Image.open(A / 'heart.png').convert('RGBA')
LC = {'d': GREEN[0], 'g': GREEN[1], 'l': GREEN[2], 'h': GREEN[3], 's': FUR[8]}
LEAF = art(['.....ddd....', '...ddlhhd...', '..dlhhlhhd..', '.dlhllhllgd.', '.dhlhhllgggs', 'dhhhllgggd..', 'dlllgggdd...', '.dddddd.....'], LC)


def turn(im, deg):
    """Obrót małego rysunku z zachowaniem palety (bez poszarpanych krawędzi)."""
    n = 18
    big = Image.new('RGBA', (n, n))
    big.paste(im, ((n - im.width) // 2, (n - im.height) // 2))
    big = big.resize((n * 8, n * 8), 0).rotate(deg).convert('RGBa').resize((n, n), Image.BOX).convert('RGBA')
    cols = sorted({q[:3] for q in im.getdata() if q[3]})
    big.putdata([(*min(cols, key=lambda c: sum((i - j) ** 2 for i, j in zip(c, q))), 255) if q[3] > 120 else (0, 0, 0, 0)
                 for q in big.getdata()])
    return big


LEAF_T = {d: turn(LEAF, d) for d in range(-40, 41, 10)}


class Leaf:
    """Liść puszczony w (x, y) w chwili t0: huśta się jak piórko, chwilę leży i znika w dymie i iskrach."""
    W, AMP, V = 3.6, 11, 13                         # tempo huśtania, wychylenie px, opadanie px/s

    def __init__(self, F, x, y, t0, lie=.9, seed=5, side=1):
        self.x, self.y, self.t0, self.rnd = x, y, t0, random.Random(seed)
        self.low, self.side = F.floor - 4, side     # side: w którą stronę buja się najpierw
        s = 0
        while self.at(s)[1] < self.low:
            s += 1 / FPS
        self.land = t0 + s
        self.gone = self.land + lie
        self.rest = self.at(s)[0]
        self.sparks = None

    def at(self, s):
        f = self.W * s
        amp = self.AMP * smooth(s / .8) * self.side
        # szybko przez środek, prawie zawisa na końcach
        return self.x + amp * math.sin(f), self.y + self.V * s + self.V * .9 / (2 * self.W) * math.sin(2 * f), amp / self.AMP * math.sin(f)

    def draw(self, F, t):
        if t < self.t0:
            return
        if t < self.land:
            x, y, k = self.at(t - self.t0)
            F.put(LEAF_T[round(k * 3.4) * 10], x - 9, y - 9)
        elif t < self.gone + .45:
            F.put(LEAF, self.rest - 6, self.low - 3, 1 - smooth((t - self.gone) / .45))
        if t >= self.gone and self.sparks is None:
            q = self.rnd
            for i in range(7):
                F.puff(self.rest - 4 + i * 1.5, F.floor - 4, q.uniform(-14, 14), q.uniform(-22, -6), q.uniform(.7, 1.2), i * .04)
            self.sparks = [(self.rest + q.uniform(-6, 6), q.uniform(-9, 9), q.uniform(10, 26), q.random() * .3, q.choice(GREEN[1:]))
                           for _ in range(16)]
        for x, vx, vy, late, c in self.sparks or ():
            u = (t - self.gone - late) / 1.1
            if 0 < u < 1:
                F.put(Image.new('RGBA', (1, 1), (*c, 255)), x + vx * u + math.sin(u * 7 + x) * 2, F.floor - 4 - vy * u, 1 - u * u)


class Puf:
    """Rysunkowy „puf” w stylu obłoczka z kichnięcia: chmurka wyskakuje, zasłania kotka i rozpada się na
    kłębki, które odlatują, unoszą się i maleją. Cienie wszystkich kłębków są pod spodem, światła na wierzchu,
    więc razem wyglądają jak jeden obłok."""
    LIFE, COVER = 1.5, .15
    # (ile mniejsze koło, przesunięcie w stronę światła, kolor)
    TONES = [(1, 0, FUR[5]), (.94, .06, FUR[3]), (.84, .16, FUR[2]), (.68, .3, FUR[1]), (.46, .46, FUR[0])]

    def __init__(self, x, y, rx, ry, t0, seed, n=26):
        q = random.Random(seed)
        self.t0, self.b = t0, []
        for i in range(n // 3):                     # obłoczki: po kilka kłębków, które lecą razem
            a = i * 2.39996 + q.uniform(-.25, .25)  # złoty kąt: równo w całej elipsie
            d = ((i + .5) / (n // 3)) ** .5
            # środkowe znikają wcześniej i odsłaniają, co jest za dymem; brzegowe lecą dalej i żyją dłużej
            if i >= n // 3 - 2:                     # dwa ostatnie: rogi przy podłodze
                a, d = (.75, 2.4)[i - n // 3 + 2], .98
            life, up, ph = .6 + .35 * d + q.uniform(0, .3), q.uniform(8, 18), q.uniform(0, 6)
            size = min(1, max(rx, ry) / 33 + .1) * (1.12 - .3 * d) * q.uniform(.85, 1.15)
            turn_ = q.uniform(0, 6)
            for j in range(3):                      # duży kłąb i dwa mniejsze, nieregularnie
                w = turn_ + j * 2.2 + q.uniform(-.5, .5)
                e, r = (0, 15) if j == 0 else (q.uniform(8, 13), q.uniform(5, 10))
                life -= .1 * (j > 0) * q.uniform(.5, 1.5)
                self.b.append((x, y, math.cos(a) * rx * d, math.sin(a) * ry * d, r * size, life, up, ph,
                               math.cos(w) * e * 1.12 * size, math.sin(w) * e * .85 * size))

    def hides(self, t):
        return self.t0 + .12 <= t

    def draw(self, F, t):
        s = t - self.t0
        if not 0 <= s < self.LIFE:
            return
        pop = 1 - (1 - clamp((s + .05) / .16)) ** 3   # wyskakuje prawie od razu
        pop += .07 * math.sin(clamp((s - .1) / .2) * math.pi)
        balls = []
        for x, y, dx, dy, r, life, up, ph, ex, ey in self.b:
            if s >= life:
                continue
            u = clamp((s - .28) / (life - .28))
            far = pop * (1 + .75 * (1 - (1 - u) ** 2))
            R = r * pop * (1 - u ** 1.9)
            shrink = pop * (1 - .55 * u)
            X = x + dx * far + ex * shrink + math.sin(ph + s * 4) * 2 * u
            Y = min(y + dy * far + ey * shrink, F.floor - R * .55) - up * u ** 1.5
            if R > .7:
                balls.append((X, Y, R))
        layer = Image.new('RGBA', (F.w, F.h))       # pod koniec dym robi się przejrzysty
        p = layer.load()
        for k, off, col in self.TONES:
            for X, Y, R in balls:
                q, ox, oy = R * k, X - R * off * .8, Y - R * off
                if q < .8:
                    continue
                for yy in range(max(0, math.ceil(oy - q)), min(F.floor - 1, math.floor(oy + q)) + 1):
                    w = (q * q - (yy - oy) ** 2) ** .5
                    for xx in range(max(0, math.ceil(ox - w)), min(F.w - 1, math.floor(ox + w)) + 1):
                        p[xx, yy] = (*col, 255)
        F.im.alpha_composite(fade(layer, 1 - .8 * smooth((s - .45) / .65)))

def bright(im):
    """Motyl z książki: kolor liścia, o ton jaśniejszy, żeby był widoczny obok run."""
    im = im.copy()
    im.putdata([(*(min(255, round(v * 1.22)) for v in q[:3]), q[3]) if q[1] > q[0] else q for q in im.getdata()])
    return im


MOTH = [bright(q) for q in MOTH]


class Film:
    """Scena w pikselach sztuki: kolejne klatki i cząsteczki."""

    def __init__(self, w, h, floor):
        self.w, self.h, self.floor, self.out, self.parts, self.t = w, h, floor, [], [], 0.

    def begin(self):
        self.im = Image.new('RGBA', (self.w, self.h), (*BG, 255))

    def put(self, im, x, y, a=1.):
        if a < 1:
            im = fade(im, a)
        x, y = round(x), round(y)
        big = Image.new('RGBA', (self.w, self.h))
        big.paste(im, (x, y))
        self.im.alpha_composite(big)

    def cat(self, f, cx):
        self.put(f, round(cx) - f.width // 2, self.floor - f.height)

    def puff(self, x, y, vx, vy, life, late=0.):
        self.parts.append([PUFF, x, y, vx, vy, -late, life])

    def end(self):
        for p in self.parts:
            p[5] += 1 / FPS
            if 0 <= p[5] < p[6]:
                k = math.exp(-3 / FPS)
                p[3] *= k
                p[4] = (p[4] + 5) * k - 5
                p[1] += p[3] / FPS
                p[2] += p[4] / FPS
                u = p[5] / p[6]
                self.put(p[0][min(len(p[0]) - 1, int(u * len(p[0])))], p[1] - 5, p[2] - 5, 1 if u < .6 else (1 - u) / .4)
        self.parts = [p for p in self.parts if p[5] < p[6]]
        self.out.append(self.im.convert('RGB').resize((self.w * Z, self.h * Z), 0))
        self.t += 1 / FPS

    def save(self, name):
        n = len(self.out)
        pick = [self.out[i * (n - 1) // 11].resize((self.w, self.h), 0) for i in range(12)]
        sheet = Image.new('RGB', (self.w * 12, self.h))
        for i, q in enumerate(pick):
            sheet.paste(q, (i * self.w, 0))
        pal = sheet.quantize(256, method=Image.Quantize.MEDIANCUT)
        fr = [f.quantize(palette=pal, dither=0) for f in self.out]
        fr[0].save(OUT / f'pomysl_{name}.gif', save_all=True, append_images=fr[1:], duration=1000 // FPS, loop=0)
        print(name, n, 'klatek', round(n / FPS, 1), 's')


def play(name, t, loop=True):
    """Klatka animacji w czasie t; None, gdy jednorazowa się skończyła."""
    m, f = M[name], frames(name)
    ms = m.get('ms') or [1000 / m['fps']] * m['frames']
    t = t * 1000
    if loop:
        t %= sum(ms)
    for q, d in zip(f, ms):
        if t < d:
            return q
        t -= d
    return None


def length(name):
    return sum(M[name]['ms']) / 1000


# ---------- 1. dymny uśmiech ----------
def grin():
    """Symboliczny pyszczek: duże kocie oczy z pionową źrenicą i szeroki, wesoły uśmiech z kocią wargą i kiełkami."""
    w, h = 43, 30
    im = Image.new('RGBA', (w, h))
    dark, mid, light = (*FUR[12], 255), (*FUR[3], 255), (*FUR[0], 255)
    c = w // 2
    for side in (-1, 1):                            # duże migdały z lekko uniesionym zewnętrznym kącikiem
        for x in range(-6, 7):
            for y in range(-7, 8):
                yy = y + x * side * .3
                e = (abs(x) / 6.5) ** 2 + (abs(yy) / 5) ** 2
                if e <= 1:
                    slit = abs(x) <= 1 and abs(y) <= 2 or x == 0 and abs(y) <= 4
                    im.putpixel((c + side * 12 + x, 6 + y), dark if slit else mid if yy > 0 and e > .72 else light)
    R = 19
    for x in range(-R, R + 1):
        k = abs(x)
        t = round(19 - 6 * (k / R) ** 2)            # warga górna, w środku zadarta jak u kota
        t -= (k < 2) + (k < 1)
        b = max(t, round(26 - 13 * (k / R) ** 2.6))
        # rządek trójkątnych ząbków, po bokach dwa kiełki
        n = {8: 1, 9: 3, 10: 5, 11: 3, 12: 1}.get(k, (1, 2, 1, 0)[k % 4] if k < 8 else (1, 2, 1, 0)[(k - 13) % 4] if k < 17 else 0)
        for y in range(t, b + 1):
            im.putpixel((c + x, y), light if y <= min(t + n, b - 1) or y == b or y == t else dark)
    return im


SMILE = grin()


def squash(f, k):
    """Kotek przyciśnięty do podłogi (k < 1) albo wyciągnięty (k > 1)."""
    return f.resize((round(f.width * (1 + (1 - k) * .6)), round(f.height * k)), 0) if k != 1 else f


def usmiech():
    F = Film(200, 124, 116)
    X0, X1 = 132, 56
    P0, P1, END = 1.3, 4.3, 8.4
    puf = [Puf(X0, F.floor - 43, 36, 41, P0, 2, 42), Puf(X1, F.floor - 43, 36, 41, P1, 6, 42)]
    leaf = Leaf(F, X0 + 5, F.floor - 34, P0 + .55, lie=.8)
    base = frames('siedzi')[0]
    while F.t < END:
        t = F.t
        F.begin()
        if not puf[0].hides(t):
            k = 1 - .1 * math.sin(clamp((t - P0 + .22) / .22) * math.pi)    # przykuca tuż przed „puf”
            F.cat(squash(base if t > 1 else play('siedzi', 0), k), X0)
        if t > P1 + .22:
            s = t - P1 - .3                         # pojawia się i lekko sprężynuje
            k = 1 + .09 * math.exp(-5 * s) * math.cos(s * 17) if 0 <= s < .8 else 1
            F.cat(squash(play('siedzi', max(0, s - .8)), k), X1)
        s = t - P0 - .5
        if 0 < s < 2.4:                             # uśmiech zostaje w powietrzu, kołysze się i rozpływa od brzegów
            a = min(smooth(s / .3), 1 - smooth((s - 1.8) / .6))
            F.put(SMILE, X0 + 9 - 21, F.floor - 60 + math.sin(s * 2.6) * 1.6, a)
        leaf.draw(F, t)
        for p in puf:
            p.draw(F, t)
        F.end()
    F.save('usmiech')


# ---------- 2. motyl z książki ----------
def motyl():
    F = Film(150, 128, 122)
    read = frames('czyta')
    kind = '2  jeszcze szersza'
    END, cx = 11.2, 70                              # 7 obiegów pętli czytania
    # tor względem środka kotka i podłogi: spomiędzy stron, wokół głowy, na czubek ucha i z powrotem
    tips = []                                       # czubek lewego ucha w każdej klatce
    for f in read:
        q = f.getchannel('A').load()
        ty = min(y for y in range(40) for x in range(24, 40) if q[x, y])
        tx = [x for x in range(24, 40) if q[x, ty]]
        tips.append((sum(tx) / len(tx) - f.width // 2, f.height - ty))
    EAR = tips[0][0], tips[0][1] + 2
    P = [(1.2, 12, 38), (1.9, 22, 52), (2.7, 44, 66), (3.5, 52, 88), (4.4, 30, 106), (5.2, 2, 108), (6.0, -24, 100), (6.7, -34, 84),
         (7.4, EAR[0] - 9, EAR[1] + 8), (8.0, *EAR), (9.4, *EAR), (9.9, 8, 98), (10.4, 30, 74), (10.8, 22, 50), (11.1, 12, 38)]
    print('ucho', tips)

    def where(t):
        for i, ((a, *p), (b, *q)) in enumerate(zip(P, P[1:])):
            if t <= b:
                u = (t - a) / (b - a)
                p0, q1 = P[max(0, i - 1)][1:], P[min(len(P) - 1, i + 2)][1:]
                return [.5 * (2 * p[k] + (q[k] - p0[k]) * u + (2 * p0[k] - 5 * p[k] + 4 * q[k] - q1[k]) * u * u
                              + (3 * p[k] - p0[k] - 3 * q[k] + q1[k]) * u ** 3) for k in (0, 1)]
    while F.t < END - .001:
        t = F.t
        F.begin()
        f = read[int(t * 5) % 8]
        back, front = halo(kind, t / 25.6, (math.sin(t * 2) + 1) / 2)
        dx, dy = round(cx) - f.width // 2 - OX, F.floor - f.height - OY
        F.put(back, dx, dy)
        F.cat(f, cx)
        a = front.getchannel('A').point(lambda v: 150 if v > 150 else 0).filter(ImageFilter.MaxFilter(3))
        cat = Image.new('L', (HW, HH))
        cat.paste(f.getchannel('A'), (OX, OY))
        rim = Image.new('RGBA', (HW, HH), (*RIM, 0))
        rim.putalpha(Image.composite(a, Image.new('L', a.size), cat))
        F.put(rim, dx, dy)
        F.put(front, dx, dy)
        if P[0][0] <= t <= P[-1][0]:
            x, y = where(t)
            rest = 8.0 < t < 9.4                    # siedzi na uchu i powoli składa skrzydła
            if rest:
                x, y = tips[int(t * 5) % 8][0], tips[int(t * 5) % 8][1] + 2
            else:
                y += math.sin(t * 9) * 1.2
            w = MOTH[[0, 1, 2, 1][int(t * (3 if rest else 13)) % 4]]
            F.put(w, cx + x - 5, F.floor - y - 4, min((t - 1.2) / .3, (11.1 - t) / .3))
        F.end()
    F.save('motyl')


# ---------- 3. listek w pyszczku ----------
def head_moves(strip_, ref, box):
    """O ile głowa w każdej klatce jest przesunięta względem głowy z klatki ref (od lewego dolnego rogu)."""
    x0, y0, x1, y1 = box                            # okno głowy, y liczone w górę od podłogi
    R = ref.convert('RGBa').convert('RGB').load()
    out = []
    for f in strip_:
        g, best = f.convert('RGBa').convert('RGB').load(), None
        for dx in range(-3, 16):
            for dy in range(-4, 5):
                e = n = 0
                for y in range(y0, y1, 2):
                    for x in range(x0, x1, 2):
                        X, Y = x + dx, f.height - y - dy
                        if 0 <= X < f.width and 0 <= Y < f.height:
                            e += sum(abs(i - j) for i, j in zip(g[X, Y], R[x, ref.height - y]))
                            n += 1
                if n and (best is None or e / n < best[0]):
                    best = e / n, dx, dy
        out.append(best[1:])
    return out


def index(name, t):
    ms = M[name].get('ms') or [1000 / M[name]['fps']] * M[name]['frames']
    t = t * 1000 % sum(ms) if not M[name].get('once') else t * 1000
    for i, d in enumerate(ms):
        if t < d - 1e-6:
            return i
        t -= d
    return len(ms) - 1


def lisc():
    F = Film(200, 108, 102)
    walk, stop = frames('idzie'), frames('staje')
    box = (2, 38, 44, 76)
    mw, ms_ = head_moves(walk, walk[0], box), head_moves(stop, walk[0], box)
    print('glowa idzie', mw, 'staje', ms_)
    STOP = 24 / 6                                   # trzy pełne kroki chodu
    STAND = STOP + length('staje')
    c_end = 96
    c_walk = c_end + M['staje']['in']               # tu kończy się chód, pierwsza klatka „staje” ma tę samą pozę
    mouth = lambda f, cx, m: (cx - f.width // 2 + 10 + m[0], F.floor - 41 - m[1])
    mx, my = mouth(stop[-1], c_end, ms_[-1])
    leaf = Leaf(F, mx - 4, my + 1, STAND + .35, side=-1)
    SIT = leaf.gone + .9
    END = SIT + length('siada') + 1.6
    F.t = .8                                        # wcześniej kotek jest jeszcze za krawędzią
    while F.t < END:
        t = F.t
        F.begin()
        if t < STOP - 1e-6:
            i = index('idzie', t)
            cx, f, m = round(c_walk + (STOP - t) * 40), walk[i], mw[i]
        elif t < SIT:
            i = index('staje', t - STOP)
            cx, f, m = c_end, stop[i], ms_[i]
        else:
            cx = c_end + M['staje']['out'] - M['siada']['in']
            f = play('siada', t - SIT, False)
            if f is None:
                cx += M['siada']['out'] - M['siedzi'].get('in', 0)
                f = play('siedzi', t - SIT - length('siada'))
        F.cat(f, cx)
        if t < leaf.t0:
            x, y = mouth(f, cx, m)
            # ogonek trzyma się pyszczka, a czubek lekko faluje za ruchem głowy
            i = index('idzie', t) if t < STOP else 0
            F.put(LEAF_T[(0, -10, 0, 10)[i % 4] if t < STOP else 0], x - 13, y - 8)
        leaf.draw(F, t)
        F.end()
    F.save('lisc')


# ---------- 4. urodziny: prezent ----------
FONT = {'W': '#...#|#...#|#.#.#|#.#.#|##.##|#...#', 'S': '.###|#...|.#..|..#.|...#|###.', 'Z': '####|...#|..#.|.#..|#...|####',
        'Y': '#...#|.#.#.|..#..|..#..|..#..|..#..', 'T': '#####|#.#.#|..#..|..#..|..#..|..#..', 'K': '#..#|#.#.|##..|##..|#.#.|#..#',
        'I': '#|#|#|#|#|#', 'E': '####|#...|###.|#...|#...|####', 'G': '.###|#...|#...|#.##|#..#|.##.', 'O': '.##.|#..#|#..#|#..#|#..#|.##.',
        'N': '#..#|##.#|##.#|#.##|#.##|#..#', 'A': '.##.|#..#|#..#|####|#..#|#..#', 'J': '..##|...#|...#|...#|#..#|.##.',
        'L': '#...|#...|#...|#...|#...|####', 'P': '###.|#..#|#..#|###.|#...|#...'}


def text(F, lines, cx, y, t):
    """Napis kolorem run; litery zapalają się po kolei, linia po linii."""
    sign = Image.new('L', (F.w, F.h))
    n = 0
    for row, word in enumerate(lines):
        G = [FONT[c].split('|') for c in word]
        x = cx - (sum(len(g[0]) + 2 for g in G) - 2) // 2
        for g in G:
            on = smooth((t - n * .07) / .22)
            n += 1
            for r, bits in enumerate(g):
                for c, ch in enumerate(bits):
                    if ch == '#':
                        sign.putpixel((x + c, y + row * 10 + r), round(255 * on))
            x += len(g[0]) + 2
    a, b = sign.filter(ImageFilter.GaussianBlur(1.1)), sign.filter(ImageFilter.GaussianBlur(3))
    glow = Image.new('RGBA', sign.size, (*GLOW, 0))
    m = Image.new('L', sign.size)
    m.putdata([min(170, round(.6 * p + .7 * q)) for p, q in zip(a.getdata(), b.getdata())])
    glow.putalpha(m)
    top = Image.new('RGBA', sign.size, (*CORE, 0))
    top.putalpha(sign)
    return Image.alpha_composite(glow, top)


BW, BH, LW, LH = 62, 36, 68, 11                     # pudełko i wieczko
G0, G1, G2, G3 = GREEN
RL, RM, RD = FUR[0], FUR[2], FUR[4]                 # wstążka


def box_front():
    im = Image.new('RGBA', (BW, BH))
    for y in range(BH):
        for x in range(BW):
            edge = x in (0, BW - 1) or y == BH - 1
            c = FUR[12] if edge else G1 if x < BW - 9 else G0
            if not edge and (x == 1 or (x * 7 + y * 13) % 41 == 0 and x < BW - 9):
                c = G2                              # światło z lewej i drobna faktura papieru
            if not edge and y < 4:
                c = G0                              # cień pod wieczkiem
            if BW // 2 - 5 <= x < BW // 2 + 5 and not edge:
                k = x - BW // 2 + 5
                c = RD if k in (0, 9) or y < 3 else RL if k < 5 else RM
            im.putpixel((x, y), (*c, 255))
    return im


def lid():
    im = Image.new('RGBA', (LW, LH + 13))
    for y in range(LH):
        for x in range(LW):
            edge = x in (0, LW - 1) or y in (0, LH - 1)
            c = FUR[12] if edge else G3 if y == 1 or x == 1 else G2 if x < LW - 8 and y < LH - 3 else G1
            if LW // 2 - 5 <= x < LW // 2 + 5 and not edge:
                k = x - LW // 2 + 5
                c = RD if k in (0, 9) else RL if k < 5 else RM
            im.putpixel((x, y + 13), (*c, 255))
    bow = ['....ooooo.........ooooo....', '..oollllloo.....oollllloo..', '.ollllllmmo.....olllllllmo.', 'ollllmmmmmmo...olllllmmmmmo',
           'olllmmddmmmmo.ollllmmddmmmo', 'ollmmd.ddmmmooollmmdd.dmmmo', '.ommmd...dmmlllmmd...dmmmo.', '.oommmdddmmmlllmmmdddmmmoo.',
           '...oommmmmmdlllmdmmmmmmoo..', '.....oooooomlllmoooooo.....', '........ommoolloommo.......', '.......ommoo.o.oommo.......',
           '......ommo.......ommo......']
    b = art(bow, {'o': FUR[12], 'l': RL, 'm': RM, 'd': RD})
    im.alpha_composite(b, ((LW - b.width) // 2, 1))
    return im


def prezent():
    F, rnd = Film(170, 150, 144), random.Random(8)
    cx = 84
    front, top = box_front(), lid()
    CLICK = 3.5
    OPEN = CLICK + .45                              # najpierw chwilę się trzęsie
    WORD, WAVE = OPEN + 1.6, OPEN + .9
    GO = OPEN + 6.4                                 # pudełko znika, kotek zostaje
    END = GO + 2.4
    inside = frames('siedzi')[0]
    puf = [Puf(cx, F.floor - BH - 4, 28, 12, OPEN - .05, 4, 24), Puf(cx, F.floor - 20, 36, 26, GO, 9, 33)]
    moths = [(rnd.uniform(-12, 12), k, rnd.uniform(0, .5), rnd.uniform(52, 84), rnd.uniform(0, 6)) for k in (-1, 1, -.6, .65, -.25, .3)]
    hop = [(.7, 9), (1.15, 5), (2.3, 9), (2.75, 5)]  # podskoki: (kiedy, jak wysoko)

    def jump(t):
        """Wysokość i ściśnięcie pudełka."""
        for t0, h in hop:
            d = .2 + h * .016
            if t0 - .12 <= t < t0:
                return 0, 1 - .1 * math.sin((t - t0 + .12) / .12 * math.pi / 2)
            if t0 <= t < t0 + d:
                u = (t - t0) / d
                return h * 4 * u * (1 - u), 1.05
            if t0 + d <= t < t0 + d + .14:
                return 0, .92
        return 0, 1

    while F.t < END:
        t = F.t
        F.begin()
        up, k = jump(t)
        shake = round(math.sin(t * 60) * 1.6) if CLICK < t < OPEN else 0
        tilt = round(math.sin(t * 34) * 1.2) if up else 0
        bx = cx - BW // 2 + shake + tilt
        rim = F.floor - BH
        if t >= OPEN and t < GO + Puf.COVER:
            # kotek wyskakuje jak na sprężynie, chowa się za przednią ścianką
            s = t - OPEN
            rise = 1 - math.exp(-5.2 * s) * math.cos(s * 8.5)
            depth = round((1 - rise) * 64 + 2 - 10 * 0)  # ile px pod spodem
            f = play('macha', (t - WAVE) % (length('macha') + .5), False) if WAVE < t < GO - .8 else None
            f = f or (inside if t < WAVE else frames('siedzi')[0])
            dark = Image.new('RGBA', (BW - 4, 3), (*FUR[12], 255))
            F.put(dark, cx - BW // 2 + 2, rim - 2)   # wnętrze
            h = F.floor + depth - f.height - 10
            show = max(0, min(f.height, rim + 1 - h))
            if show:
                F.put(f.crop((0, 0, f.width, show)), cx - f.width // 2, h)
        if t < GO + Puf.COVER:
            g = front if k == 1 else front.resize((round(BW * (1 + (1 - k) * .5)), round(BH * k)), 0)
            F.put(g, cx - g.width // 2 + shake + tilt, F.floor - g.height - round(up))
            if t < OPEN:
                F.put(top, cx - LW // 2 + shake * 2 + tilt, F.floor - g.height - round(up) - top.height + 4)
        else:                                       # kotek siada na podłodze
            s = t - GO - Puf.COVER
            F.cat(play('siedzi', max(0, s)), cx)
        if OPEN <= t < OPEN + 1.1:                  # wieczko odlatuje łukiem
            s = t - OPEN
            q = Image.new('RGBA', (90, 90))
            q.alpha_composite(top, ((90 - top.width) // 2, 45 - top.height // 2))
            q = q.rotate(-s * 210, Image.NEAREST)
            F.put(q, cx - 45 + 88 * s, rim - 8 - 45 - 150 * s + 190 * s * s, 1 - smooth((s - .65) / .4))
        for p in puf:
            p.draw(F, t)
        if t > OPEN:
            for x, side, late, high, ph in moths:
                u = (t - OPEN - .15 - late) / 6.2
                if 0 < u < 1:
                    X = cx + x + side * 62 * smooth(u * 5) + math.sin(t * 1.7 + ph) * 9
                    Y = BH + high * smooth(u * 5) * .95 + math.sin(t * 2.3 + ph * 2) * 5
                    F.put(MOTH[[0, 1, 2, 1][int(t * 13 + ph) % 4]], X - 5, F.floor - Y, min(1, u * 14, (1 - u) * 8))
        if t > WORD:
            F.put(text(F, ['WSZYSTKIEGO', 'NAJLEPSZEGO'], cx, 12, t - WORD), 0, 0, 1 - smooth((t - GO - .6) / .9))
        d = cursor(t, CLICK, cx)
        if d:
            F.put(*d)
        F.end()
    F.save('prezent')


ARROW = art(['k.........', 'kk........', 'kwk.......', 'kwwk......', 'kwwwk.....', 'kwwwwk....', 'kwwkkk....', 'kwkwk.....', 'kk.kwk....', '...kk.....'],
            {'k': (20, 20, 20), 'w': (255, 255, 255)})


def cursor(t, click, cx):
    a = click - 1.1
    if a < t < click + 1.3:
        k = smooth((t - a) / .8)
        x, y = 160 + (cx + 8 - 160) * k, 70 + (126 - 70) * k
        if t > click + .5:
            x += (t - click - .5) * 90
        return ARROW, x, y + (1 if click - .05 < t < click + .12 else 0)


def zasoby():
    """Liść do programu: 9 obrotów od -40 do 40 stopni, po 18x18."""
    im = Image.new('RGBA', (18 * 9, 18))
    for i, d in enumerate(sorted(LEAF_T)):
        im.paste(LEAF_T[d], (i * 18, 0))
    im.save(A / 'lisc.png')
    im = Image.new('RGBA', (sum(q.width for q in MOTH), MOTH[0].height))    # motyl z książki w kolorze liścia
    for i, q in enumerate(MOTH):
        im.paste(q, (i * q.width, 0))
    im.save(A / 'motylek_lisc.png')
    box_front().save(A / 'prezent.png')
    lid().save(A / 'wieczko.png')
    sign = Image.new('RGBA', (80, 16))              # napis: czerwony = numer litery (od 1), zapalają się po kolei
    n = 0
    for row, word in enumerate(('WSZYSTKIEGO', 'NAJLEPSZEGO')):
        G = [FONT[c].split('|') for c in word]
        x = 40 - (sum(len(g[0]) + 2 for g in G) - 2) // 2
        for g in G:
            n += 1
            for r, bits in enumerate(g):
                for c, ch in enumerate(bits):
                    if ch == '#':
                        sign.putpixel((x + c, row * 10 + r), (n, 0, 0, 255))
            x += len(g[0]) + 2
    sign.save(A / 'napis.png')
    rnd = random.Random(8)                          # te same motyle i obłoki co w prezent()
    moths = [(rnd.uniform(-12, 12), k, rnd.uniform(0, .5), rnd.uniform(52, 84), rnd.uniform(0, 6)) for k in (-1, 1, -.6, .65, -.25, .3)]
    pufs = [Puf(0, 0, 28, 12, 0, 4, 24), Puf(0, 0, 36, 26, 0, 9, 33), Puf(0, 0, 36, 41, 0, 2, 42)]
    (A / 'prezent.json').write_text(json.dumps({
        'moths': [[round(v, 3) for v in m] for m in moths],
        'puffs': [[[round(v, 3) for v in b[2:]] for b in q.b] for q in pufs]}))


if __name__ == '__main__':
    for n in sys.argv[1:] or ('usmiech', 'motyl', 'lisc', 'prezent'):
        globals()[n]()
