"""Głaskanie kursorem, z klatek pixel-art/glaszcze-pixellab.

    python3 zrodla/grafika/probka_glaskania.py [arkusz.png]
    python3 zrodla/grafika/probka_glaskania.py zasoby      (grafiki i liczby do programu)

Wynik: pixel-art/probki/glaskanie.gif    kursor sam jeździ po głowie
       pixel-art/probki/glaskanie.html   do wypróbowania własną myszą (jeden plik, bez internetu)
wejscie: siedzi -> oczy zmrużone, uszy na boki, broda w górę. lewo i prawo (oraz pierwsza próba, boki):
głowa wtula się w bok. Którą klatkę widać, zależy od kursora, więc głowa idzie za „ręką”.
Zachowanie jest w trzech miejscach takie samo: Cat tutaj, stronka i glaskanie.go w programie.
"""
import base64
import io
import json
import math
import sys
from PIL import Image
from klatki import FUR, ROOT

src = (ROOT / 'zrodla/grafika/zbuduj_paski.py').read_text()
exec(src[:src.index('\nMETA = ')])                  # tylko funkcje, bez przebudowywania pasków
META = json.loads((ASSETS / 'anims.json').read_text())
RAW, OUT = ART / 'glaszcze-pixellab', ART / 'probki'

K = 202 / CW                                        # surowe px -> px sztuki
# o ile liść jest przesunięty względem siedzącego kotka (surowe px)
IN_LEAF = {1: (0, 2), 2: (1, 3), 3: (1, 2), 4: (1, 0), 5: (2, -2), 6: (2, -2), 7: (2, -3), 8: (2, -3)}
# gdzie są oczy i pyszczek (x0, y0, x1, y1): cienkie kreski giną przy zmniejszaniu, więc przenosi je face()
IN_FACE = {1: (118, 130, 185, 160), 2: (118, 132, 185, 162), 3: (119, 128, 185, 156), 4: (118, 116, 184, 142),
           5: (117, 110, 183, 133), 6: (114, 104, 183, 128), 7: (113, 102, 182, 124), 8: (113, 102, 182, 124)}
# przechył: środek głowy x, środek pyszczka x, przesunięcie liścia x
SIDE = {('lewo', 6): (109.5, 99, -9), ('lewo', 5): (113.4, 103, -7), ('lewo', 4): (119.1, 109, -5), ('lewo', 3): (125, 122, -2),
        ('lewo', 2): (127.2, 131, 0), ('wejscie', 8): (129.4, 138, 2), ('prawo', 1): (138, 147, 5), ('boki', 7): (140.3, 151, 5),
        ('prawo', 2): (150.3, 159, 8), ('boki', 6): (154.3, 158, 7), ('boki', 5): (157.3, 161, 8), ('prawo', 7): (160.2, 163, 11)}
FACES = [(99, (56, 101, 109, 142)), (117, (77, 95, 143, 131)), (138, (113, 102, 182, 124)), (151, (131, 100, 194, 130)),
         (161, (157, 100, 209, 143)), (164, (160, 100, 212, 144))]
LEFT, RIGHT, STEP = 6, 9, (3.3, 3.42)               # ile położeń głowy w każdą stronę i co ile surowych px
INK = (24, 14, 14)


def face_box(m):
    (a, p), (b, q) = next((u, v) for u, v in zip(FACES, FACES[1:]) if u[0] <= m <= v[0])
    return [round(i + (j - i) * (m - a) / (b - a)) for i, j in zip(p, q)]


def face(raw, sm, box):
    ink = Image.new('L', (CW, CH))
    for y in range(box[1], box[3]):
        for x in range(box[0], box[2]):
            r, g, b, a = raw.getpixel((x, y))
            if a and r + g + b < 95:
                ink.putpixel((OX + x, y), 255)
    ink = ink.resize((202, 101), Image.BOX).load()
    for y in range(101):
        for x in range(202):
            q = sm.getpixel((x, y))
            light = sum(q[:3]) > 330                # kreska pyszczka na jasnym futrze jest cieńsza niż oko
            if q[3] and ink[x, y] > (52 if light else 105):
                sm.putpixel((x, y), (*(FUR[9] if light else INK), 255))
    return sm


