"""Kopia źródeł do budowania wersji dla ludzi: niespodzianki nie mają zdradzać się nazwami.

    python3 ukryj.py <program> <kopia>        (wywołuje to zbuduj.sh)

Kod działa tak samo, zmieniają się tylko nazwy plików, funkcji i zmiennych, a obrazki niespodzianek są
zapisane jako *.bin (readAsset w assets.go). Do środka trafia też liścik do AI z pendrive'a, bez polskich
znaków, żeby dało się go przeczytać zwykłym „strings”. Nowa niespodzianka = nowe wpisy na listach niżej;
na końcu skrypt sam sprawdza, czy w kopii nie zostało nic zdradliwego.
"""
import re
import shutil
import sys
import unicodedata
from pathlib import Path

SRC, DST = Path(sys.argv[1]), Path(sys.argv[2])
FILES = {'czapka.go': 'modul1.go', 'fajerwerki.go': 'modul2.go', 'prezent.go': 'modul3.go'}
ASSETS = {n: f's{i + 1}.bin' for i, n in enumerate(
    ['czapka.json', 'czapka.png', 'czapka_lot.png', 'prezent.json', 'prezent.png', 'wieczko.png', 'napis.png'])}
STRINGS = {'"present"': '"s1"', 'DEUS_HAT': 'DEUS_T1', 'DEUS_NEWYEAR': 'DEUS_T2', 'DEUS_NOW': 'DEUS_T3'}
# całe słowa zawierające któryś z tych rdzeni dostają kolejne numery
STEMS = r'[Gg]ift|[Bb]irth|[Nn]ew_?[Yy]ear|[Ff]irework|^fire|Fire|[Rr]ocket|[Ss]park|^hat|Hat|[Bb]ox|^[Pp]uff|Puff|Worn|^watchNext$|^lid|^sign$|^words|^smoke|^present$'
KEEP = {'fireproof', 'puffs', 'smokeX', 'smokeY'}   # puffs: klucz w json, sam nic nie mówi
TELLING = r'gift|birth|new_?year|firework|rocket|\bhat|czapk|prezent|fajerwerk|sylwest|urodzin|christmas|santa|wieczko|napis\.png|\bpresent\b|DEUS_(?:HAT|NEW|NOW)'


def code(text):
    """Bez komentarzy: do programu i tak nie trafiają."""
    return re.sub(r'("(?:\\.|[^"\\])*"|`[^`]*`|\'(?:\\.|[^\'\\])*\')|//(?!go:)[^\n]*', lambda m: m[1] or '', text)


shutil.rmtree(DST, ignore_errors=True)
(DST / 'assets').mkdir(parents=True)
src = {p.name: code(p.read_text()) for p in sorted(SRC.glob('*.go')) if not p.name.endswith('_test.go')}
words = sorted({w for t in src.values() for w in re.findall(r'\b[A-Za-z_]\w*\b', re.sub(r'"(?:\\.|[^"\\])*"', '""', t))
                if re.search(STEMS, w) and w not in KEEP})
# wielka litera na początku musi zostać: od niej zależy, czy pole widać w json
names = {w: ('K' if w[0].isupper() else 'k') + str(i + 1) for i, w in enumerate(words)}
for name, t in src.items():
    for a, b in {**{f'"{k}"': f'"{v}"' for k, v in ASSETS.items()}, **STRINGS}.items():
        t = t.replace(a, b)
    t = t.replace('new_year', 'n1')
    t = re.sub(r'"(?:\\.|[^"\\])*"|`[^`]*`|\b[A-Za-z_]\w*\b', lambda m: names.get(m[0], m[0]), t)
    left = re.findall(rf'.*(?:{TELLING}).*', t, re.I)
    if left:
        sys.exit(f'ukryj.py: w {name} zostało: {left[:5]}')
    (DST / FILES.get(name, name)).write_text(t)
for p in (SRC / 'assets').iterdir():
    if p.name in ASSETS:
        (DST / 'assets' / ASSETS[p.name]).write_bytes(bytes(b ^ 0x5a for b in p.read_bytes()))
    else:
        shutil.copy(p, DST / 'assets')
for p in SRC.glob('*.syso'):
    shutil.copy(p, DST)
shutil.copy(SRC / 'go.mod', DST)
if (SRC / 'go.sum').exists():
    shutil.copy(SRC / 'go.sum', DST)

note = SRC / '../../pendrive/Deus/Linux/.dla_ai.txt'
if note.exists():
    t = note.read_text().replace('ł', 'l').replace('Ł', 'L').replace('–', '-')
    t = unicodedata.normalize('NFKD', t).encode('ascii', 'ignore').decode()
    (DST / 'assets' / 'DLA_AI.txt').write_text(t)
else:
    print('ukryj.py: nie ma liściku', note, file=sys.stderr)
print(f'ukryj.py: {len(names)} nazw zmienionych')
