#!/bin/sh
# Deus – uruchamianie na Linuxie.
# Użycie: otwórz terminal w tym folderze i wpisz:  sh uruchom.sh
# Skrypt sam wybiera wersję (Intel/AMD albo ARM), kopiuje kotka
# do ~/.local/share/deus i go uruchamia (z pendrive'a nie zawsze się da,
# bo pendrive często nie pozwala uruchamiać programów).

DIR="$(cd "$(dirname "$0")" && pwd)"
case "$(uname -m)" in
  x86_64|amd64) BIN="deus-x86_64" ;;
  aarch64|arm64) BIN="deus-arm64" ;;
  *) echo "Nieznany procesor: $(uname -m)"; exit 1 ;;
esac

DEST="$HOME/.local/share/deus"

# Działającego programu nie da się nadpisać, więc nowy plik powstaje obok i zastępuje stary.
if ! { mkdir -p "$DEST" && cp "$DIR/$BIN" "$DEST/deus.new" && chmod +x "$DEST/deus.new"; }; then
  rm -f "$DEST/deus.new"
  echo "Nie udało się skopiować kotka do $DEST"
  exit 1
fi

# Kotek może być tylko jeden: poprzedni z tego folderu musi się zamknąć, zanim ruszy nowy.
STARE=""
for p in /proc/[0-9]*; do
  case "$(readlink "$p/exe" 2>/dev/null)" in
    "$DEST/deus"|"$DEST/deus (deleted)") STARE="$STARE ${p#/proc/}" ;;
  esac
done
if ! mv -f "$DEST/deus.new" "$DEST/deus"; then
  rm -f "$DEST/deus.new"
  echo "Nie udało się zainstalować kotka w $DEST"
  exit 1
fi
if [ -n "$STARE" ]; then
  echo "Zamykam poprzedniego kotka…"
  kill $STARE 2>/dev/null
  for i in 1 2 3 4 5 6 7 8 9 10; do
    kill -0 $STARE 2>/dev/null || break
    sleep 0.2
  done
fi

echo "Kotek zainstalowany w $DEST/deus"
echo "Uruchamiam…  (żeby zamknąć: prawy klik na kotku -> Zamknij)"
setsid "$DEST/deus" >/dev/null 2>&1 &