def lean(im, d):
    """Klatka pośrednia: głowa o d px dalej, szyja pochylona, tułów i łapy na miejscu."""
    out = Image.new('RGBA', im.size)
    for y in range(im.height):
        k = max(0, min(1.25, (178 - y) / 70))
        out.paste(im.crop((0, y, im.width, y + 1)), (round(d * k), y))
    return out


def buckle(sm, sit, leaf, dx, dy):
    """Liść siedzącego kotka z jego ciemną obwódką: generator za każdym razem robił go inaczej i na brązowo."""
    dx, dy = round(dx * K), round(dy * K)
    for (x, y) in leaf:
        for i in (-1, 0, 1):
            for j in (-1, 0, 1):
                q = sit.getpixel((x + i, y + j))
                if (x + i, y + j) not in leaf and sum(q[:3]) < 200:
                    sm.putpixel((x + i + dx, y + j + dy), q)
    for (x, y) in leaf:
        sm.putpixel((x + dx, y + dy), sit.getpixel((x, y)))


def frames():
    """[0-7] wejście, dalej głowa od skrajnie lewej do skrajnie prawej; prosto = 8 + LEFT. Do tego środki głowy."""
    m = META['siedzi']
    sheet = Image.open(ASSETS / 'siedzi_a.png').convert('RGBA')
    sit = align_to(convert(RAW / 'wejscie/0.png'), sheet.crop((0, 0, m['w'], m['h'])))
    leaf = {(x, y) for y in range(sit.height) for x in range(sit.width) if sit.getpixel((x, y))[3] and sit.getpixel((x, y))[:3] in OLIVE}
    tmp = OUT / '.klatka.png'

    def make(raw, box, off):
        raw.save(tmp)
        q = face(raw, convert(tmp), box)
        buckle(q, sit, leaf, *off)
        return q
    out = [sit] + [make(Image.open(RAW / f'wejscie/{i}.png').convert('RGBA'), IN_FACE[i], IN_LEAF[i]) for i in range(1, 8)]
    heads = []
    for n in range(-LEFT, RIGHT + 1):
        want = 129.4 + n * STEP[n > 0]
        key = min(SIDE, key=lambda k: abs(SIDE[k][0] - want))
        x, muzzle, dx = SIDE[key]
        d = want - x
        box = face_box(muzzle)
        s = round(d * .75)
        out.append(make(lean(Image.open(RAW / f'{key[0]}/{key[1]}.png').convert('RGBA'), d), (box[0] + s, box[1], box[2] + s, box[3]),
                        (dx, -3)))
        heads.append(want)
    tmp.unlink()
    bb = [f.getbbox() for f in out]
    b = [min(q[0] for q in bb) - 1, min(q[1] for q in bb) - 1, max(q[2] for q in bb) + 1, max(q[3] for q in bb)]
    b[2] += (b[2] - b[0]) % 2
    return [f.crop(b) for f in out], [round((OX + x) * K - b[0], 1) for x in heads]


def align_to(frame, ref):
    fn = src[src.index('def align('):src.index('\nFLOOR = ')]
    ns = {'Image': Image}
    exec(fn, ns)
    return ns['align'](frame, ref)[0]


def is_tail(x, y, low):
    """Ogon na płótnie klatki; low: dokąd z lewej sięga głowa (przy przechyle w lewo niżej)."""
    x += TX
    return y >= low and x < (27 if y < 47 else 31 if y < 62 else 28)


TX = 0                                              # o ile płótno jest węższe z lewej niż to, na którym mierzono ogon


def split(fr, sit, sx, sy):
    """Ogon faluje dalej jak przy siedzeniu, więc jest osobno, pod resztą kotka."""
    global TX
    TX = 7 - sx
    for i, f in enumerate(fr):
        low = {8: 52, 9: 52, 10: 50, 11: 49, 12: 46, 13: 45}.get(i, 43)
        for y in range(f.height):
            for x in range(f.width):
                if is_tail(x, y, low):
                    f.putpixel((x, y), (0, 0, 0, 0))
    tails = []
    for q in sit:
        t = Image.new('RGBA', q.size)
        for y in range(q.height):
            for x in range(q.width):
                # szerzej niż ogon: kawałek futra zostaje pod spodem i zakrywa szew
                if is_tail(x + sx, y + sy, 43) or y + sy >= 48 and x + sx + TX < 37:
                    t.putpixel((x, y), q.getpixel((x, y)))
        tails.append(t)
    return tails


