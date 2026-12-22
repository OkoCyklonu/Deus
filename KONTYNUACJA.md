# KONTYNUACJA: przeczytaj na początku nowej rozmowy

Ten plik jest dla Claude'a w nowym czacie. Julka może po prostu napisać: „przeczytaj KONTYNUACJA.md w folderze APP/Deus i działamy dalej”.

## Co to za projekt

**Deus** to prezent, który Julka robi dla bliskiej osoby: animowany dymny kot-duszek (pixel art), który mieszka w rogu ekranu. Dostarczany na pendrivie. Osoba obdarowana ma **Debiana na Macu mini** (najpewniej Intel), **Omarchy** (Arch + Hyprland) na laptopie, a Julka testuje na **Windowsie** i **Linux Mincie**.

Folder projektu u Julki: `C:\Users\julka\Desktop\APP\Deus` (Windows). Julka nie umie rysować; grafiki generuje w ChatGPT (testuje też PixelLab, Retro Diffusion, Ludo.ai). Rozmawiamy po polsku.

## Stan na 22.12.2026

- ✅ Program działa na **Windowsie i Mincie** (przetestowane przez Julkę).
- ✅ Naprawiony błąd zawieszania na Windowsie po kliknięciu (opis niżej, w „Pułapkach”).
- ⏳ Debian (Mac mini) i Omarchy: nie testowane na prawdziwych komputerach. Sprawdzone namiastki (20.12.2026), opis w „Sprawdzenie bez sprzętu”.
- ▶️ **Obecny etap: „dusza”** (etap 2 w „Planie następnego update'u”). Gotowe punkty 1–6 i 8, punkt 7 (odmowa pobudki) zawieszony, więc następny jest etap 3. Prezent jest na 6 marca.
- ⏳ **Do sprawdzenia na prawdziwym Windowsie** (od 22.12.2026 wersje były tylko budowane): czapka (`set DEUS_T1=1`), fajerwerki (`set DEUS_T2=1`; w gotowym programie `DEUS_HAT` i `DEUS_NEWYEAR` nazywają się inaczej, patrz `ukryj.py`), pergamin z wodą i klikanie w niego oraz tuż obok (`set DEUS_WATER=1`), noc (`set DEUS_NIGHT=1`), powitanie (`set DEUS_GREET=9`), powrót do ulubionego miejsca, odwracanie się w stronę nowego okna (`set DEUS_LOOK=1`), głaskanie kursorem po głowie (bez klikania), przepuszczanie kliknięć obok kotka, budzenie śpiącego kotka kliknięciem po minucie bez ruszania myszą (pętla wtedy zwalnia). Starsza lista jest w „Windows – pomiary i poprawki”.
- ℹ️ Animacje są gotowe (podgląd: `pixel-art/v7_wszystkie_nowe.gif`), optymalizacja też (Linux: siedzi ok. 2,5% rdzenia, śpi ok. 1,7%, pomiar z 22.12.2026; Windows 6–11%, pomiar z 20.12.2026, nowsza wersja tam niezmierzona).
- 📌 **Dokumentację uzupełniać przy każdej zmianie** (prośba Julki z 22.12.2026): ten plik, `README.md`, a w `INSTRUKCJA.txt` to, co widzi osoba obdarowana (bez niespodzianek).

## Najbliższe kroki

**Najpierw: „Plan następnego update'u” niżej** (następny jest etap 3). Lista poniżej to wcześniejszy etap.

1. Poprawki do gotowych animacji (generacje PixelLab: stan w punkcie 7; lista animacji jest zamknięta). Metoda: patrz „Metoda PixelLab”. Wspólna poza „stoi”: `pixel-art/stoi-pixellab/stoi_baza.png`. Wszystkie pozy mają już nowe animacje i płynne przejścia.
   Jeśli klatki przyjdą z innego generatora: wyciąć, zrobić pixel art w tej samej skali i palecie, ułożyć w pasek, dodać do programu, przebudować, podmienić pliki w `pendrive/Deus/`.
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
   Generacje PixelLab: zostało 5 z 40 (jedna próba dymu wyszła nieudana, nieużyta). Stan konta z 22.12.2026 (po głaskaniu): 1 z planu próbnego, 10 dziennych. Póki trwa plan próbny, każda generacja zmniejsza oba liczniki naraz; dziennych co noc przybywa 5 (najwyżej do 20). Julka przeznaczyła maks. 2 na prezent i 2 na dym.
8. ▶️ **Optymalizacja: część wspólna i Linux gotowe (20.12.2026), teraz Windows** (robi to Claude na komputerze z Windowsem; lista niżej, w „Optymalizacja”).
9. Przed wręczeniem: test na Debianie/Omarchy (reguły Hyprlanda w `pendrive/Deus/Hyprland/` zgodne z dokumentacją, ale nieuruchomione; składnia zależy od wersji Hyprlanda).

## Plan następnego update'u (ustalony z Julką 22.12.2026)

Cel: kotek ma sprawiać wrażenie, że ma „duszę”, a nie być interaktywnym programem. Zachowanie ma wynikać z tego, co dzieje się w środku i co kotek pamięta, a nie z samego losowania. Reaguje **czasem i po swojemu**, nie na wszystko. Prezent 6 marca to termin nieruszalny: etapy 0–2 mają być gotowe i sprawdzone wyraźnie przed nim, reszta to bonus. Niespodzianki (daty, czapka, sylwester, prezent) nie trafiają do `INSTRUKCJA.txt`.

**Etap 0: kalendarz (pilne)**
1. ✅ **Czapka świąteczna** 6.12 i 24–26.12 (`czapka.go`, 22.12.2026). Duża czerwona, wybrana przez Julkę; przy kichnięciu spada i wraca w dymie. Sprawdzona na Linuksie (Xvfb), na Windowsie jeszcze nie.
2. ✅ **Sylwester** (`fajerwerki.go`, 22.12.2026): od 23:55 do 0:10 fajerwerki nad kotkiem, który siedzi tyłem i je ogląda (decyzja Julki); o północy salwa, a kotek odwraca się i macha z serduszkiem. Jeśli kotek był wtedy wyłączony, przy pierwszym włączeniu 1 stycznia zaczyna od minuty fajerwerków, raz w roku (`new_year` w `config.json`). Podgląd: `pixel-art/probki/sylwester.gif`. Na Windowsie jeszcze niesprawdzone.

Poprawki z 22.12.2026: `uruchom.sh` podmienia kotka także wtedy, gdy stary działa (zamyka go i uruchamia nowego; wcześniej po cichu zostawała stara wersja); na Hyprlandzie okno zostaje wysokie, aż zgasną ostatnie iskry (`fireworks.visible`). Zmiana rozmiaru podczas spaceru nie wyprowadza już kotka za krawędź ekranu (`stopArt`, `edgeAhead`). Testy: `sh zrodla/program/uruchom_test.sh` (skrypt z pendrive'a) oraz `sh testy.sh` w kopii `zrodla/program` po `zbuduj.sh` (cały kotek przez dni zwykłe i święta; potrzebny Xvfb albo Xephyr). Sam mózg, bez ekranu, w ułamku sekundy: `sh testy.sh mozg`. Pliki na pendrivie zbudowane Go 1.27.5.

Poprawki przy okazji wody (22.12.2026): kliknięcia przyjmuje tylko kotek (razem z czapką) i pergamin, a nie cały pas okna (`clickable` w `pet.go`; na Hyprlandzie dalej całe okno, tak działa Hyprland). Zmiana rozmiaru w trakcie hamowania lub siadania nie wyprowadza kotka za krawędź (`stillGoes`). Kotek w czapce szarpnięty i puszczony w tej samej chwili nie zawisa już w powietrzu. Deseczki na ramce menu liczą położenie z wysokości menu (`plankTop`).

**Etap 1: fundament**

3. ✅ **Testy** i oddzielenie „mózgu” kotka od rysowania (22.12.2026). Decyzje są w `mozg.go` (typ `brain`): co robi, jak długo, w jakiej kolejności. Mózg nie zna okna, grafik ani myszy; ciało (`pet.go`) podaje mu upływ czasu (`tick`) i to, co jest dookoła (`around`). Losowość ma własną (`dice`), więc test może ją ustalić. Zachowanie bez zmian: przebieg ok. 166 h życia przy tej samej losowości był identyczny przed i po przebudowie. **Potrzeby z etapu 2 dodawać w `mozg.go`, a wszystko, co mózg ma wiedzieć o świecie (np. godzinę), w `around`.**

**Etap 2: dusza**

4. ✅ **System potrzeb + pory dnia** (`potrzeby.go`, 22.12.2026): senność, nuda, ciekawość i schludność (tabela niżej); **tęsknota dojdzie razem z powitaniem** (punkt 5). Potrzeby rosną z czasem (`grow`), maleją od czynności (`feel`), a `weights` zamienia je na szanse wyboru. Noc (`nightAt`): od 21:00, najgłębsza 23:00–6:00, koniec o 8:00; sen trwa wtedy do 3 razy dłużej. Zmierzone przy zwykłym tempie: w dzień kotek śpi ok. 16% czasu (przed zmianą ok. 28% o każdej porze), w środku nocy ok. 66%; obudzony w nocy zasypia po ok. pół minuty. Podgląd nocy: `DEUS_NIGHT=1`. Potrzeby nie są zapisywane na dysku, po starcie są losowe.
5. ✅ **Przywitanie po powrocie i sen podczas nieobecności** (`powitanie.go`, 22.12.2026). Po 30 min: ucho i machanie z serduszkiem; po 8 h: machanie z serduszkami, skok (albo motylek, gdy nie ma miejsca) i drugie machanie, a potem przez kilkanaście minut kotek chętniej macha sam (`lonely`). Gdy przez 5–15 min nikt nie rusza myszy ani klawiatury, kotek coraz bardziej śpi, a przypomnienie o wodzie czeka na powrót. Ostatni ruch (`seen` w `config.json`) zapisywany co 5 min, więc wita też po włączeniu komputera. Powitanie czeka do 10 min na koniec filmu lub zamknięcie menu; działa w każdym tempie, także w „pokazie”. **Skąd wiadomo, że ktoś jest** (`idleTime`; tylko czas od ostatniego ruchu, nigdy który klawisz): Windows `GetLastInputInfo`; X11 licznik `IDLETIME`; Hyprland pytany o kursor i aktywne okno (samego pisania w jednym oknie nie widać); inny Wayland: tylko powitanie po uruchomieniu. Podgląd: `DEUS_GREET=1` albo `DEUS_GREET=9` (godziny). Sprawdzone na X11; Hyprland tylko z udawanym gniazdem, Windows tylko się buduje.
6. ✅ **Ulubione miejsce na ekranie** (`miejsce.go`, 22.12.2026): kotek pamięta 12 ostatnich miejsc, w których postawiono go myszą (`places` w `config.json`), i lubi to, gdzie bywa stawiany najczęściej; nowsze liczą się mocniej. Wraca tam co drugim spacerem i zwykle przed snem, czasem przed leżeniem i czytaniem (`homeFirst`). Zmierzone: ok. połowa czasu i ponad 80% snu u siebie (bez tego 11–18% czasu). Liczy się tylko miejsce w poziomie. W „pokazie” wyłączone.
7. ⏸️ **Odmowa machnięciem ogona: zawieszona** (decyzja Julki z 22.12.2026). Podgląd rysowany kodem (`zrodla/grafika/probka_ogon.py`, `ogon_odmowa.gif`, `ogon_wersje.gif`) wyszedł średnio, **nie wstawiać do programu**. Wrócić tylko, jeśli na koniec zostanie generacja PixelLab na prawdziwe klatki; jeśli nie, pomysł przepada. Śpiący kotek po kliknięciu zawsze się budzi, jak dotąd.
8. ✅ **Przypominanie o piciu wody** (`woda.go`, 22.12.2026): co 52–68 min „puf”, zwinięty pergamin z pnączem (wybór Julki), po 1,35 s się rozwija, zwiędła roślinka dostaje kroplę i odżywa. Po 20 s zwija się i znika; kliknięcie zwija od razu, a kotek macha z serduszkiem. Pojawia się tylko, gdy kotek siedzi i nic innego się nie dzieje; czeka też, aż skończy się program na pełnym ekranie (Linux: `busyFullscreen`, na Waylandzie widać tylko okna XWayland). Podgląd: `DEUS_WATER=1` (po 3 s, potem często). Grafiki: `probka_roslinka.py zasoby`. Inne wzory pergaminu: `pixel-art/probki/roslinka_pergaminy.gif`. Sprawdzone na Linuksie, na Windowsie i Hyprlandzie jeszcze nie.

**Etap 3: reakcje na świat** (każdy system robi to inaczej)

| | Windows | Debian (X11) | Omarchy (Hyprland) |
|---|---|---|---|
| 9. polowanie na nieruchomą mysz, gdy jest na jego wysokości | tak | tak | tak (przez Hyprlanda) |
| 10. ✅ odwracanie się w stronę otwartego okna | tak (nieuruchomione) | tak; na Waylandzie tylko okna programów idących przez XWayland | tak (sprawdzone tylko na udawanym Hyprlandzie) |
| 11. ❌ podnoszenie ucha przy pisaniu | usunięte | usunięte | usunięte |

**Punkt 11 usunięty** (decyzja Julki z 22.12.2026, po wypróbowaniu): kotek nie reaguje na pisanie i nie pyta systemu o klawiaturę. Trzepie uchem sam z siebie, według potrzeb (`ear` w `potrzeby.go`: częściej, gdy jest ciekawski, rzadziej, gdy senny). **Nie dodawać z powrotem.**

**Punkt 10 jest w programie** (`okno.go`, 22.12.2026; pomysł Julki: siada tyłem, zwrócony w stronę okna albo środka ekranu). Przerywa siedzenie, leżenie, czytanie, spacer i unoszenie się; coś krótkiego najpierw kończy (najwyżej 15 s). Snu nie przerywa, chyba że w tempie „pokaz”. W 35–65% przypadków (im bardziej ciekawy, tym częściej), najwyżej raz na 10 min (Julka: „nie za często”), nie przy pergaminie z wodą. Pierwsza wersja reagowała tylko na siedząco i u Julki (tempo „pokaz”) przegapiała prawie wszystko; pilnuje tego `TestNoticesWindowsInItsOwnLife`. Okno prawie dokładnie nad kotkiem albo w nieznanym miejscu → patrzy w stronę środka ekranu. Przywrócenie okna z paska też się liczy. Nie reaguje na okienka z pytaniami ani kilka okien naraz (zmiana wirtualnego pulpitu). Obrót w stronę wymagającą odbicia zaczyna się od 3. klatki `odwraca` (`turnFrom`), bo pierwsze dwie dałyby lustrzany przeskok. Lista okien co 0,7 s: X11 `_NET_CLIENT_LIST`, Windows `EnumWindows`, Hyprland `j/clients`. Podgląd: `DEUS_LOOK=1` (za każdym razem).

Punkt 9 to założenie, jeszcze niesprawdzone w praktyce.

**Etap 4: nowe rysunki**

12. ✅ **Głaskanie kursorem jest w programie** (`glaskanie.go`, 22.12.2026; pomysł Julki: jeździ się kursorem po głowie, a kotek się nadstawia). Bez klikania. Oczy w łuki, uszy na boki, broda w górę, potem klatkę wybiera położenie kursora (6 położeń głowy w lewo, 9 w prawo), więc głowa idzie za ręką. Po zabraniu ręki 0,8 s zachwytu i powrót. Serduszko co 9 s. Szczegóły:
    - Liczy się dopiero ruch po głowie dłuższy niż 0,15 s (szybki przelot nie działa); raz złapana ręka ma większą strefę. Kursor nieruchomy przez 6 s to już nie ręka (`petStill`), żeby kotek nie był głaskany bez końca.
    - Leżący, czytający, siedzący tyłem i chodzący kotek po ok. 0,6 s głaskania najpierw siada. Śpiącego nie budzi. Klik w trakcie: szybko otwiera oczy i macha.
    - Czapka na czas głaskania znika w dymie i potem wraca (`pet` celowo nie jest w `hatFits`). Przy pergaminie z wodą głaskanie działa.
    - Grafiki: `probka_glaskania.py zasoby`, surowe klatki w `pixel-art/glaszcze-pixellab/` (4 generacje). Położenia pośrednie robi `lean()` (pochyla sąsiednią klatkę), liść wkleja `buckle()` z siedzącego kotka (generator robił go za każdym razem inaczej), kreski oczu i pyszczka przenosi `face()`, ogon jest osobną warstwą i faluje jak przy siedzeniu.
    - Podgląd w przeglądarce: `pixel-art/probki/glaskanie.html`, film: `glaskanie.gif`. Zachowanie jest zapisane w trzech miejscach (`Cat`, stronka, `glaskanie.go`), zmieniać razem.
    - „Pogłaszcz” w menu działa jak dotąd (macha łapką z serduszkiem).
13. **Kłębek wyciągany z menu** i zabawa nim (bieganie i skok już są).

**System potrzeb.** Każda potrzeba to ukryta liczba 0–1, zmienia się powoli (minuty). Najsilniejsza wybiera rodzaj czynności, zostaje odrobina losowości. Liczb nigdy nie pokazujemy, nastrój wynika z nich.

| Potrzeba | Rośnie | Maleje | Prowadzi do |
|---|---|---|---|
| Senność | z czasem, szybciej wieczorem i w nocy, po bieganiu | sen, drzemka | ziewanie → drzemka → sen; kliknięcie budzi tylko na chwilę |
| Nuda | gdy długo siedzi i nic się nie dzieje | spacer, polowanie, motylek, czytanie | chodzenie, lewitowanie, polowanie na kursor, zaczepianie |
| Tęsknota (`lonely`) | ustawiana po powrocie według długości nieobecności, także przy wyłączonym komputerze | kliknięcie, machanie, obecność właściciela | powitanie i chętniejsze machanie przez kilkanaście minut |
| Ciekawość | powoli, zawsze | czytanie, motylek, liść | książka, nadstawianie ucha, patrzenie na nowe okno |
| Schludność | po śnie, przeciąganiu myszą, kichnięciu | mycie | mycie |

**Zaufanie pomijamy** (decyzja Julki).

**Ustalenia do etapu 2 (22.12.2026, zaakceptowane):**
- Senność rośnie od 21:00, najmocniej 23:00–6:00.
- „Tempo” z menu zostaje i przyspiesza lub spowalnia potrzeby; „pokaz” je pomija.
- Ulubione miejsce wybiera kotek na podstawie tego, gdzie najczęściej się go stawia.
- Odmowa pobudki (zawieszona): ok. 1 na 4 kliknięcia; drugie kliknięcie z rzędu zawsze budzi.
- Powitanie: po 30 min nieobecności krótkie, po 8 h wylewne.
- Przypomnienie o wodzie: mniej więcej co godzinę (z małą losowością), domyślnie włączone, wyłącznik w menu.

**Przebudowa silnika pod DirectX: nie teraz.** Pomogłaby tylko na Windowsie, a osoba obdarowana ma Debiana i Omarchy.

**Luźne pomysły na później, bez decyzji:** zerkanie w stronę kursora (nowe klatki głowy), dym zdradzający nastrój, książka, która ma koniec i po niej następna, rzadkie niespodzianki raz na tydzień lub miesiąc, własne notatki na godzinę, ustawienia w menu (cisza nocna), ciche dźwięki z wyłącznikiem, automatyczne budowanie na GitHubie (Actions), chodzenie po krawędziach okien i między monitorami.

## Jak to jest zbudowane

**Program:** Go + Ebitengine v2.10.7, kod w `zrodla/program/`:

| Plik | Co robi |
|---|---|
| `main.go` | start, jedna kopia naraz (port 127.0.0.1:47391), opcje okna (przezroczyste, bez ramki, zawsze na wierzchu, bez paska zadań, klasa X11 „Deus”) |
| `mozg.go` | „mózg”: wybór zajęć, czasy trwania, tempo, kolejka i przejścia między pozami. Testy: `mozg_test.go` |
| `miejsce.go` | ulubione miejsce na ekranie. Testy: `miejsce_test.go` |
| `okno.go`, `okno_linux.go`, `okno_windows.go` | odwracanie się w stronę nowo otwartego okna. Testy: `okno_test.go`, `okno_linux_test.go` |
| `powitanie.go` | czy ktoś jest przy komputerze, powitanie po powrocie. Testy: `powitanie_test.go` |
| `idle_linux.go` | czas od ostatniego ruchu myszy lub klawiatury (X11, Hyprland) |
| `potrzeby.go` | ukryte potrzeby i pory dnia: co kotek ma ochotę robić. Testy: `potrzeby_test.go` |
| `pet.go` | ciało: odgrywanie stanów, ruch, okno, rysowanie, przeciąganie, cząsteczki („z”, serduszko) |
| `motyl.go` | losowy kolor skrzydeł przy każdym motylu (`newMoth`): odcień inny niż poprzednio, nigdy czarny, tułów bez zmian. Przykłady: `pixel-art/probki/kolory_motyla.png` |
| `lisc.go` | liść przyniesiony w pyszczku: trzyma się głowy, spada jak piórko, znika w dymie (stan `drop`); kliknięty kotek wypuszcza go od razu po zatrzymaniu |
| `prezent.go` | urodzinowy prezent: pudełko, wyskakujący kotek, motylki, napis, rysunkowy „puf”. Na Hyprlandzie i bez kompozytora okno jest wtedy wyższe o `giftRoom` |
| `czapka.go` | czapka świąteczna **6.12 i 24–26.12** (podgląd w dowolny dzień: `DEUS_HAT=1`). Tylko przy siedzeniu, machaniu, ziewaniu, myciu, trzepnięciu uchem, motylku i kichaniu (`hatFits`); przed każdą inną czynnością znika w dymie (`hatWaits` wstrzymuje `next`), także przed czytaniem. Kichnięcie ją zdmuchuje, ląduje przed kotkiem i wraca. Stożek rysowany za kotkiem, futerko przed nim. Położenie głowy w każdej klatce, rysunek i dym: `probka_czapka.py zasoby`; **nowa siedząca animacja musi dostać tam swoje położenia** (`anchors`). W `INSTRUKCJA.txt` celowo nic, to niespodzianka |
| `fajerwerki.go` | sylwester: stan `watch` (paski „tylem”, przejścia jak dla `back`), rakiety i iskry liczone w kodzie, tempo w `pace`. Pokaz ma być w oddali, przed oczami kotka: rakiety wylatują zza jego pleców (`fireHorizon`) i rozkładają się wokół głowy, dalsze są mniejsze i niżej (`launch`). Testy: `DEUS_NEWYEAR=1` = minuta od razu, `DEUS_NOW="2026-12-31 23:59:30"` ustawia zegar dla wszystkich okazji (także czapki i prezentu) i nic wtedy nie zapisuje |
| `woda.go` | przypomnienie o wodzie: pergamin z roślinką obok kotka, własny zegar, dym jak przy czapce. Testy: `woda_test.go` |
| `ukryj.py` | wywołuje go `zbuduj.sh`: w wersji dla ludzi niespodzianki mają neutralne nazwy (pliki, funkcje, obrazki jako `s*.bin`), żeby nie zdradził ich ktoś, kto zajrzy do programu z pomocą AI. **Nowa niespodzianka = nowe wpisy na listach w tym pliku.** Zmienne do testów nazywają się tam `DEUS_T1` (= `DEUS_HAT`), `DEUS_T2` (= `DEUS_NEWYEAR`), `DEUS_T3` (= `DEUS_NOW`), a prezent `DEUS_STATE=s1`. `JAWNIE=1 sh zbuduj.sh` buduje ze zwykłymi nazwami. Budując w kopii, zachować układ `zrodla/program` i `pendrive/Deus`, bo stamtąd bierze liścik |
| `pendrive/Deus/Linux/.dla_ai.txt` | liścik Julki do AI, plik ukryty (kropka na początku), żeby człowiek nie wziął go za drugą instrukcję; przy kopiowaniu na pendrive brać cały folder `Deus`, nie zaznaczone pliki. Zawiera prośbę, żeby nie zdradzało niespodzianek; bez polskich znaków jest też w środku programu. Obiecuje, że kotek nie przegląda dysku, nie podgląda, co się pisze, i niczego nie wysyła: **pilnować, żeby to zawsze była prawda** |
| `obraz.go` | oszczędzanie: rysowanie tylko przy zmianach, rytm pętli, zwalnianie we śnie (patrz „Optymalizacja”). Testy: `oszczedzanie_test.go` |
| `latki_x11.py` | łatka na silnik, wywołuje ją `zbuduj.sh`: mniej pytań do serwera X (patrz „Optymalizacja”, druga tura) |
| `aureola.go` | pierścień run nad czytającym kotkiem, rysowany w dwóch warstwach (za i przed kotkiem) |
| `deseczki.go` | deseczki z runami na ramce menu i ich świecenie |
| `glaskanie.go` | głaskanie kursorem: rozpoznanie ręki, ruch głowy, osobny ogon (`glaszcze_a.png`, `glaszcze_ogon.png`, `glaszcze.json`) |
| `menu.go` | menu pod prawym klikiem: ramka z PixelLab (`menu_gora/srodek/dol.png`, środek powtarzany), ikonki `ico_*.png`, napisy `lbl_*.png`, animowany dym. Grafiki robi `zrodla/grafika/menu_i_ikony.py`, także `ikona_windows_amd64.syso` (ikona w `Deus.exe`, `go build` dołącza ją sam). W `anims.json`: `fly` = tor motyla, `puff` = skąd leci obłoczek, `move` = przesunięcie w trakcie skoku |
| `assets.go` | wczytywanie animacji z `assets/` (wbudowane w plik exe przez `embed`) |
| `input_linux.go` | która część okna przyjmuje kliknięcia (Linux) |
| `clicks_linux.go` | kliknięcia na całym ekranie, gdy menu jest otwarte (XInput2); klik poza menu je zamyka. Na Windowsie to samo robi `GetAsyncKeyState` w `platform_windows.go` |
| `config.go` | `config.json`: skala, wysokość „podłogi”, pozycja x, tempo, ostatni sylwester, ostatni ruch użytkownika, ulubione miejsca, wyłącznik wody |
| `platform_windows.go` | obszar roboczy (bez paska zadań), autostart (rejestr + kopia do %LOCALAPPDATA%\Deus), wykrywanie pełnego ekranu innej aplikacji |
| `platform_linux.go` | `_NET_WORKAREA` przez purego/libX11, autostart (`~/.config/autostart/deus.desktop` + kopia do `~/.local/share/deus/deus`) |
| `zbuduj.sh` | **odtwarza całe środowisko i buduje 3 pliki** (sprawdzone 19.12) |

**Stany kotka** (`setState` w `pet.go`, `choose` w `mozg.go`): `sit`, `lie`, `read`, `back`, `sleep`, `walk`, `float`, `peek` (wieloetapowy: idzie do prawej krawędzi, chowa się, zagląda, wraca), `wave` (po kliknięciu), `stretch`, `yawn`, `wash`, `drag` oraz przejścia (`wayIn`/`wayOut`): `standup`/`sitdown`, `doze`/`wake`, `liedown`/`getup`, `takebook`/`putbook`, `turnaway`/`turnback`, `liftoff`/`land` i `stop`.

**Postawy:** siedzenie jest węzłem, a każda inna postawa (stoi, śpi, leży, czyta, tyłem, w powietrzu) ma z niego wejście i wyjście (`posture`). `p.do("stan", ...)` ustawia kolejkę i sam dokłada przejścia, np. ze snu `p.do("stretch", "sit")` daje: budzi się → wstaje → przeciąga się → siada → siedzi. Dzięki temu każdą animację można wywołać w dowolnym momencie. `setState` przełącza natychmiast, bez przejść (przeciąganie myszą, testy). Wagi losowania są w `choose`, czasy trwania w `begin` (oba w `mozg.go`), prędkość chodu w `walkArt` (40 px sztuki/s × skala; musi pasować do paska: łapa cofa się o 6,7 px na klatkę × 6 fps). Testowe zmienne środowiskowe: `DEUS_STATE=peek` wymusza stan na starcie, a `DEUS_SPEED=12` przyspiesza czas.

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
- Prawdziwego Windowsa Claude na Linuksie nie ma, więc testuje Julka. `Deus.exe` uruchamia się jednak w Wine 9 (patrz „Sprawdzenie bez sprzętu”).

## Optymalizacja

Pomiar na Mincie (Intel HD 5500, 100% = jeden rdzeń), kotek siedzi, stara → nowa wersja: kotek 36% → 4%, Xorg 33% → 7%, Cinnamon 24% → 7% (w tym ok. 10% łącznie to sam pulpit bez kotka), pamięć 137 → 100 MB (z tego ok. 55 MB to sterownik graficzny). Najdroższe jest czytanie z aureolą: 39% → 9%.

Co zrobiono:
- `obraz.go`: rysowanie tworzy listę (`layer`, `picture`), a na ekran trafia ona tylko wtedy, gdy różni się od poprzedniej. **Kto zmienia obrazek tworzony w locie (`WritePixels`, rysowanie na pomocniczym `ebiten.Image`), musi zwiększyć `repainted`**, inaczej zmiana się nie pokaże.
- `pacer` (wołany w `Layout`): pętla działa 30 razy na sekundę zamiast z każdym odświeżeniem ekranu; przy otwartym menu i wciśniętej myszy bez czekania.
- `usable()` pyta system o obszar pulpitu raz na sekundę; na Linuksie jedno stałe połączenie z X (wcześniej otwierane kilka razy na krok, to było 40% pracy).
- `singleThread` (tylko Linux), `maxSkipCount` 4 → 2 (potem → 1, patrz Windows niżej) w silniku (`zbuduj.sh`), pomijanie pustych miejsc w aureoli, lżejsze maski kliknięć, `debug.FreeOSMemory` po starcie.

### Druga tura (22.12.2026, Mint, Intel HD 5500)

Po dołożeniu „duszy”, wody, czapki i sylwestra sprawdzone wszystko od nowa. Nowe funkcje nic nie zepsuły; zysk dało to, co silnik robi w każdej klatce. Procent jednego rdzenia, stara (`2ac3baf`) → nowa wersja, pomiary jeden po drugim (sam pulpit bez kotka: Xorg ok. 4,5, Cinnamon ok. 6):

| | kotek | Xorg | budzenia procesora na sekundę |
|---|---|---|---|
| siedzi | 4,8 → 2,5 | 7,8 → 4,8 | 426 → 226 |
| śpi, nikogo nie ma | 5,8 → 1,7 | 10,7 → 6,0 | 434 → 88 |
| czyta | 7,7 → 4,8 | 8,2 → 5,8 | 445 → 239 |

Pamięć bez zmian (105 MB, z tego większość to sterownik graficzny).

- **`latki_x11.py` (tylko Linux):** silnik w każdej klatce ok. 8 razy pytał serwer X o rozmiar okna, widoczność, fokus, minimalizację, Caps Lock i kursor. Teraz pamięta odpowiedzi, aż przyjdzie jakieś zdarzenie, najwyżej 0,5 s (kursor 0,1 s).
- **Sen:** rysowany najwyżej 10 razy na sekundę zamiast ok. 23 (`dozes`, `slowTicks`), na każdym systemie. Gdy od minuty nikt nie rusza myszy ani klawiatury, zwalnia też cała pętla (`loopStep`); silnik nadrabia kroki, więc czas płynie normalnie. `slowTicks` najwyżej 5, bo tyle kroków naraz nadrabia silnik.
- **Aureola:** rozmycie 2–2,5 raza szybsze, obraz identyczny co do bajta. Fajerwerki i dym używają jednego bufora (`scratch`) zamiast tworzyć nowy w każdej klatce.
- **Powitanie czekające na koniec filmu** pytało o pełny ekran 30 razy na sekundę przez 10 minut, za każdym razem zatrzymując na chwilę serwer X. Teraz raz na sekundę.
- **Nowe okna:** przez 10 min po odwróceniu się kotek w ogóle nie pyta systemu o listę okien.
- **`config.json`** jest zapisywany obok i podmieniany, więc nagłe wyłączenie komputera go nie uszkodzi (zapis jest co 5 min).
- **`zbuduj.sh`** podaje moduły ścieżkami względnymi, bo Go zapisuje je w gotowym programie (wcześniej zostawała tam ścieżka folderu, w którym budowano).

**Sprawdzone i odrzucone, nie próbować ponownie:** `nanosleep` zamiast `time.Sleep` w `pacer` (budzeń 4 razy więcej, bo Go pilnuje wtedy wątku); zapamiętywanie listy okien X11 (sprawdzenie to tylko 0,19 ms, a kotek przegapiał okna przywracane z paska).

**Jak sprawdzone:** wszystkie testy; stara i nowa wersja obok siebie pod metacity w Xephyr (klik, bardzo szybki klik, budzenie, menu, klik obok, Esc, przeciąganie, nowe okno, okno z paska, zmiana rozmiaru); małe okno jak na Hyprlandzie i bez kompozytora. Windows, ARM i prawdziwy Hyprland: tylko zbudowane i `go vet`, **nieuruchomione**.

### Windows – pomiary i poprawki (20.12.2026, komputer Julki „oko”, AMD Radeon, sterownik 31.0.21925)

Wersja `642e2dd` na Windowsie **nie** zyskała tyle co na Linuksie: 34–40% rdzenia, tyle co stara `78b8771` (37–49%). Przyczyna (sprawdzona pustym okienkiem Ebitengine, `test/Mini`): przezroczyste okno idzie na Windowsie przez OpenGL (DirectX nie umie przezroczystości), a sterownik AMD:
- spala ok. 12 ms procesora na każdym `glFlush`, który silnik woła na końcu **każdej** klatki, także pustej (puste przezroczyste okno: 37% → 2% bez tego wywołania; nieprzezroczyste na DirectX: 2%);
- spala kilka ms na każdym `DwmFlush`, którym GLFW czeka na odświeżenie ekranu przy każdym pokazaniu klatki.

Co zrobiono:
- `zbuduj.sh` łata silnik: pusta klatka bez pokazywania nie wywołuje sterownika (`SkipsEmptyEndFrame` w OpenGL); `maxSkipCount` 2 → 1 (klatka po zmianie pokazywana raz zamiast dwa razy; działa też na Linuksie).
- `vsync = false` tylko na Windowsie (`platform_windows.go`): bez `DwmFlush`. Tempo trzyma `pacer` (30 kl./s), a przy otwartym menu lub wciśniętej myszy `waitStep(1/60 s)` (inaczej pętla biegłaby bez hamulca). Linux zostaje z vsync.
- `singleThread = true` na Windowsie nic nie daje (34% z, 35% bez) – zostaje `false`.

Wynik (te same warunki, jeden po drugim, % jednego rdzenia): siedzi 17,8 → 6,1; śpi 19,2 → 9,2; czyta 18,6 → 10,8; chodzi 19,6 → 8,1. Pamięć bez zmian (~150 MB prywatnej). GPU poniżej 1%. Uwaga: ten sam `642e2dd` wcześniej tego dnia mierzył 34–40% (komputer pracował wtedy pod innym obciążeniem / zasilaniem), więc porównywać tylko pomiary z jednej serii.

Menu bez skoku – sprawdzone nagraniem ekranu (wersja testowa sama otwierała i zamykała menu): w dużym oknie menu pojawia się i znika w jednej klatce, kotek stoi w miejscu i nie znika. W starym małym oknie (`DEUS_SMALL=1`) kotek znika na 1–2 klatki przy każdym otwarciu i zamknięciu. **Nie sprawdzone** (Claude nie mógł sterować myszą nad oknem kotka): klik poza menu, klikanie w programy tuż nad kotkiem, przeciąganie, miganie przy wjeżdżaniu myszą na kotka, blokada ekranu/uśpienie/zmiana rozdzielczości, prezent, liść, motyl – do przejścia ręcznie.

Test długi (21.12.2026): kotek chodził 8,5 h bez przerwy – średnio 8,8% rdzenia, pamięć stała (ok. 190 MB prywatnej, 76 MB w RAM), uchwyty i wątki stałe, brak błędów w dzienniku Windowsa.

Drobne poprawki (21.12.2026, wspólny kod, więc na wszystkich systemach): serduszko po kliknięciu pojawia się dopiero, gdy kotek zaczyna machać (`heartDue` w `pet.go`), także gdy wcześniej musi wstać, przestać czytać itp.; runy na deseczkach przy „Poczytaj” zapalają się nieco wolniej (`readStep` 0,04 → 0,06, `readRise` 0,12 → 0,2 w `deseczki.go`).

Test działania (22/23.12.2026, wersja `254d1ad`, uruchomiona z pendrive'a): 113 minut, średnio 9,7% rdzenia od startu, 2,8–14% w pomiarze co 5 s, pamięć stała (198 MB prywatnej, 84 MB w RAM), uchwyty i wątki stałe, brak błędów w dzienniku Windowsa. **Znalezione:** pliku na pendrivie nie dało się już odczytać (najpewniej wyjęty), a Windows doczytuje program z dysku w trakcie pracy, więc kotek mógł się w każdej chwili wysypać. Poprawka: `nosnik.py` (wywołuje go `zbuduj.sh`) ustawia w `Deus.exe` flagi, które każą najpierw wczytać całość z nośnika wymiennego. „Start z systemem” włączony bez pendrive'a korzysta z kopii, która już jest na komputerze. **Do sprawdzenia na Windowsie:** uruchomić nową wersję z pendrive'a, wyjąć go i zostawić kotka na dłużej.

**Zadanie dla Claude'a na Windowsie** (punkty 1, 2 i 5 – część „otwieranie i zamykanie” – zrobione wyżej; nie zmieniać wyglądu ani zachowań; część wspólną ruszać tylko, gdy to konieczne, bo była sprawdzana na Linuksie):
1. Zmierzyć w Menedżerze zadań → „Szczegóły” procesor, pamięć i GPU `Deus.exe` oraz `dwm.exe`: wersja z commita `78b8771` i obecna, gdy kotek siedzi, śpi, czyta i chodzi (`set DEUS_STATE=sit` / `sleep` / `read` / `walk`).
2. Sprawdzić `singleThread = true` w `platform_windows.go`. Przejść wtedy klikanie, menu, przeciąganie, klik poza menu i wykrywanie pełnego ekranu: program już raz zawieszał się na Windowsie (patrz „Pułapki”). Zostawić tylko, jeśli jest zysk i nic się nie zawiesza.
3. Obejrzeć, czy rysowanie tylko przy zmianach nie miga i czy obraz wraca po zablokowaniu ekranu, uśpieniu, zmianie rozdzielczości i powiększeniu kotka.
4. Obejrzeć prezent (`set DEUS_STATE=present`), liść i motylka (tempo „pokaz”).
5. **Menu bez skoku (nowe, sprawdzone tylko w Wine).** Okno ma teraz na Windowsie zawsze miejsce na menu, a gdy mysz nie jest nad kotkiem, całe okno przepuszcza kliknięcia (`setInputArea` w `platform_windows.go`). Sprawdzić: otwieranie i zamykanie menu bez skoku; klik poza menu je zamyka; klikanie w programy tuż nad kotkiem; szybkie najechanie i klik; przeciąganie; czy tło zostaje przezroczyste i nic nie miga, gdy mysz wjeżdża na kotka i zjeżdża. `set DEUS_SMALL=1` włącza stare małe okno do porównania.

### Sprawdzenie bez sprzętu (20.12.2026)

- **Debian:** kotek pod mutterem 46 (menedżer okien GNOME) na Waylandzie z Xwayland: przezroczystość, pozycja, klik, menu bez skoku i przeciąganie działają. To nie był cały Debian ani Mac mini. Po kliknięciu w pusty pulpit menu może się tam nie zamknąć (Wayland nie mówi o cudzych kliknięciach); zamyka je klik w kotka, Esc albo przejście do innego okna.
- **Omarchy/Hyprland:** tylko z dokumentacji i źródeł Hyprlanda 0.57.2 oraz Omarchy 4. Hyprland pomija kształt klikalnego obszaru okna, więc duże okno blokowałoby programy nad kotkiem. Dlatego `onHyprland()` zostawia tam małe okno, a kotek znika na ok. 0,1 s przy otwieraniu i zamykaniu menu (`blinkOnResize`), żeby nie skakał. Omarchy 4 ma konfigurację w Lua i nie czyta starych plików `.conf`.
- **Windows:** `Deus.exe` w Wine 9: stare okno pokazuje pierwszą klatkę menu przesuniętą i uciętą, nowe nie. Wine nie przekazuje kliknięć poza oknami, więc zamykania klikiem obok nie dało się tam sprawdzić.

## Pułapki, na które już trafiliśmy

- **Windows: nie wywoływać `GetWindowTextW` (ani niczego, co wysyła komunikaty) na własnym oknie z pętli gry.** Ebitengine ma osobny wątek UI i wątek gry, więc dochodzi do zakleszczenia i komunikatu „program nie odpowiada”. Własne okno rozpoznajemy po PID (`GetWindowThreadProcessId`).
- **Tempo** (`pace` w `config.json`, tabela `paces` w `mozg.go`): mnoży czas odpoczynku (`rest`) i szansę na żywe zajęcia (`active`); długość samych animacji się nie zmienia. Poziom 3 to „pokaz”: wszystkie zajęcia po kolei z potasowanej listy (`nextShown`), między nimi 1,5–3 s siedzenia.
- **Sen: kotek celowo lekko lewituje** (decyzja z 20.12.2026), bo poza leży trochę wyżej niż linia chodu. Robi to kod (`case "sleep"` w `pet.go`), leżenie (`lie`) i paski bez zmian.
- **Zmiana animacji nie może przesuwać okna.** System przesuwa okno od razu, a nowy obrazek pojawia się klatkę później, więc kotek „skakał” na boki (do 20 px). `shiftArt` przesuwa teraz płótno wewnątrz okna (`slack`), okno ma po `MX` = 28 px sztuki zapasu z każdej strony, a `follow()` wyrównuje je podczas ruchu kotka.
- **Otwarcie menu też nie może zmieniać okna** (20.12.2026). Nowy rozmiar i położenie okna widać 1–4 klatki przed nowym obrazkiem, więc menu i kotek „skakały” w dół i w górę. Okno ma teraz zawsze miejsce na menu (`tall`, `windowSize` w `pet.go`), a kliknięcia nad kotkiem przechodzą do programów pod spodem (`input_linux.go`, rozszerzenie X11 SHAPE; na Windowsie `platform_windows.go`). Przy „Większy/Mniejszy” rozmiar musi się zmienić, więc kotek znika na ok. 0,15 s (`blank`). Bez kompozytora okno rośnie po staremu, a na Hyprlandzie też rośnie, ale z krótkim zniknięciem kotka. `menuMost` w `menu.go` to największa liczba pozycji w menu: zwiększyć przy dodawaniu nowych.
- **Kładzenie i zasypianie** (`kladzie`, `zasypia`): klatki pośrednie `(klatka, sy)` w `zbuduj_paski.py` to ta sama poza lekko przygnieciona w pionie. Skrajne klatki pasków trzymać krótko (60 ms), bo te same pozy widać też przed paskiem i po nim, co wyglądało jak zacięcie.
- Pliki na pendrivie (FAT32) tracą na Linuxie prawo wykonywania, dlatego jest `uruchom.sh` (uruchamiany przez `sh`), który kopiuje kotka do `~/.local/share/deus` i robi `chmod +x`.
- GPT dodaje do grafik szachownicę „przezroczystości”. Trzeba prosić o jednolite białe tło.

## Struktura folderu

```
Deus/
  KONTYNUACJA.md   ← ten plik
  PROMPTY.md       ← prompty do generatora + zasady
  README.md        ← opis projektu dla ludzi
  pendrive/Deus/   ← Windows/Deus.exe, Linux/(deus-x86_64, deus-arm64, uruchom.sh), Hyprland/, INSTRUKCJA.txt
  koncepty/        ← koncepty 1–3 + arkusz 9 póz
  pixel-art/       ← pozy/, animacje/, proby-gpt/, podglądy v1–v4
  zrodla/program/  ← kod Go + assets + zbuduj.sh
  zrodla/grafika/  ← extract.py, pixelize.py, anim.py, palette.npy
  skrypty/         ← stare skrypty z etapu v3
```
