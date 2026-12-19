"""Cut the 3x3 pose sheet into 9 transparent RGBA images (full resolution)."""
from PIL import Image
import numpy as np
from scipy import ndimage as ndi

im = np.array(Image.open('src/sheet.png').convert('RGB')).astype(int)
H, W, _ = im.shape
mx, mn = im.max(2), im.min(2)
neutral_light = (mx - mn <= 12) & (mn >= 196)

# background = neutral-light pixels connected to the border, plus big enclosed
# neutral-light areas (gaps between tail and body). Small ones (eye shine) stay.
lab, n = ndi.label(neutral_light)
sizes = ndi.sum(np.ones_like(lab), lab, index=np.arange(n + 1))
border = set(np.unique(np.r_[lab[0], lab[-1], lab[:, 0], lab[:, -1]]))
bg = np.zeros_like(neutral_light)
for i in range(1, n + 1):
    if i in border or sizes[i] > 150:
        bg |= lab == i

fg = ~bg
# tidy edges: drop 1-px speckles, fill pinholes
fg = ndi.binary_opening(fg, iterations=1)
fg = ndi.binary_fill_holes(fg) & (fg | ~neutral_light)  # fill only non-bg-looking holes

names = ['siedzi', 'spi', 'lewituje',
         'lezy', 'czyta', 'zagladanie',
         'macha', 'idzie', 'tylem']
cell = W / 3
lab2, n2 = ndi.label(fg)
objs = ndi.find_objects(lab2)
sizes2 = ndi.sum(np.ones_like(lab2), lab2, index=np.arange(1, n2 + 1))
for k, name in enumerate(names):
    r, c = divmod(k, 3)
    mask = np.zeros_like(fg)
    for i, sl in enumerate(objs):
        if sizes2[i] < 40:
            continue
        cy = (sl[0].start + sl[0].stop) / 2
        cx = (sl[1].start + sl[1].stop) / 2
        if int(cy // cell) == r and int(cx // cell) == c:
            mask |= lab2 == i + 1
    rgba = np.dstack([im, np.where(mask, 255, 0)]).astype(np.uint8)
    img = Image.fromarray(rgba, 'RGBA')
    img = img.crop(img.getbbox())
    img.save(f'poses/{k}_{name}_full.png')
    print(name, img.size)
