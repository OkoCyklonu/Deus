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
mkdir -p "$DEST"
cp "$DIR/$BIN" "$DEST/deus"
chmod +x "$DEST/deus"

echo "Kotek zainstalowany w $DEST/deus"
echo "Uruchamiam…  (żeby zamknąć: prawy klik na kotku -> Zamknij)"
setsid "$DEST/deus" >/dev/null 2>&1 &
