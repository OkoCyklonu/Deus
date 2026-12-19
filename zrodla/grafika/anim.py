"""Build looping animation strips for every pose.

Each pose gets variant _a (eyes open the whole loop) and, if it has eyes, _b
(same loop with a blink). Both start/end at the same phase so the program can
switch between them at loop boundaries without a jump.
"""
from PIL import Image
import numpy as np, math, json, os

PAD = 3
N = 16
FPS = 8

P = {
    # name: tail=(x0,y0,x1,y1, base_y, tip_y, amp)  breathe=(y_limit, x0, x1)
    'siedzi':     dict(tail=(0, 48, 22, 82, 82, 48, 2.0), breathe=(58, 23, 70),
                       eyes=[(31, 36, 42, 48), (51, 37, 57, 48)]),
    'spi':        dict(tail=(53, 2, 67, 14, 14, 3, 1.5), breathe=(34, 0, 83), slow=True),
    'lewituje':   dict(tail=(0, 8, 24, 70, 70, 10, 2.4)),
    'lezy':       dict(tail=(63, 2, 90, 30, 30, 4, 2.0), breathe=(40, 0, 60),
                       eyes=[(26, 40, 34, 49), (46, 32, 53, 42)]),
    'czyta':      dict(tail=(0, 18, 22, 62, 62, 20, 2.2), breathe=(44, 23, 72),
                       eyes=[(30, 32, 41, 41), (49, 33, 56, 41)]),
    'zagladanie': dict(tail=(0, 20, 16, 60, 60, 22, 2.0),
                       eyes=[(32, 45, 41, 53), (45, 45, 50, 52)]),
    'macha':      dict(tail=(0, 28, 18, 58, 58, 30, 2.0), paw=(54, 12, 68, 30)),
    'idzie':      dict(tail=(56, 4, 79, 44, 44, 6, 2.2),
                       eyes=[(15, 27, 25, 37), (3, 24, 10, 34)]),
    'tylem':      dict(tail=(50, 20, 66, 52, 52, 22, 2.2)),
}

pal = np.load('palette.npy')


def lum(c):
    return int(c[0]) * 3 + int(c[1]) * 6 + int(c[2])


def load(name):
    f = [x for x in os.listdir('pix') if x.endswith(name + '.png')][0]
    a = np.array(Image.open('pix/' + f).convert('RGBA'))
    h, w = a.shape[:2]
    out = np.zeros((h + PAD, w + 2 * PAD, 4), np.uint8)
    out[PAD:, PAD:PAD + w] = a
    return out


