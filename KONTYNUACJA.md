# KONTYNUACJA: przeczytaj na początku nowej rozmowy

Ten plik jest dla Claude'a w nowym czacie. Julka może po prostu napisać: „przeczytaj KONTYNUACJA.md w folderze APP/Deus i działamy dalej”.

## Co to za projekt

**Deus** to prezent, który Julka robi dla bliskiej osoby: animowany dymny kot-duszek (pixel art), który mieszka w rogu ekranu. Dostarczany na pendrivie. Osoba obdarowana ma **Debiana na Macu mini** (najpewniej Intel), **Omarchy** (Arch + Hyprland) na laptopie, a Julka testuje na **Windowsie** i **Linux Mincie**.

Folder projektu u Julki: `C:\Users\julka\Desktop\APP\Deus` (Windows). Julka nie umie rysować; grafiki generuje w ChatGPT (testuje też PixelLab, Retro Diffusion, Ludo.ai). Rozmawiamy po polsku.

## Stan na 19.12.2026

- ✅ Program działa na **Windowsie i Mincie** (przetestowane przez Julkę).
- ✅ Naprawiony błąd zawieszania na Windowsie po kliknięciu (opis niżej, w „Pułapkach”).
- ⏳ Debian (Mac mini) i Omarchy jeszcze nie testowane.
- ▶️ **Obecny etap: poprawianie animacji.** Julka chce, żeby wyglądały ładniej i naturalniej. Generuje klatki według `PROMPTY.md`. **Chód jest gotowy** (PixelLab, 8 klatek, wstawiony do programu i sprawdzony na Mincie). **Gotowe są też:** przeciąganie, wstawanie, siadanie, zatrzymywanie się, ziewanie, zasypianie, budzenie i mycie łapki (podgląd: `pixel-art/v7_wszystkie_nowe.gif`). Nowego `Deus.exe` nikt jeszcze nie uruchomił na Windowsie.

## Najbliższe kroki

1. Poprawki do gotowych animacji (zostało 6 generacji PixelLab, tylko na poprawki; lista animacji jest zamknięta). Metoda: patrz „Metoda PixelLab”. Wspólna poza „stoi”: `pixel-art/stoi-pixellab/stoi_baza.png`. Wszystkie pozy mają już nowe animacje i płynne przejścia.
   Jeśli klatki przyjdą z innego generatora: wyciąć, zrobić pixel art w tej samej skali i palecie, ułożyć w pasek, dodać do programu, przebudować, wysłać nowe pliki do jej folderu (pendrive + zip).
