"""Turn full-res poses into pixel art at one shared scale and one shared palette."""
from PIL import Image
import numpy as np
from scipy import ndimage as ndi
import glob, os

SCALE = 96 / 465          # sitting pose -> 96 px tall; every pose uses the same factor
NCOL = 16

# peeking pose: cut away the wall, the screen edge will play its role
p = 'poses/5_zagladanie_full.png'
im = Image.open(p)
if im.width > 248:
    im.crop((0, 0, 248, im.height)).save(p)

files = sorted(glob.glob('poses/*_full.png'))
smalls = []
for f in files:
    im = Image.open(f).convert('RGBA')
    # shave the light fringe left over from the checkerboard
    arr = np.array(im)
    m = arr[..., 3] > 0
    m = ndi.binary_erosion(m, iterations=2)
    arr[..., 3] = np.where(m, 255, 0)
    im = Image.fromarray(arr, 'RGBA')
    w, h = im.size
    nw, nh = max(1, round(w * SCALE)), max(1, round(h * SCALE))
    # premultiply so transparent edge pixels don't drag colours to black
    a = np.array(im).astype(float)
    a[..., :3] *= a[..., 3:4] / 255
    pm = Image.fromarray(a.astype(np.uint8), 'RGBA').resize((nw, nh), Image.BOX)
    b = np.array(pm).astype(float)
    al = b[..., 3]
    rgb = np.where(al[..., None] > 0, b[..., :3] * 255 / np.maximum(al[..., None], 1), 0)
    smalls.append((f, np.clip(rgb, 0, 255).astype(np.uint8), al))

# shared palette from all opaque pixels of all poses
allpix = np.concatenate([rgb[al > 128] for _, rgb, al in smalls]).astype(int)
r_, g_, b_ = allpix[:, 0] + 1, allpix[:, 1] + 1, allpix[:, 2] + 1
green = (g_ / r_ > 0.8) & (b_ / g_ < 0.62) & (r_ < 150) & (g_ > 45)
def medcut(px, k):
    st = Image.fromarray(px.reshape(1, -1, 3).astype(np.uint8))
    q = st.quantize(colors=k, method=Image.MEDIANCUT, dither=Image.NONE)
    return np.array(q.getpalette()[:k * 3]).reshape(-1, 3)
print('green px', green.sum())
pal = medcut(allpix, NCOL - 3)
# olive/green accents (book, leaf) get their own small ramp, a touch greener than source
OLIVE = np.array([[52, 56, 34], [80, 88, 48], [118, 126, 70]])
pal = np.vstack([pal, OLIVE])
NC = len(pal)
palimg = Image.new('P', (1, 1))
palimg.putpalette(list(pal.flatten()) + [0] * (768 - NC * 3))
np.save('palette.npy', pal)

os.makedirs('pix', exist_ok=True)
for f, rgb, al in smalls:
    h, w = al.shape
    opaque = al > 120
    # keep the biggest blob + anything reasonably sized; drop dust
    lab, n = ndi.label(opaque)
    if n:
        sz = ndi.sum(opaque, lab, range(1, n + 1))
        keep = np.isin(lab, [i + 1 for i, s in enumerate(sz) if s >= 4])
        opaque &= keep
    # nearest palette colour (explicit, so the 16-entry palette is respected)
    flat = rgb.reshape(-1, 3).astype(int)
    base = pal[:NCOL - 3]
    idx = ((flat[:, None, :] - base[None, :, :]) ** 2).sum(2).argmin(1)
    r_, g_, b_ = flat[:, 0] + 1, flat[:, 1] + 1, flat[:, 2] + 1
    ol = (g_ / r_ > 0.78) & (b_ / g_ < 0.68) & (r_ < 160) & (g_ > 40)
    lum = flat.mean(1)
    idx = np.where(ol, NCOL - 3 + np.digitize(lum, [50, 75]), idx)
    print('  olive px', ol.sum())
    q = pal[idx].reshape(rgb.shape).astype(np.uint8)
    out = np.dstack([q, np.where(opaque, 255, 0)]).astype(np.uint8)
    name = os.path.basename(f).replace('_full', '')
    Image.fromarray(out, 'RGBA').save('pix/' + name)
    print(name, w, h)
