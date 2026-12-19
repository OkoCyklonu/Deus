# Prompty do generowania grafik kotka

Prompty są po angielsku, bo generatory lepiej je rozumieją. Zawsze **dołączaj referencję**: obecnego kotka z `pixel-art/pozy/` (np. `0_siedzi.png`, `7_idzie.png`) albo arkusz `koncepty/koncept_4_arkusz_poz.png`.

## Zasady (ważniejsze niż sam prompt)

1. **Tło jednolite białe.** Nigdy szachownica „przezroczystości”: generator ją wtapia w obrazek i trudno ją usunąć.
2. **Jeden obrazek z klatkami w rzędzie, nie GIF.** W jednym obrazie generator trzyma spójność lepiej.
3. **Zamrażaj wszystko poza tym, co ma się ruszać.** Ogon, mruganie i oddech dodaje Claude w kodzie, spójnie. Generator ma tylko narysować ruch nóg, łapki albo głowy.
4. **Prędkości nie ustawia się promptem.** Tempo (ms na klatkę) ustawia Claude przy składaniu. Ty decydujesz o liczbie klatek i o tym, co jest w każdej z nich.
5. **Jeśli arkusz nie wychodzi** (klatki prawie takie same), generuj **każdą klatkę osobno jako edycję tego samego obrazka** (szablon C).
6. Lepiej 4 wyraźnie różne klatki niż 8 prawie identycznych. Płynność dokłada się przy składaniu.

## A. Arkusz klatek: szablon ogólny

```
Pixel art sprite sheet, [N] frames in a single horizontal row, equal spacing,
plain solid white background (no checkerboard, no transparency pattern).
The exact same cat as in the reference image: same colors, same cream flame
markings in the same places, same belt and leaf.
[WIDOK I CZYNNOŚĆ]
[OPIS KAŻDEJ KLATKI]
ONLY [CO SIĘ RUSZA] moves. Head, eyes (open), ears, tail, markings and belt are
IDENTICAL in every frame. Same size and same ground line in every frame.
Exaggerated, clearly different [CO SIĘ RUSZA] positions in every frame.
```

## B. Gotowe prompty

### Chód (najważniejszy)
```
Pixel art sprite sheet, 4 frames in a single horizontal row, equal spacing,
plain solid white background (no checkerboard). The exact same cat as in the
reference image: same colors, same cream flame markings, same belt and leaf.
Side view, facing left, walking cycle.
Frame 1: front-left leg stretched far forward, back-right leg stretched far back.
Frame 2: all legs under the body, body 1 pixel higher.
Frame 3: front-right leg stretched far forward, back-left leg stretched far back.
Frame 4: all legs under the body, body 1 pixel higher.
ONLY the legs move. Head, eyes (open), ears, tail, markings and belt are
IDENTICAL in every frame. Same size and same ground line in every frame.
Exaggerated, clearly different leg positions in every frame.
```

### Mycie łapki
```
Pixel art sprite sheet, 6 frames in a single horizontal row, plain solid white
background (no checkerboard). The exact same cat as in the reference image.
Sitting, front view slightly turned. Washing its paw.
Frame 1: both front paws on the ground. Frame 2: right front paw lifting.
Frame 3: paw raised to the mouth. Frame 4: licking the paw, head slightly tilted,
eyes closed. Frame 5: same as frame 3. Frame 6: paw lowering.
ONLY the right front paw and the head move. Body, tail, markings and belt are
IDENTICAL in every frame. Same size and same ground line in every frame.
```

### Przeciąganie się (np. po przebudzeniu)
```
Pixel art sprite sheet, 5 frames in a single horizontal row, plain solid white
background (no checkerboard). The exact same cat as in the reference image.
Side view, facing left. Stretching like a real cat.
Frame 1: standing on all fours. Frame 2: front legs sliding forward, chest going down.
Frame 3: full stretch, chest low, rear up, front legs fully extended, eyes closed.
Frame 4: halfway back up. Frame 5: standing on all fours again.
Markings, colors, belt and tail shape stay the same. Same size and same ground line.
```

### Zasypianie (przejście siedzi → śpi)
```
Pixel art sprite sheet, 4 frames in a single horizontal row, plain solid white
background (no checkerboard). The exact same cat as in the reference image.
Frame 1: sitting, eyes half closed. Frame 2: lying down, head up, eyes closed.
Frame 3: lying, head lowering onto the paws. Frame 4: curled up asleep, tail
wrapped around the body (like the sleeping pose in the reference).
Same colors, markings and size in every frame.
```

### Ziewanie
```
Pixel art sprite sheet, 4 frames in a single horizontal row, plain solid white
background (no checkerboard). The exact same cat as in the reference image,
sitting. Frame 1: mouth closed. Frame 2: mouth half open, eyes squinting.
Frame 3: wide yawn, eyes closed, ears slightly back. Frame 4: mouth closed, eyes
half open. ONLY the head moves. Everything else IDENTICAL in every frame.
```

## C. Klatka po klatce (edycja jednego obrazka)

Najpierw wygeneruj albo wybierz jedną dobrą pozę bazową. Potem dla każdej klatki osobno:

```
Edit this image: change ONLY the legs. [OPIS POZYCJI NÓG].
Keep everything else pixel-identical: head, eyes, ears, tail, markings, belt,
colors, size and position. Plain solid white background.
```

Pozycje nóg do chodu:
1. *front-left leg stretched far forward, back-right leg stretched far back, the other two under the body*
2. *all four legs under the body, body slightly higher*
3. *front-right leg stretched far forward, back-left leg stretched far back, the other two under the body*
4. *all four legs under the body, body slightly higher*

## D. Nowa poza (pojedynczy obrazek)

```
Pixel art, the exact same cat as in the reference image (same colors, cream flame
markings, belt and leaf), [POZA, np. "sitting and looking up at a butterfly"],
full body visible, same size as the reference, plain solid white background
(no checkerboard).
```

## Narzędzia

| Narzędzie | Do czego | Darmowe? |
|---|---|---|
| ChatGPT (obecnie używany) | pozy, edycje klatka po klatce | tak, z limitem |
| PixelLab | animacje z gotowego sprite'a (szkielet, pozy) – najlepszy kandydat na chód | ok. 40 generacji na próbę, potem płatny |
| Retro Diffusion | pixel art na prawdziwej siatce, też animacje | trochę darmowych kredytów |
| Ludo.ai | sprite'y i klatki animacji | dzienne darmowe kredyty (zależnie od regionu) |

Dane o darmowych limitach pochodzą z grudnia 2026 i mogą się zmienić.

## Próby do tej pory

- `pixel-art/proby-gpt/chod_proba1.gif`: 8 klatek. Wzór na futrze i ogon zmieniają się w każdej klatce („gotują się”), nogi nie robią cyklu.
- `pixel-art/proby-gpt/chod_proba2.gif`: prompt z punktu A. Spójność bardzo dobra (głowa, ogon, plamki, białe tło), ale **nogi prawie się nie ruszają**. Jako statyczna poza do chodzenia jest ładniejsza od obecnej.