def frame(base, cfg, i, blink):
    ph = i / N * 2 * math.pi
    a = base.copy()
    H, W = a.shape[:2]
    o = PAD  # coordinate offset from padding (x and y)

    # ---- tail / smoke wave
    if 'tail' in cfg:
        x0, y0, x1, y1, by, ty, amp = cfg['tail']
        X0, X1, Y0, Y1 = x0 + o, x1 + o, y0 + o, y1 + o
        region = a[Y0:Y1 + 1, X0:X1 + 1].copy()
        a[Y0:Y1 + 1, X0:X1 + 1] = 0
        body = a.copy()
        tail = np.zeros_like(a)
        for yy in range(Y0, Y1 + 1):
            y = yy - o
            t = (by - y) / max(1, (by - ty))
            t = max(0.0, min(1.0, t))
            dx = int(round(math.sin(ph + y * 0.18) * amp * t))
            row = region[yy - Y0]
            for xx in range(X0, X1 + 1):
                px = row[xx - X0]
                if px[3]:
                    nx = xx + dx
                    if 0 <= nx < W:
                        tail[yy, nx] = px
        # tail sits behind the body
        m = body[..., 3] > 0
        a = np.where(m[..., None], body, tail)

    # ---- breathing (rows above a line sink 1 px for part of the cycle)
    if 'breathe' in cfg:
        yl, bx0, bx1 = cfg['breathe']
        s = math.sin(ph)
        if s > (0.0 if cfg.get('slow') else 0.3):
            X0, X1 = bx0 + o, min(W, bx1 + o + 1)
            cols = a[:, X0:X1].copy()
            a[1:yl + o + 1, X0:X1] = cols[0:yl + o]
            a[0, X0:X1] = 0
            # if a pixel moved down into a hole, keep the original below
    # ---- waving paw
    if 'paw' in cfg:
        x0, y0, x1, y1 = cfg['paw']
        dx = int(round(math.sin(ph * 2) * 1.4))
        if dx:
            X0, X1, Y0, Y1 = x0 + o, x1 + o, y0 + o, y1 + o
            reg = a[Y0:Y1 + 1, X0:min(W, X1 + 1)].copy()
            a[Y0:Y1 + 1, X0:min(W, X1 + 1)] = 0
            for yy in range(reg.shape[0]):
                # lower rows move less (paw pivots at the shoulder)
                k = 1 - yy / reg.shape[0]
                d = int(round(dx * (0.4 + 0.6 * k)))
                for xx in range(reg.shape[1]):
                    px = reg[yy, xx]
                    nx = X0 + xx + d
                    if px[3] and 0 <= nx < W:
                        a[Y0 + yy, nx] = px
            # fill any hole left at the shoulder with the original
            hole = (a[..., 3] == 0) & (base[..., 3] > 0)
            hole[:Y0] = False
            hole[Y1 + 1:] = False
            a[hole] = base[hole]

    # ---- blink
    if blink and 'eyes' in cfg:
        lid = {9: 'half', 10: 'closed', 11: 'closed', 12: 'half'}.get(i)
        if lid:
            shift = 1 if ('breathe' in cfg and math.sin(ph) > (0.0 if cfg.get('slow') else 0.3)) else 0
            order = np.argsort([lum(c) for c in pal])
            light = pal[order[-3]]
            for (x0, y0, x1, y1) in cfg['eyes']:
                X0, X1 = x0 + o, x1 + o
                Y0, Y1 = y0 + o + shift, y1 + o + shift
                cx, cy = (X0 + X1) / 2, (Y0 + Y1) / 2
                rx, ry = (X1 - X0) / 2 + 0.5, (Y1 - Y0) / 2 + 0.5
                # eyelid colour = most common fur colour just above the eye
                band = a[max(0, Y0 - 3):Y0, X0:X1 + 1].reshape(-1, 4)
                band = band[band[:, 3] > 0][:, :3]
                if len(band) == 0:
                    continue
                vals, cnt = np.unique(band, axis=0, return_counts=True)
                fur = vals[cnt.argmax()]
                cut = cy + 1 if lid == 'half' else Y1 + 1
                for yy in range(Y0, Y1 + 1):
                    for xx in range(X0, X1 + 1):
                        inside = ((xx - cx) / rx) ** 2 + ((yy - cy) / ry) ** 2 <= 1.0
                        if inside and yy <= cut and a[yy, xx, 3]:
                            a[yy, xx, :3] = fur
                # lash line: gentle curve (smile-shaped when closed)
                for xx in range(X0, X1 + 1):
                    u = (xx - cx) / rx
                    if abs(u) > 0.95:
                        continue
                    if lid == 'closed':
                        yy = int(round(cy + 1 + 1.6 * (1 - u * u) - 0.8))
                    else:
                        yy = int(round(cy + 1))
                    if 0 <= yy < H and a[yy, xx, 3]:
                        a[yy, xx, :3] = light
    return a


os.makedirs('anims', exist_ok=True)
meta = {}
for name, cfg in P.items():
    base = load(name)
    H, W = base.shape[:2]
    variants = ['a', 'b'] if 'eyes' in cfg else ['a']
    for v in variants:
        frames = [frame(base, cfg, i, blink=(v == 'b')) for i in range(N)]
        strip = np.concatenate(frames, axis=1)
        Image.fromarray(strip, 'RGBA').save(f'anims/{name}_{v}.png')
    meta[name] = dict(w=W, h=H, frames=N, fps=FPS, blink='eyes' in cfg)
json.dump(meta, open('anims/anims.json', 'w'), indent=1)
print(json.dumps(meta))