2. Zebrać od Julki uwagi z testów (tempo, częstotliwość zachowań, ruch ogona) i poprawić w kodzie.
3. ✅ Kichanie, trzepnięcie uchem, skok i motyl są gotowe (podgląd: `pixel-art/v8_nowe_zabawy.gif`).
4. ⏸️ **Cząsteczki z ogona: Julka się zastanawia, NIE wstawiać do programu bez jej decyzji.** Są tylko podglądy w `pixel-art/probki/`, robi je `zrodla/grafika/probka_czasteczek.py <plik.gif> [kreski|plomien]`. Aktualna wersja to `plomien_ogona.gif`: pionowe kreseczki 1 px z obu stron ogona zbiegają się w czubek nad końcówką, zawsze za głową, łapkami i tułowiem (`is_body`). Wcześniejsze próby: `dym_z_ogona.gif`, `czasteczki_ogona.gif` (kłębki), `kreseczki_ogona.gif`. Claude poleca ilość „dużo”. Przy wstawianiu trzeba zaznaczyć ogon we wszystkich animacjach (teraz tylko `siedzi` i `idzie`).
5. ✅ **Aureola z run przy czytaniu jest w programie** (`aureola.go`). Ustalenia Julki z 20.12.2026: szeroki pierścień; tył chowa się za uszami (przy czubkach uszu ok. 1/3 runy), przód przechodzi normalnie przed uszami i czołem; przechył równoległy do linii głowy (-5°). Runy zapalają się po otwarciu książki i gasną przed jej odłożeniem, w tej samej kolejności (pierwsza zapalona znika pierwsza, `runeOn`), także po kliknięciu (`do` czeka `haloOut`). Podglądy robi `zrodla/grafika/probka_aureoli.py <folder>`; te same liczby są w obu plikach.
6. ✅ **Deseczki z runami na ramce menu są w programie** (`deseczki.go`, zaakceptowane przez Julkę 20.12.2026). Runy zapalają się po kolei po otwarciu menu i gasną, świecą też po najechaniu na „Poczytaj”; przy zamykaniu bez efektu, żeby go nie opóźniać. Deski rysuje `zrodla/grafika/deseczki.py`, podgląd świecenia `probka_swiecenia.py` (`pixel-art/probki/deseczki_swiecenie.gif`); czasy i runy są w obu miejscach te same.
7. ⏸️ **Cztery pomysły Julki (20.12.2026), liść, motyl i prezent są w programie, dymny uśmiech odłożony.** Robi je `zrodla/grafika/probka_pomysly.py` z gotowych klatek:
   - ✅ **w programie** (`lisc.go`): `pomysl_lisc.gif`: samo wychodzenie i zaglądanie zza krawędzi bez zmian, ale przy ok. co czwartym powrocie (`leafChance`; w tempie „pokaz” zawsze) kotek wchodzi z liściem w pyszczku, upuszcza, liść huśta się jak piórko i znika w dymie. Liść podąża za głową (`head_moves`).
   - ✅ **w programie** (`motyl.go`, ok. co czwarte czytanie, `bookMothChance`; w „pokazie” zawsze): `pomysl_motyl.gif`: motyl w kolorze liścia wylatuje z książki i siada na czubku ucha.
   - ⏸️ **odłożony, Julka na razie rezygnuje, ale pliki mają zostać** (może wróci): `pomysl_usmiech.gif`: „puf”, zostają kocie oczy i szeroki uśmiech z ząbkami (`grin`) i opadający liść, „puf” i kotek jest obok. Rozsypywanie w cząsteczki odrzucone. Chmurka (`Puf`) w stylu obłoczka z kichnięcia.
   - ✅ **w programie** (`prezent.go`, stan `present`): `pomysl_prezent.gif`: **6 marca**, przy każdym uruchomieniu (a gdy kotek już działa, sam zamienia się w prezent po północy), podskakujące pudełko w kolorze liścia; po kliknięciu wyskakuje kotek, motylki, macha łapką, napis „Wszystkiego najlepszego” w stylu run. Pudełko czeka na kliknięcie; po 24 s podskakuje rzadziej. Podgląd w dowolny dzień: `DEUS_STATE=present`. Grafiki i dane (`prezent.png`, `wieczko.png`, `napis.png`, `prezent.json`) robi `probka_pomysly.py zasoby`. W `INSTRUKCJA.txt` celowo nic o tym nie ma, bo to niespodzianka.
   Generacje PixelLab: zostało 5 z 40 (jedna próba dymu wyszła nieudana, nieużyta). Julka przeznaczyła maks. 2 na prezent i 2 na dym. Optymalizacja zużycia procesora: na samym końcu.
8. Przed wręczeniem: test na Debianie/Omarchy (reguły Hyprlanda w `pendrive/Deus/Hyprland/` są niesprawdzone; składnia zależy od wersji Hyprlanda).

## Jak to jest zbudowane

**Program:** Go + Ebitengine v2.10.7, kod w `zrodla/program/`:

| Plik | Co robi |
|---|---|
| `main.go` | start, jedna kopia naraz (port 127.0.0.1:47391), opcje okna (przezroczyste, bez ramki, zawsze na wierzchu, bez paska zadań, klasa X11 „Deus”) |
| `pet.go` | maszyna stanów i zachowania, rysowanie, przeciąganie, cząsteczki („z”, serduszko) |
| `motyl.go` | losowy kolor skrzydeł przy każdym motylu (`newMoth`): odcień inny niż poprzednio, nigdy czarny, tułów bez zmian. Przykłady: `pixel-art/probki/kolory_motyla.png` |
| `lisc.go` | liść przyniesiony w pyszczku: trzyma się głowy, spada jak piórko, znika w dymie (stan `drop`); kliknięty kotek wypuszcza go od razu po zatrzymaniu |
| `prezent.go` | urodzinowy prezent: pudełko, wyskakujący kotek, motylki, napis, rysunkowy „puf”. Poza Linuksem z X11 okno jest wtedy wyższe o `giftRoom` |
| `aureola.go` | pierścień run nad czytającym kotkiem, rysowany w dwóch warstwach (za i przed kotkiem) |
| `deseczki.go` | deseczki z runami na ramce menu i ich świecenie |
| `menu.go` | menu pod prawym klikiem: ramka z PixelLab (`menu_gora/srodek/dol.png`, środek powtarzany), ikonki `ico_*.png`, napisy `lbl_*.png`, animowany dym. Grafiki robi `zrodla/grafika/menu_i_ikony.py`, także `ikona_windows_amd64.syso` (ikona w `Deus.exe`, `go build` dołącza ją sam). W `anims.json`: `fly` = tor motyla, `puff` = skąd leci obłoczek, `move` = przesunięcie w trakcie skoku |
| `assets.go` | wczytywanie animacji z `assets/` (wbudowane w plik exe przez `embed`) |
| `input_linux.go` | która część okna przyjmuje kliknięcia (Linux) |
| `clicks_linux.go` | kliknięcia na całym ekranie, gdy menu jest otwarte (XInput2); klik poza menu je zamyka. Na Windowsie to samo robi `GetAsyncKeyState` w `platform_windows.go` |
| `config.go` | `config.json` (skala, wysokość „podłogi”, pozycja x) |
| `platform_windows.go` | obszar roboczy (bez paska zadań), autostart (rejestr + kopia do %LOCALAPPDATA%\Deus), wykrywanie pełnego ekranu innej aplikacji |
| `platform_linux.go` | `_NET_WORKAREA` przez purego/libX11, autostart (`~/.config/autostart/deus.desktop` + kopia do `~/.local/share/deus/deus`) |
| `zbuduj.sh` | **odtwarza całe środowisko i buduje 3 pliki** (sprawdzone 19.12) |

**Stany kotka** (`pet.go`, `setState` i `pickNext`): `sit`, `lie`, `read`, `back`, `sleep`, `walk`, `float`, `peek` (wieloetapowy: idzie do prawej krawędzi, chowa się, zagląda, wraca), `wave` (po kliknięciu), `stretch`, `yawn`, `wash`, `drag` oraz przejścia (`wayIn`/`wayOut`): `standup`/`sitdown`, `doze`/`wake`, `liedown`/`getup`, `takebook`/`putbook`, `turnaway`/`turnback`, `liftoff`/`land` i `stop`.

**Postawy:** siedzenie jest węzłem, a każda inna postawa (stoi, śpi, leży, czyta, tyłem, w powietrzu) ma z niego wejście i wyjście (`posture`). `p.do("stan", ...)` ustawia kolejkę i sam dokłada przejścia, np. ze snu `p.do("stretch", "sit")` daje: budzi się → wstaje → przeciąga się → siada → siedzi. Dzięki temu każdą animację można wywołać w dowolnym momencie. `setState` przełącza natychmiast, bez przejść (przeciąganie myszą, testy). Wagi losowania są w `pickNext`, czasy trwania w `setState`, prędkość chodu w `walkArt` (40 px sztuki/s × skala; musi pasować do paska: łapa cofa się o 6,7 px na klatkę × 6 fps). Testowe zmienne środowiskowe: `DEUS_STATE=peek` wymusza stan na starcie, a `DEUS_SPEED=12` przyspiesza czas.

**Animacje:** `assets/<nazwa>_a.png` (pasek klatek bez mrugania) i opcjonalnie `<nazwa>_b.png` (z mrugnięciem), opisane w `assets/anims.json`: `{"siedzi": {"w":..,"h":..,"frames":16,"fps":8,"blink":true}}`. Program przy każdym obiegu pętli losuje wariant b z prawdopodobieństwem 35%. Animacje jednorazowe mają `"once": true` (zatrzymują się na ostatniej klatce i ustawiają `p.animDone`) oraz opcjonalnie `"ms": [...]`, czyli czas każdej klatki. Klatki muszą mieć ten sam rozmiar w obrębie paska. Kotek jest rysowany od dołu, wyśrodkowany (wyjątek: `zagladanie`, wyrównany do prawej krawędzi). Płótno ma 100×110 px sztuki (stałe `CW`, `CH` w `pet.go`).

**Pipeline grafiki** (`zrodla/grafika/`, Python + Pillow + numpy + scipy):

