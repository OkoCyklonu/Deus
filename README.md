# Deus: kotek na pulpit

Prezent zrobiony samodzielnie: dymny kot-duszek, który mieszka w rogu ekranu, siedzi, leży, czyta, śpi, chodzi, lewituje i zagląda zza krawędzi ekranu. Dostarczany na pendrivie.

**Status (20.12.2026): animacje gotowe, program zoptymalizowany na Linuksie.** Sprawdzony na Mincie. Najnowszą wersję na Windowsa trzeba jeszcze obejrzeć na prawdziwym Windowsie, a kotka uruchomić na prawdziwym Debianie i Omarchy.

> Nowa rozmowa z Claude'em? Zacznij od **`KONTYNUACJA.md`** (pełny kontekst techniczny i następne kroki). Prompty do generowania grafik są w **`PROMPTY.md`**.

## Co jest gdzie

| Folder | Zawartość |
|---|---|
| `pendrive/Deus/` | **Gotowa paczka na pendrive**: Windows, Linux, reguły Hyprlanda, INSTRUKCJA.txt |
| `Deus-pendrive.zip` | To samo w jednym pliku zip |
| `koncepty/` | Koncepty 1–3 i arkusz 9 póz (`koncept_4_arkusz_poz.png`), z którego powstał kotek |
| `pixel-art/pozy/` | 9 póz w pixel arcie (96 px, wspólna paleta 16 kolorów) |
| `pixel-art/animacje/` | Paski klatek animacji (`_a` = bez mrugania, `_b` = z mrugnięciem) |
| `pixel-art/v4_wszystkie_pozy.gif` | Podgląd wszystkich animacji |
| `pixel-art/proby-gpt/` | Próby wygenerowania chodu w ChatGPT |
| `pixel-art/chod-pixellab/` | Surowe klatki chodu z PixelLab i podgląd stary/nowy |
| `pixel-art/przeciaganie-pixellab/`, `pixel-art/stoi-pixellab/` | Surowe klatki przeciągania i wspólna poza „stoi” |
| `pixel-art/*-pixellab/`, `pixel-art/bazy-256/` | Surowe klatki animacji i czyste pozy wyjściowe |
| `pixel-art/v7_wszystkie_nowe.gif` | Podgląd nowych animacji w jednym ciągu |
| `pixel-art/v1…v3` | Wcześniejsze próby (historia projektu) |
| `zrodla/program/` | Kod programu (Go + Ebitengine) z grafikami |
| `zrodla/grafika/` | Skrypty Pythona: wycinanie póz z arkusza, konwersja na pixel art, animacje |
| `skrypty/` | Stare skrypty z etapu testów (v3) |

## Pozy i animacje

| Animacja | Pliki | Kiedy się pojawia |
|---|---|---|
| Siedzi | `siedzi` | najczęściej, w przerwach |
| Kładzie się, leży, podnosi się | `kladzie`, `lezy`, `podnosi` | odpoczynek |
| Wyciąga książkę, czyta, odkłada | `ksiazka`, `czyta`, `odklada` | losowo i z menu |
| Odwraca się, siedzi tyłem, wraca | `odwraca`, `tylem`, `wraca` | „patrzy w ekran” |
| Wzlatuje, lewituje, ląduje | `wzlatuje`, `lewituje`, `laduje` | losowo i przy przeciąganiu myszą |
| Ziewa, zasypia, śpi, budzi się | `ziewa`, `zasypia`, `spi`, `budzi` | losowo, częściej po ok. 4 min czuwania, i z menu |
| Wstaje, idzie, zatrzymuje się, siada | `wstaje`, `idzie`, `staje`, `siada` | spacery wzdłuż dołu ekranu |
| Przeciąga się | `przeciaga` | po przebudzeniu, losowo i z menu |
| Myje łapkę | `myje` | losowo |
| Trzepie uchem | `ucho` | co jakiś czas |
| Kicha obłoczkiem dymu | `kicha` + `klebek` | losowo, rzadko |
| Bawi się z motylem | `motyl` + `motylek` | losowo i z menu („Pobaw się”) |
| Motylek z książki | `czyta` + `motylek_lisc` | czasem przy czytaniu |
| Przynosi liść | `idzie`, `staje` + `lisc` | czasem, gdy wraca zza krawędzi ekranu |
| Prezent urodzinowy | `siedzi`, `macha` + `prezent`, `wieczko`, `napis` | 6 marca |
| Czai się i skacze | `skacze` | losowo i z menu („Pobaw się”), gdy ma miejsce |
| Macha łapką | `macha` | po kliknięciu (plus serduszko) |
| Wychyla się zza rogu, rozgląda, chowa | `wychyla`, `zagladanie`, `chowa` | przy prawej krawędzi ekranu |

Nieużywane, zostawione w plikach: drapanie się przednią i tylną łapką (`pixel-art/animacje/drapie_a.png`, `drapie_tylna_a.png`).

Wszystkie klatki pochodzą z PixelLab i mają żywy, dymny ogon. Pozy spoczynkowe mają wariant `_b` z mrugnięciem.

## Sterowanie

