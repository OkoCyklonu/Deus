"""Usuwa plamę cienia, którą generator dodał pod łapkami przy odwracaniu się, i stawia łapki na podłodze.

    python3 zrodla/grafika/usun_cien.py

Wielokąty zaznaczone ręcznie na surowych klatkach 256 px.
"""
from PIL import Image, ImageDraw
from klatki import ROOT

ART, FLOOR = ROOT / 'pixel-art', 252


def below(y, x0=0, x1=256):
    return [(x0, y), (x1, y), (x1, 256), (x0, 256)]


CUT = {
    'odwraca': {
        1: [below(244, 0, 131)],
        2: [below(244, 0, 129)],
        3: [below(242, 0, 113), below(245, 156), below(250)],
        4: [below(239, 98, 127), below(245, 0, 132), below(246, 154), below(250)],
        5: [below(238, 93, 117), below(245)],
        6: [below(239, 101, 127), below(245)],
        7: [below(239, 0, 103), below(243)],
    },
    'wraca': {
        2: [below(240, 133, 154), below(246, 154)],
        3: [below(236, 0, 158), below(234, 119, 143), below(238, 191), below(245)],
        4: [below(236, 0, 118), [(141, 236), (158, 236), (163, 246), (141, 246)], below(245), below(238, 191)],
        5: [below(237, 0, 110), [(138, 236), (164, 236), (169, 242), (169, 256), (138, 256)], below(245, 137)],
        6: [below(238, 136, 154), below(244, 136), below(241, 175), below(246, 0, 111)],
        7: [below(247, 133, 166)],
    },
}
SRC = {'odwraca': 'odwraca-pixellab/v2-surowe', 'wraca': 'wraca-pixellab/surowe'}
OUT = {'odwraca': 'odwraca-pixellab/klatki-v2', 'wraca': 'wraca-pixellab/klatki'}

for name, cuts in CUT.items():
    (ART / OUT[name]).mkdir(parents=True, exist_ok=True)
    for i in range(9):
        im = Image.open(ART / SRC[name] / f'{i}.png').convert('RGBA')
        d = ImageDraw.Draw(im)
        for poly in cuts.get(i, []):
            d.polygon(poly, fill=(0, 0, 0, 0))
        out = Image.new('RGBA', im.size)
        out.paste(im, (0, FLOOR - im.getbbox()[3]))
        out.save(ART / OUT[name] / f'{i}.png')