1. `extract.py`: tnie arkusz 3×3 (`koncepty/koncept_4_arkusz_poz.png`) na 9 póz i usuwa szachownicę (jasne, szare piksele połączone z brzegiem).
2. `pixelize.py`: wspólna skala `SCALE = 96/465` (siedzący kot z arkusza ma 465 px → 96 px) i wspólna paleta 16 kolorów (13 z median-cut + 3 oliwkowe na książkę i liść), zapisana w `palette.npy`. **Nowe grafiki trzeba przeskalować tak, żeby kot miał ten sam rozmiar** co w arkuszu (porównać np. wysokość głowy), i zmapować na `palette.npy`.
3. `anim.py` (**nieużywany od 19.12**, wszystkie paski robi `zbuduj_paski.py`): robił z pojedynczej pozy 16 klatek. Konfiguracja `P` zawiera prostokąt ogona i jego falowanie, linię oddechu, prostokąty oczu do mrugania i łapkę do machania. Współrzędne są w pikselach pozy 96 px, przed paddingiem 3 px.

Przy klatkach z generatora (prawdziwy ruch) zamiast `anim.py` należy: wyrównać klatki do wspólnej linii podłogi i środka, zmapować na paletę, ułożyć w pasek i ewentualnie dołożyć falowanie ogona z `anim.py` na każdą klatkę.

**Metoda PixelLab (tak powstał chód):**

1. Wyciąć pozę z `koncepty/koncept_4_arkusz_poz.png` w pełnej jakości (nie z `pozy/`, tam jest tylko 80–96 px), usunąć szachownicę, zmniejszyć do płótna 256×256.
2. `animate_image_pixminimax`, 8 klatek, ten sam obrazek jako pierwsza i ostatnia klatka (pętla się domyka). Koszt: 1 generacja.
3. `zrodla/grafika/chod.py` (sam Pillow): skala, paleta, przywrócenie zieleni liścia (generator ją gubi), mruganie. Surowe klatki: `pixel-art/chod-pixellab/klatki/`.
4. Wszystkie animacje jednorazowe składa `python3 zrodla/grafika/zbuduj_paski.py` (tabela `ANIMS`: klatki, czasy, poza początkowa i końcowa; `LEAF`: położenie liścia, gdy generator zgubi zieleń). Skrypt podmienia skrajne klatki na dokładną pozę spoczynkową i wpisuje do `anims.json` pola `in`/`out` (przesunięcie pozy od środka paska), więc przejścia są identyczne co do piksela. Pozy z arkusza wycina `wytnij.py`. Wyjścia z póz to wejścia puszczone od tyłu (siadanie = wstawanie, budzenie = zasypianie itd.); wyjątkiem jest `wraca`, które ma własne klatki. Tabela `SCALE` wyrównuje wielkość kotka między pozami (na arkuszu siedzący jest większy). `usun_cien.py` usuwa cień spod łap z surowych klatek `odwraca`/`wraca`. Otwarte oczy w locie wkleja `fly_eyes`. Tabela `LOOPS` opisuje pętle spoczynkowe. Czyste pozy wyjściowe 256 px są w `pixel-art/bazy-256/` (wszystkie na wspólnej podłodze y=252); zaglądanie generowano razem ze ścianą od x=190, którą skrypt odcina.
5. Koszty: 8 klatek = 1 generacja, 16 klatek = 2.

Plan próbny PixelLab: 19.12.2026 zostało 6 z 40 generacji; bez dźwięków i muzyki. **Uwaga:** `anim.py` nadal umie wygenerować stary pasek `idzie`; nie nadpisywać nim nowego.

**Pozy (nazwy plików):** siedzi, spi, lewituje, lezy, czyta, zagladanie, macha, idzie, tylem.

## Środowisko budowania (ważne dla Claude'a)

- W środowisku Claude'a **nie ma dostępu do proxy.golang.org ani do pobierania Godota/plików binarnych z GitHuba**. Działa za to git clone publicznych repozytoriów z GitHuba i pip.
- Jest Go 1.24, a Ebitengine 2.10 wymaga 1.25, więc `zbuduj.sh` obniża dyrektywę `go` w zależnościach i łata jedno wywołanie `reflect.TypeAssert` w purego. **Zbudowanie nowego Go ze źródeł zostało zablokowane przez system uprawnień, więc nie próbować tego ponownie.** Uruchamianie pobranych narzędzi (np. `rsrc` do ikony exe) też zostało zablokowane, dlatego exe ma domyślną ikonę.
- `zbuduj.sh` działa też z oficjalnym Go 1.27.5 (sprawdzone na Mincie 19.12.2026, Go rozpakowane do folderu tymczasowego). Skrypt nadpisuje `go.mod`, dlatego budować w kopii.
- Uruchomienie: skopiuj `zrodla/program/` do środowiska i wykonaj `sh zbuduj.sh`. Wynik trafia do `build/`.
- Test na Linuxie: `Xvfb :99` + `DISPLAY=:99 LIBGL_ALWAYS_SOFTWARE=1 ./build/deus-x86_64`, zrzuty przez `import -display :99 -window root`, klikanie przez python-xlib (XTEST). Przezroczystości nie da się tam sprawdzić (brak kompozytora).
- Windowsa nie da się przetestować u Claude'a, więc testuje Julka.