- **Lewy klik:** macha łapką (budzi, jeśli śpi).
- **Przeciągnięcie:** lewituje; tam, gdzie się go puści, jest odtąd jego „podłoga”.
- **Prawy klik:** menu z opcjami Pogłaszcz, Idź spać / Obudź się, Pobaw się, Poczytaj, Przeciągnij się, Tempo (spokojne / zwykłe / żywe / pokaz: jak często kotek zmienia zajęcie; pokaz prezentuje po kolei wszystkie animacje), Picie wody (wł. / wył.: mniej więcej co godzinę pergamin z roślinką przypomina o wodzie), Większy / Mniejszy (1×–4×), Na dół ekranu, Start z systemem, Zamknij.
- Na Windowsie kotek chowa się, gdy inna aplikacja jest na pełnym ekranie (gra, film).
- Uruchomiona może być tylko jedna kopia programu naraz.

## Systemy

| System | Jak uruchomić | Uwagi |
|---|---|---|
| Windows 10/11 | `Windows/Deus.exe` | brak płatnego podpisu → może pojawić się ostrzeżenie SmartScreen |
| Linux Mint / Debian | `sh Linux/uruchom.sh` | skrypt sam wybiera x86_64 albo ARM64 i kopiuje kotka do `~/.local/share/deus` |
| Omarchy (Hyprland) | jak wyżej + reguła okna z `Hyprland/` | trzy wersje reguł: Lua (0.55+), 0.53–0.54, starsza (≤0.52); Omarchy 4 używa wersji Lua; autostart opisany w tych samych plikach |

Na Linuxie program działa przez X11 (na Waylandzie przez XWayland), więc zachowuje się tak samo na GNOME i Cinnamonie. Na Hyprlandzie kotek znika na ułamek sekundy przy otwieraniu i zamykaniu menu (powód w `KONTYNUACJA.md`).

## Technologia

- **Go + Ebitengine 2.10**: jeden kod, kompilacja na Windows/Linux x86_64/Linux ARM64 bez instalowania czegokolwiek u odbiorcy (pliki są samodzielne, ok. 10–11 MB).
- Okno: bez ramki, przezroczyste, zawsze na wierzchu, ukryte z paska zadań.
- Grafika jest wbudowana w program; ustawienia zapisuje w `config.json` (Windows: `%APPDATA%\Deus`, Linux: `~/.config/Deus`).
- Zamiast planowanego Godota użyty został Go: Godota nie dało się pobrać w środowisku, w którym powstawał program, a Go daje mniejsze pliki i prostsze uruchamianie.

## Jak zbudować ponownie

Pipeline grafiki (`zrodla/grafika/`): `wytnij.py` (czysta poza z arkusza) → PixelLab (klatki ruchu) → `zbuduj_paski.py` (skala, paleta, liść, mruganie, dopasowanie przejść; chód robi osobno `chod.py`). Wynik trafia do `zrodla/program/assets/`. Wystarczy Python z Pillow. Starsze `extract.py`, `pixelize.py` i `anim.py` zostały dla historii.

Program (`zrodla/program/`): `sh zbuduj.sh` pobiera zależności przez git, przygotowuje je i buduje wszystkie trzy wersje do `build/`. Na własnym komputerze z Go ≥ 1.25 wystarczy usunąć sekcję `replace` z `go.mod`, uruchomić `go mod tidy` i `go build` (dla Windowsa z `-ldflags "-H windowsgui"`).

## Historia zmian

- **16.12:** pierwsza działająca wersja (9 póz, menu, przeciąganie, zaglądanie zza krawędzi).
- **16.12:** naprawione zawieszanie na Windowsie po kliknięciu kotka.
- **17–19.12:** testy generowania prawdziwych klatek ruchu (chód), plik z promptami.
- **19.12:** nowy chód z prawdziwych klatek, prędkość dopasowana do kroku; zaglądający kotek dotyka krawędzi ekranu (wcześniej zostawała przerwa).
- **19.12:** przeciąganie się jako osobna animacja.
- **19.12:** wstawanie, siadanie, zatrzymywanie się, ziewanie, zasypianie, budzenie i mycie łapki; płynne przejścia między pozami.
- **19.12:** wszystkie stare pozy zastąpione nowymi animacjami (bez resztek szachownicy), płynne przejścia do każdej pozy, prawdziwe wychylanie się zza rogu.
- **19.12 (poprawki):** równa wielkość kotka we wszystkich pozach, otwarte oczy w locie, nowe odwracanie się tyłem i osobny ruch powrotu.
- **19.12 (zabawy):** kichanie, trzepnięcie uchem, motyl, skok; nowe menu z listkami i dymem, nowa ikona (także w `Deus.exe`).
- **20.12:** tempo w menu, aureola z run przy czytaniu, kolorowe motyle, deseczki z runami na ramce menu, menu zamykane kliknięciem obok, liść w pyszczku, motylek z książki, prezent na 6 marca.
- **20.12 (optymalizacja):** na Mincie siedzący kotek zużywa ok. 4% jednego rdzenia zamiast 36% i 100 MB pamięci zamiast 137 MB.
- **20.12 (poprawki):** menu nie skacze przy otwieraniu także na Windowsie (sprawdzone w Wine); zmiany dla Hyprlanda i instrukcja dla Omarchy 4.

## Do zrobienia przed wręczeniem

1. Windows: obejrzeć nową wersję i zmierzyć zużycie (lista w `KONTYNUACJA.md`, „Optymalizacja”).
2. Test na prawdziwym Debianie (Mac mini) i Omarchy (reguły Hyprlanda).
3. Opcjonalnie: liścik do paczki na pendrivie.