HY = 31                                             # wysokość środka głowy na płótnie klatki
ENTER = .07                                         # s na klatkę wejścia i wyjścia
STILL = 6                                           # s: kursor zostawiony na kotku to już nie ręka
KEEP = .8                                           # s: tyle jeszcze trwa po zabraniu ręki


class Cat:
    """Ręka chwilę na głowie i w ruchu -> zachwyt, głowa idzie za ręką."""

    def __init__(self, heads):
        self.h = heads
        self.joy, self.lean, self.level, self.t, self.path, self.inside, self.since = 0., 0., 0, 0., 0., 0., 9.
        self.pet, self.last, self.still = False, None, 0.

    def step(self, dt, x, y):
        self.t += dt
        # raz złapanej ręki trzyma się z dużym zapasem
        rx, ry = (46, 38) if self.pet else (30, 27)
        over = ((x - self.h[LEFT + self.level]) / rx) ** 2 + ((y - HY) / ry) ** 2 < 1
        d = math.hypot(x - self.last[0], y - self.last[1]) if self.last else 0
        self.still = 0 if d > .2 else self.still + dt
        over = over and self.still < STILL
        self.path = self.path + d if over else 0
        self.inside = self.inside + dt if over else 0
        self.last = x, y
        self.since = 0 if over and (self.pet or self.inside > .15 and self.path > 3 and self.still < .1) else self.since + dt
        self.pet = self.since < KEEP
        if self.joy >= 8 and self.since < .25:
            u = x - self.h[LEFT]
            self.goal = max(-LEFT, min(RIGHT, u * (LEFT / 19 if u < 0 else RIGHT / 23))) + .6 * math.sin(self.t * 2.4)
        else:
            self.goal = 0
        self.lean += max(-26 * dt, min(26 * dt, (self.goal - self.lean) * (1 - math.exp(-dt * 9))))
        if abs(self.lean - self.level) > .6:        # zapas, żeby na granicy dwóch klatek głowa nie drgała
            self.level = max(-LEFT, min(RIGHT, round(self.lean)))
        if self.pet:
            self.joy = min(8, self.joy + dt / ENTER)
        elif self.level == 0:
            self.joy = max(0, self.joy - dt / ENTER)

    def frame(self):
        return 8 + LEFT + self.level if self.joy >= 8 else int(self.joy)