## Pułapki, na które już trafiliśmy

- **Windows: nie wywoływać `GetWindowTextW` (ani niczego, co wysyła komunikaty) na własnym oknie z pętli gry.** Ebitengine ma osobny wątek UI i wątek gry, więc dochodzi do zakleszczenia i komunikatu „program nie odpowiada”. Własne okno rozpoznajemy po PID (`GetWindowThreadProcessId`).
- **Tempo** (`pace` w `config.json`, tabela `paces` w `pet.go`): mnoży czas odpoczynku (`rest`) i szansę na żywe zajęcia (`active`); długość samych animacji się nie zmienia. Poziom 3 to „pokaz”: wszystkie zajęcia po kolei z potasowanej listy (`nextShown`), między nimi 1,5–3 s siedzenia.
- **Sen: kotek celowo lekko lewituje** (decyzja z 20.12.2026), bo poza leży trochę wyżej niż linia chodu. Robi to kod (`case "sleep"` w `pet.go`), leżenie (`lie`) i paski bez zmian.
- **Zmiana animacji nie może przesuwać okna.** System przesuwa okno od razu, a nowy obrazek pojawia się klatkę później, więc kotek „skakał” na boki (do 20 px). `shiftArt` przesuwa teraz płótno wewnątrz okna (`slack`), okno ma po `MX` = 28 px sztuki zapasu z każdej strony, a `follow()` wyrównuje je podczas ruchu kotka.
- **Otwarcie menu też nie może zmieniać okna** (20.12.2026). Nowy rozmiar i położenie okna widać 1–4 klatki przed nowym obrazkiem, więc menu i kotek „skakały” w dół i w górę. Na Linuxie okno ma teraz zawsze miejsce na menu (`tall`, `windowSize` w `pet.go`), a kliknięcia nad kotkiem przechodzą do programów pod spodem (`input_linux.go`, rozszerzenie X11 SHAPE). Przy „Większy/Mniejszy” rozmiar musi się zmienić, więc kotek znika na ok. 0,15 s (`blank`). Bez kompozytora i na **Windowsie działa po staremu** (okno rośnie przy otwarciu menu); jeśli Julka zobaczy tam skok, trzeba to zrobić osobno. Na Hyprlandzie niesprawdzone. `menuMost` w `menu.go` to największa liczba pozycji w menu: zwiększyć przy dodawaniu nowych.
- **Kładzenie i zasypianie** (`kladzie`, `zasypia`): klatki pośrednie `(klatka, sy)` w `zbuduj_paski.py` to ta sama poza lekko przygnieciona w pionie. Skrajne klatki pasków trzymać krótko (60 ms), bo te same pozy widać też przed paskiem i po nim, co wyglądało jak zacięcie.
- Pliki na pendrivie (FAT32) tracą na Linuxie prawo wykonywania, dlatego jest `uruchom.sh` (uruchamiany przez `sh`), który kopiuje kotka do `~/.local/share/deus` i robi `chmod +x`.
- GPT dodaje do grafik szachownicę „przezroczystości”. Trzeba prosić o jednolite białe tło.

## Struktura folderu

```
Deus/
  KONTYNUACJA.md   ← ten plik
  PROMPTY.md       ← prompty do generatora + zasady
  README.md        ← opis projektu dla ludzi
  Deus-pendrive.zip
  pendrive/Deus/   ← Windows/Deus.exe, Linux/(deus-x86_64, deus-arm64, uruchom.sh), Hyprland/, INSTRUKCJA.txt
  koncepty/        ← koncepty 1–3 + arkusz 9 póz
  pixel-art/       ← pozy/, animacje/, proby-gpt/, podglądy v1–v4
  zrodla/program/  ← kod Go + assets + zbuduj.sh
  zrodla/grafika/  ← extract.py, pixelize.py, anim.py, palette.npy
  skrypty/         ← stare skrypty z etapu v3
```
