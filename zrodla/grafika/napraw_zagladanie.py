"""Poza 'zagladanie': usuwa resztki szachownicy z ogona i zaślepia dziurę kolorem sąsiedniego futra.

    python3 zrodla/grafika/napraw_zagladanie.py <wejście.png> <wyjście.png>
"""
import sys
from PIL import Image
im = Image.open(sys.argv[1]).convert('RGBA')
p, (w, h) = im.load(), im.size
eye = lambda x, y: 150 < x < 250 and 170 < y < 260
for y in range(h):
    for x in range(min(w, 244)):
        r, g, b, a = p[x, y]
        if a and not eye(x, y) and (x < 78 or y > 250) and (r + g + b) / 3 > 125 and r - b < 44:
            p[x, y] = (0, 0, 0, 0)
# dziura w ogonie: wielokąt między zachowanymi brzegami ogona
from PIL import ImageDraw
m = Image.new('L', im.size)
ImageDraw.Draw(m).polygon([(92, 262), (112, 254), (128, 262), (142, 276), (152, 290), (166, 302), (164, 330), (120, 330), (100, 300)], fill=255)
M = m.load()
CREAM, TAN, EDGE = (238, 207, 179), (205, 168, 140), (128, 97, 80)
hole = {(x, y) for y in range(h) for x in range(w) if M[x, y] and (not p[x, y][3] or sum(p[x, y][:3]) > 600)}
new = {}
for x, y in hole:
    # ciemniejszy brzeg od strony prześwitu, kremowy środek
    d = min((abs(i) + abs(j) for i in range(-5, 6) for j in range(-5, 6)
             if (x + i, y + j) not in hole and 0 <= x + i < w and 0 <= y + j < h and not p[x + i, y + j][3]), default=9)
    c = EDGE if d <= 2 else TAN if d <= 5 else CREAM
    new[x, y] = (*c, 255)
for q, c in new.items():
    p[q] = c
im.save(sys.argv[2])
