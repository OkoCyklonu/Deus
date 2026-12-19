# Deus: kotek na pulpit

Prezent zrobiony samodzielnie: dymny kot-duszek, który mieszka w rogu ekranu, siedzi, leży, czyta, śpi, chodzi, lewituje i zagląda zza krawędzi ekranu. Dostarczany na pendrivie.

**Status (19.12.2026): program działa na Windowsie i Mincie; trwa poprawianie animacji.** Debian i Omarchy jeszcze nie testowane.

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
| `pixel-art/{wstaje,ziewa,zasypia,myje}-pixellab/` | Surowe klatki pozostałych animacji |
| `pixel-art/v5_dzien_kotka.gif` | Podgląd nowych animacji w jednym ciągu |
| `pixel-art/v1…v3` | Wcześniejsze próby (historia projektu) |
| `zrodla/program/` | Kod programu (Go + Ebitengine) z grafikami |
| `zrodla/grafika/` | Skrypty Pythona: wycinanie póz z arkusza, konwersja na pixel art, animacje |
| `skrypty/` | Stare skrypty z etapu testów (v3) |

## Pozy i animacje

| Poza | Plik | Animacja | Kiedy się pojawia |
|---|---|---|---|
| Siedzi | `siedzi` | ogon, oddech, mruganie | najczęściej, w przerwach |
| Leży | `lezy` | ogon, oddech, mruganie | odpoczynek |
| Czyta książkę | `czyta` | ogon, oddech, mruganie | losowo i z menu |
| Śpi | `spi` | oddech, dymek, unoszące się „z” | losowo, częściej po ok. 4 min czuwania |
| Lewituje | `lewituje` | ogon + unoszenie się | losowo i przy przeciąganiu |
| Zagląda zza rogu | `zagladanie` | ogon, mruganie, wysuwanie się | wychodzi za prawą krawędź ekranu i zagląda |
| Macha łapką | `macha` | ruch łapki, ogon, serduszko | po kliknięciu |
| Idzie | `idzie` | prawdziwy krok (8 klatek z PixelLab), ogon, mruganie | spacery wzdłuż dołu ekranu |
| Przeciąga się | `przeciaga` | 17 klatek z PixelLab, jednorazowo | po przebudzeniu, losowo i z menu |
| Ziewa | `ziewa` | jednorazowo | losowo i zwykle przed snem |
| Myje łapkę | `myje` | jednorazowo | losowo |
| Przejścia | `staje`, `siada`, `wstaje`, `zasypia`, `budzi` | jednorazowo | automatycznie między pozami |
| Tyłem | `tylem` | ogon | „patrzy w ekran” |

## Sterowanie

- **Lewy klik:** macha łapką (budzi, jeśli śpi).
- **Przeciągnięcie:** lewituje; tam, gdzie się go puści, jest odtąd jego „podłoga”.
- **Prawy klik:** menu z opcjami Pogłaszcz, Idź spać / Obudź się, Poczytaj, Przeciągnij się, Większy / Mniejszy (1×–4×), Na dół ekranu, Start z systemem, Zamknij.
- Na Windowsie kotek chowa się, gdy inna aplikacja jest na pełnym ekranie (gra, film).
- Uruchomiona może być tylko jedna kopia programu naraz.

## Systemy

| System | Jak uruchomić | Uwagi |
|---|---|---|
| Windows 10/11 | `Windows/Deus.exe` | brak płatnego podpisu → może pojawić się ostrzeżenie SmartScreen |
| Linux Mint / Debian | `sh Linux/uruchom.sh` | skrypt sam wybiera x86_64 albo ARM64 i kopiuje kotka do `~/.local/share/deus` |
| Omarchy (Hyprland) | jak wyżej + reguła okna z `Hyprland/` | trzy wersje reguł: Lua (0.55+), 0.53–0.54, starsza (≤0.52); autostart przez `exec-once` |

Na Linuxie program działa przez X11 (na Waylandzie przez XWayland), więc zachowuje się tak samo na GNOME, Cinnamonie i Hyprlandzie.

## Technologia

- **Go + Ebitengine 2.10**: jeden kod, kompilacja na Windows/Linux x86_64/Linux ARM64 bez instalowania czegokolwiek u odbiorcy (pliki są samodzielne, ok. 8–9 MB).
- Okno: bez ramki, przezroczyste, zawsze na wierzchu, ukryte z paska zadań.
- Grafika jest wbudowana w program; ustawienia zapisuje w `config.json` (Windows: `%APPDATA%\Deus`, Linux: `~/.config/Deus`).
- Zamiast planowanego Godota użyty został Go: Godota nie dało się pobrać w środowisku, w którym powstawał program, a Go daje mniejsze pliki i prostsze uruchamianie.

## Jak zbudować ponownie

Pipeline grafiki (`zrodla/grafika/`): `extract.py` (wycina pozy z arkusza i usuwa szachownicę) → `pixelize.py` (96 px, wspólna paleta) → `anim.py` (klatki animacji; tu są współrzędne ogonów i oczu każdej pozy). Wynik trafia do `zrodla/program/assets/`.

Program (`zrodla/program/`): `sh zbuduj.sh` pobiera zależności przez git, przygotowuje je i buduje wszystkie trzy wersje do `build/`. Na własnym komputerze z Go ≥ 1.25 wystarczy usunąć sekcję `replace` z `go.mod`, uruchomić `go mod tidy` i `go build` (dla Windowsa z `-ldflags "-H windowsgui"`).

## Historia zmian

- **16.12:** pierwsza działająca wersja (9 póz, menu, przeciąganie, zaglądanie zza krawędzi).
- **16.12:** naprawione zawieszanie na Windowsie po kliknięciu kotka.
- **17–19.12:** testy generowania prawdziwych klatek ruchu (chód), plik z promptami.
- **19.12:** nowy chód z prawdziwych klatek, prędkość dopasowana do kroku; zaglądający kotek dotyka krawędzi ekranu (wcześniej zostawała przerwa).
- **19.12:** przeciąganie się jako osobna animacja.
- **19.12:** wstawanie, siadanie, zatrzymywanie się, ziewanie, zasypianie, budzenie i mycie łapki; płynne przejścia między pozami.

## Do zrobienia przed wręczeniem

1. Ładniejsze animacje z prawdziwych klatek (chód, przeciąganie, wstawanie, siadanie, sen, ziewanie i mycie gotowe; dodatkowe do wyboru).
2. Test na Debianie (Mac mini) i Omarchy (reguły Hyprlanda).
3. Opcjonalnie: liścik do paczki na pendrivie.
