#!/bin/sh
# Test skryptu pendrive/Deus/Linux/uruchom.sh, bez prawdziwego kotka i bez ruszania prawdziwego HOME.
# Użycie:  sh uruchom_test.sh
SKRYPT="$(cd "$(dirname "$0")/../.." && pwd)/pendrive/Deus/Linux/uruchom.sh"
T="$(mktemp -d)"
trap 'kill $STARY $OBCY 2>/dev/null; rm -rf "$T"' EXIT
BLEDY=0
sprawdz() { # opis, polecenie...
  opis="$1"; shift
  if "$@"; then echo "ok    $opis"; else echo "BŁĄD  $opis"; BLEDY=$((BLEDY+1)); fi
}
dziala() { kill -0 "$1" 2>/dev/null; }
nie() { ! "$@"; }

mkdir -p "$T/Linux" "$T/home/.local/share/deus" "$T/inny"
cp "$SKRYPT" "$T/Linux/"
# „nowy kotek” tylko zapisuje, że wystartował
printf '#!/bin/sh\necho nowy > "%s/start"\n' "$T" > "$T/Linux/deus-x86_64"
cp "$T/Linux/deus-x86_64" "$T/Linux/deus-arm64"
KOTEK="$T/home/.local/share/deus/deus"

echo "Aktualizacja, gdy stary kotek działa:"
cp "$(command -v sleep)" "$KOTEK"; "$KOTEK" 60 & STARY=$!
cp "$(command -v sleep)" "$T/inny/deus"; "$T/inny/deus" 60 & OBCY=$!
sleep 0.3
HOME="$T/home" sh "$T/Linux/uruchom.sh" > "$T/wynik" 2>&1; KOD=$?
sleep 0.5
sprawdz "skrypt kończy się bez błędu" [ "$KOD" = 0 ]
sprawdz "plik jest podmieniony" cmp -s "$KOTEK" "$T/Linux/deus-x86_64"
sprawdz "stary kotek jest zamknięty" nie dziala "$STARY"
sprawdz "nowy kotek wystartował" [ -f "$T/start" ]
sprawdz "inny program o nazwie deus działa dalej" dziala "$OBCY"

echo "Gdy nie da się skopiować:"
rm "$T/Linux/deus-x86_64" "$T/Linux/deus-arm64"
HOME="$T/home" sh "$T/Linux/uruchom.sh" > "$T/wynik" 2>&1; KOD=$?
sprawdz "skrypt zgłasza błąd" [ "$KOD" != 0 ]
sprawdz "nie pisze, że zainstalował" nie grep -q zainstalowany "$T/wynik"
sprawdz "stary plik zostaje" [ -s "$KOTEK" ]
[ "$BLEDY" = 0 ]
