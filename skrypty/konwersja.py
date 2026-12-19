from PIL import Image, ImageDraw
import numpy as np
im = Image.open('ref3.png').convert('RGBA')
a = np.array(im).astype(int)
rgb = a[..., :3]
# background: near-white -> transparent; also drop the floor shadow
alpha0 = a[..., 3]
light = rgb.min(axis=2) > 225
a[..., 3] = np.where((alpha0 > 128) & ~light, 255, 0)
# drop floor shadow: low-alpha / pale pixels in the bottom strip
ys = np.arange(a.shape[0])[:, None]
shadow = (ys > 1090) & (rgb.mean(axis=2) > 150) & (alpha0 < 250)
a[..., 3] = np.where(shadow, 0, a[..., 3])
# remove shadow band at bottom (very light warm grey under paws)
img = Image.fromarray(a.astype(np.uint8))
bbox = img.getbbox()
img = img.crop(bbox)
print('bbox', bbox)
results = {}
for target in (64, 96):
    w, h = img.size
    s = target / h
    small = img.resize((max(1, round(w * s)), target), Image.BOX)
    arr = np.array(small)
    al = arr[..., 3]
    rgbs = Image.fromarray(arr[..., :3])
    q = rgbs.quantize(colors=14, method=Image.MEDIANCUT, dither=Image.NONE).convert('RGB')
    out = np.dstack([np.array(q), np.where(al > 160, 255, 0).astype(np.uint8)])
    res = Image.fromarray(out.astype(np.uint8), 'RGBA')
    res.save(f'ref_{target}.png')
    results[target] = res
# preview: original-ish vs 64 vs 96, each scaled to ~360 tall, on light and dark
tiles = []
for t, r in results.items():
    sc = 360 // t
    tiles.append(r.resize((r.width * sc, r.height * sc), Image.NEAREST))
pad = 20
W = sum(t.width for t in tiles) * 1 + pad * (len(tiles) + 1)
H = 360 * 2 + pad * 3
bg = Image.new('RGBA', (W, H), (236, 232, 226, 255))
ImageDraw.Draw(bg).rectangle([0, H // 2, W, H], fill=(46, 52, 66, 255))
x = pad
for t in tiles:
    bg.alpha_composite(t, (x, pad))
    bg.alpha_composite(t, (x, H // 2 + pad // 2))
    x += t.width + pad
bg.convert('RGB').save('podglad3.png')
