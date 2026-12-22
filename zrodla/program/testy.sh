#!/bin/sh
# Wszystkie testy. Uruchamiać w kopii folderu zrodla/program, po „sh zbuduj.sh” (potrzebuje _deps).
# Użycie:  sh testy.sh            (testy mózgu bez ekranu: sh testy.sh mozg)
# Prawdziwe ustawienia kotka i prawdziwy ekran zostają nietknięte.
cd "$(dirname "$0")" || exit 1
[ -d _deps ] || { echo "Najpierw: sh zbuduj.sh"; exit 1; }
export GOFLAGS=-mod=mod GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local CGO_ENABLED=0
T="$(mktemp -d)"
trap '[ -n "$X" ] && kill $X 2>/dev/null; rm -rf "$T"' EXIT
go test -c -o "$T/testy" . || exit 1
export XDG_CONFIG_HOME="$T/config"
if [ "$1" = mozg ]; then
  env -u DISPLAY "$T/testy" -test.v -test.run 'Test(Day|Calm|NoPounce|Show|Plan|Present|Need|Place)'
  exit
fi
for n in 91 92 93 94 95; do [ -e /tmp/.X11-unix/X$n ] || break; done
if command -v Xvfb >/dev/null; then Xvfb :$n -screen 0 1366x768x24 >/dev/null 2>&1 & X=$!
elif command -v Xephyr >/dev/null; then Xephyr :$n -screen 1366x768 >/dev/null 2>&1 & X=$!
else echo "Potrzebny Xvfb albo Xephyr"; exit 1; fi
sleep 1.5
# dwie części naraz, każda z własnymi ustawieniami
DISPLAY=:$n XDG_CONFIG_HOME="$T/config1" "$T/testy" -test.v -test.run '^TestLife$' >"$T/zycie.txt" 2>&1 & Z=$!
DISPLAY=:$n XDG_CONFIG_HOME="$T/config2" "$T/testy" -test.v -test.skip '^TestLife$'
wynik=$?
wait $Z || wynik=1
cat "$T/zycie.txt"
exit $wynik