def gif(fr, heads, sit, tails, sx, sy):
    from probka_pomysly import ARROW, BG, FPS, HEART
    w, h = fr[0].size
    W, H, X, Y, Z = 150, 116, 30, 26, 3
    # (czas, x, y) ręki na płótnie klatki
    path = [(0, 112, 70), (.9, 112, 70), (1.6, 44, 12), (2.0, 34, 14), (2.4, 48, 12), (2.9, 38, 14), (3.5, 18, 20), (4.3, 16, 23),
            (5.1, 40, 14), (5.8, 62, 22), (6.6, 65, 25), (7.3, 40, 13), (7.9, 18, 21), (8.5, 40, 14), (9.1, 62, 22), (9.8, 42, 13), (10.2, 44, 12),
            (10.9, 112, 70), (13, 112, 70)]
    cat, out, t, heart = Cat(heads), [], 0, None
    while t < path[-1][0]:
        a, b = next((p, q) for p, q in zip(path, path[1:]) if p[0] <= t < q[0])
        k = (t - a[0]) / (b[0] - a[0])
        k = k * k * (3 - 2 * k)
        x, y = a[1] + (b[1] - a[1]) * k, a[2] + (b[2] - a[2]) * k
        cat.step(1 / FPS, x, y)
        if cat.joy >= 8 and (heart is None or t - heart > 4) and cat.pet:
            heart = t
        im = Image.new('RGBA', (W, H), (*BG, 255))
        if cat.joy <= 0:
            q = sit[int(t * 5.5) % 8]
            im.alpha_composite(q, (X + sx, Y + sy))
        else:
            im.alpha_composite(tails[int(t * 5.5) % 8], (X + sx, Y + sy))
            im.alpha_composite(fr[cat.frame()], (X, Y))
        u = 9 if heart is None else t - heart
        if u < 1.8:
            q = HEART.copy()
            q.putalpha(q.getchannel('A').point(lambda v: round(v * min(1, u / .3, (1.8 - u) / .7))))
            im.alpha_composite(q, (X + 70, round(Y + 4 - 9 * u)))
        im.alpha_composite(ARROW, (round(X + x), round(Y + y)))
        out.append(im.convert('RGB').resize((W * Z, H * Z), 0))
        t += 1 / FPS
    pal = Image.new('RGB', (W * Z, H * Z * 4))
    for i, q in enumerate((5, 50, 75, 125)):
        pal.paste(out[q], (0, i * H * Z))
    pal = pal.quantize(256, method=Image.Quantize.MEDIANCUT)
    q = [f.quantize(palette=pal, dither=0) for f in out]
    q[0].save(OUT / 'glaskanie.gif', save_all=True, append_images=q[1:], duration=1000 // FPS, loop=0)
    return out


def uri(im):
    b = io.BytesIO()
    im.save(b, 'PNG')
    return 'data:image/png;base64,' + base64.b64encode(b.getvalue()).decode()


PAGE = r"""<!DOCTYPE html>
<html lang="pl"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Głaskanie kotka (próba)</title>
<style>
html,body{margin:0;height:100%;background:#2d2d32;color:#e6c4a7;font:16px/1.5 system-ui,sans-serif}
body{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:12px}
canvas{image-rendering:pixelated;touch-action:none;max-width:100%}
p{margin:0 16px;text-align:center}button{font:inherit;color:inherit;background:#46322c;border:1px solid #7c5d4c;border-radius:6px;padding:6px 14px;cursor:pointer}
</style>
<p>Jeździj kursorem po głowie kotka w lewo i w prawo.</p>
<canvas id="c"></canvas>
<div><button id="s">Rozmiar jak w programie</button></div>
<script>
const D=__DATA__, X=30, Y=26, W=150, H=116, HY=__HY__, ENTER=__ENTER__, KEEP=__KEEP__, STILL=__STILL__, L=__LEFT__, R=__RIGHT__;
const pic=u=>{const i=new Image();i.src=u;return i}, strip=pic(D.strip), sit=pic(D.sit), tail=pic(D.tail), heart=pic(D.heart);
const c=document.getElementById('c'), g=c.getContext('2d'); c.width=W; c.height=H;
let Z=5, m={x:999,y:999}, last=null, t=0, joy=0, lean=0, level=0, path=0, inside=0, still=0, since=9, pet=false, h0=-9;
const size=()=>{c.style.width=W*Z+'px';c.style.height='auto'}; size();
const b=document.getElementById('s'); b.onclick=()=>{Z=Z==5?2:5;b.textContent=Z==5?'Rozmiar jak w programie':'Większy';size()};
addEventListener('pointermove',e=>{const r=c.getBoundingClientRect();m={x:(e.clientX-r.left)*W/r.width-X,y:(e.clientY-r.top)*H/r.height-Y}});
document.addEventListener('pointerleave',()=>{m={x:999,y:999}});
function step(dt){
  t+=dt;
  const d=last?Math.hypot(m.x-last.x,m.y-last.y):0; still=d>.05?0:still+dt;
  const rx=pet?46:30, ry=pet?38:27, over=still<STILL&&((m.x-D.heads[L+level])/rx)**2+((m.y-HY)/ry)**2<1;
  path=over?path+d:0; inside=over?inside+dt:0; last=m;
  since=over&&(pet||inside>.15&&path>3&&still<.1)?0:since+dt; pet=since<KEEP;
  const u=m.x-D.heads[L];
  const goal=joy>=8&&since<.25?Math.max(-L,Math.min(R,u*(u<0?L/19:R/23)))+.6*Math.sin(t*2.4):0;
  lean+=Math.max(-26*dt,Math.min(26*dt,(goal-lean)*(1-Math.exp(-dt*9))));
  if(Math.abs(lean-level)>.6) level=Math.max(-L,Math.min(R,Math.round(lean)));
  if(pet) joy=Math.min(8,joy+dt/ENTER); else if(level==0) joy=Math.max(0,joy-dt/ENTER);
  if(pet&&joy>=8&&t-h0>4) h0=t;
}
let was=performance.now();
function loop(now){
  for(let left=Math.min(.5,(now-was)/1000);left>0;left-=.02) step(Math.min(.02,left));
  was=now;
  g.clearRect(0,0,W,H);
  g.drawImage(joy<=0?sit:tail,Math.floor(t*5.5)%8*D.sw,0,D.sw,D.sh,X+D.sx,Y+D.sy,D.sw,D.sh);
  if(joy>0) g.drawImage(strip,(joy>=8?8+L+level:Math.floor(joy))*D.w,0,D.w,D.h,X,Y,D.w,D.h);
  const u=t-h0;
  if(u<1.8){g.globalAlpha=Math.max(0,Math.min(1,u/.3,(1.8-u)/.7));g.drawImage(heart,X+70,Math.round(Y+4-9*u));g.globalAlpha=1}
  requestAnimationFrame(loop);
}
requestAnimationFrame(loop);
</script></html>
"""


def assets(fr, heads, tail, sx, sy):
    """Do programu: pasek kotka, pasek ogona, liczby i wpis w anims.json."""
    w, h = fr[0].size
    strip = Image.new('RGBA', (w * len(fr), h))
    for i, f in enumerate(fr):
        strip.paste(f, (i * w, 0))
    strip.save(ASSETS / 'glaszcze_a.png')
    strip.save(ART / 'animacje/glaszcze_a.png')
    tail.save(ASSETS / 'glaszcze_ogon.png')
    m = META['siedzi']
    (ASSETS / 'glaszcze.json').write_text(json.dumps({'left': LEFT, 'heads': heads, 'headY': HY, 'tail': [sx, sy]}) + '\n')
    off = sx + m['w'] // 2 + m['in'] - w // 2       # gdzie siedzący kotek stoi względem środka paska
    META['glaszcze'] = {'w': w, 'h': h, 'frames': len(fr), 'fps': 8, 'blink': False, 'once': True, 'in': off, 'out': off}
    txt = ',\n'.join(f' {json.dumps(k)}: {json.dumps(v)}' for k, v in META.items())
    (ASSETS / 'anims.json').write_text('{\n' + txt + '\n}\n')


if __name__ == '__main__':
    fr, heads = frames()
    w, h = fr[0].size
    print('klatka', fr[0].size, 'klatek', len(fr), 'glowy', heads)
    m = META['siedzi']
    sheet = Image.open(ASSETS / 'siedzi_a.png').convert('RGBA')
    sit = [sheet.crop((i * m['w'], 0, i * m['w'] + m['w'], m['h'])) for i in range(8)]
    p, q = fr[0].getbbox(), sit[0].getbbox()
    sx, sy = p[0] - q[0], p[1] - q[1]
    tails = split(fr, sit, sx, sy)
    tail = Image.new('RGBA', sheet.size)
    for i, q in enumerate(tails):
        tail.paste(q, (i * m['w'], 0))
    if sys.argv[1:] == ['zasoby']:
        assets(fr, heads, tail, sx, sy)
        sys.exit()
    strip = Image.new('RGBA', (w * len(fr), h))
    for i, f in enumerate(fr):
        strip.paste(f, (i * w, 0))
    gif(fr, heads, sit, tails, sx, sy)
    data = dict(tail=uri(tail), strip=uri(strip), sit=uri(sheet), heart=uri(Image.open(ASSETS / 'heart.png')), heads=heads,
                w=w, h=h, sw=m['w'], sh=m['h'], sx=sx, sy=sy)
    page = PAGE
    for k, v in (('__DATA__', data), ('__HY__', HY), ('__ENTER__', ENTER), ('__KEEP__', KEEP), ('__STILL__', STILL), ('__LEFT__', LEFT), ('__RIGHT__', RIGHT)):
        page = page.replace(k, json.dumps(v))
    (OUT / 'glaskanie.html').write_text(page)
    if len(sys.argv) > 1:                           # wszystkie klatki z ogonem
        s = Image.new('RGB', (6 * 288, 4 * 270), (120, 150, 120))
        for i, f in enumerate(fr):
            c = Image.new('RGBA', (96, 90))
            c.alpha_composite(tails[i % 8], (4 + sx, 4 + sy))
            c.alpha_composite(f, (4, 4))
            c = c.resize((288, 270), 0)
            s.paste(c, (i % 6 * 288, i // 6 * 270), c)
        s.save(sys.argv[1])
