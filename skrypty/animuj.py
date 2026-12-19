from PIL import Image, ImageDraw
import numpy as np, math

base = np.array(Image.open('/home/claude/kot/ref_96.png').convert('RGBA'))
H, W = base.shape[:2]

FUR = tuple(int(v) for v in base[36, 50])          # dark fur colour near eyes
pal = np.unique(base[base[..., 3] > 0][:, :3], axis=0)
LIGHT = tuple(int(v) for v in max(pal, key=lambda c: int(c.sum()))) + (255,)
FUR = FUR[:3] + (255,)


def tail_mask(y, x):
    return (y < 56 and x <= 24) or (56 <= y < 74 and x <= 31)


def make(i, n):
    ph = i / n * 2 * math.pi
    a = base.copy()
    out = np.zeros_like(a)
    # --- tail wave: shift each row of the tail sideways, more towards the tip
    for y in range(H):
        amp = max(0.0, (74 - y) / 52) * 2.2
        dx = int(round(math.sin(ph + y * 0.16) * amp))
        for x in range(W):
            if tail_mask(y, x):
                nx = x + dx
                if 0 <= nx < W and a[y, x, 3]:
                    out[y, nx] = a[y, x]
            elif a[y, x, 3]:
                out[y, x] = a[y, x]
    # tail draws behind body: put body back on top
    for y in range(H):
        for x in range(W):
            if not tail_mask(y, x) and a[y, x, 3]:
                out[y, x] = a[y, x]

    # --- breathing: head/chest (not tail) sinks 1px on half of the cycle
    if math.sin(ph) > 0.3:
        moved = out.copy()
        for y in range(62, 0, -1):
            for x in range(25, W):
                moved[y, x] = out[y - 1, x]
        moved[0, 25:] = 0
        out = moved
        off = 1
    else:
        off = 0

    img = Image.fromarray(out, 'RGBA')
    d = ImageDraw.Draw(img)

    # --- blink
    blink = {n - 4: 'half', n - 3: 'closed', n - 2: 'half'}.get(i)
    if blink:
        for (x0, y0, x1, y1) in ((44, 38, 53, 48), (63, 41, 71, 50)):
            y0 += off; y1 += off
            if blink == 'half':
                d.rectangle([x0, y0, x1, (y0 + y1) // 2], fill=FUR)
                d.line([(x0 + 1, (y0 + y1) // 2 + 1), (x1 - 1, (y0 + y1) // 2 + 1)], fill=LIGHT)
            else:
                d.ellipse([x0, y0, x1, y1], fill=FUR)
                cy = (y0 + y1) // 2 + 1
                d.line([(x0 + 1, cy - 1), (x0 + 3, cy), (x1 - 3, cy), (x1 - 1, cy - 1)], fill=LIGHT)
    return img


N = 16
frames = [make(i, N) for i in range(N)]

# transparent sprite sheet (for the app later)
sheet = Image.new('RGBA', (W * N, H))
for i, f in enumerate(frames):
    sheet.alpha_composite(f, (i * W, 0))
sheet.save('/home/claude/kot/kotek_idle_sheet.png')

# preview gif on light + dark desktop
S, pad = 4, 16
pw, ph_ = W * S * 2 + pad * 3, H * S + pad * 2
gif = []
for f in frames:
    big = f.resize((W * S, H * S), Image.NEAREST)
    bg = Image.new('RGBA', (pw, ph_), (236, 232, 226, 255))
    ImageDraw.Draw(bg).rectangle([pw // 2, 0, pw, ph_], fill=(46, 52, 66, 255))
    bg.alpha_composite(big, (pad, pad))
    bg.alpha_composite(big, (W * S + pad * 2, pad))
    gif.append(bg.convert('RGB'))
gif[N - 3].save('/home/claude/kot/blink_check.png')
gif[0].save('/home/claude/kot/kotek_v3.gif', save_all=True,
            append_images=gif[1:], duration=120, loop=0)
