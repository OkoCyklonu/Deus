#!/bin/sh
# Deus – odtworzenie środowiska i zbudowanie programu w czystym środowisku Claude'a
# (Linux, Go 1.24, dostęp tylko do git z GitHuba; proxy.golang.org niedostępne).
#
# Użycie:  sh zbuduj.sh            (z folderu zrodla/program)
# Wynik:   ./build/Deus.exe, ./build/deus-x86_64, ./build/deus-arm64
#
# Co robi i dlaczego:
#  - Ebitengine v2.10.7 działa na Linuxie bez cgo (purego) → kompilacja krzyżowa
#    na Windows/Linux x64/ARM64 z CGO_ENABLED=0.
#  - Wymaga Go 1.25, a środowisko ma Go 1.24 → obniżamy dyrektywę `go` w go.mod
#    zależności i łatamy jedno użycie reflect.TypeAssert (Go 1.25) w purego.
#  - Moduły pobieramy przez git do ./_deps i podpinamy `replace` na ścieżki lokalne;
#    nieużywane zależności Ebitengine dostają puste moduły-zaślepki.
set -e
HERE="$(cd "$(dirname "$0")" && pwd)"
DEPS="$HERE/_deps"
mkdir -p "$DEPS/stubs"
cd "$DEPS"

clone() { # repo tag dir
  [ -d "$3" ] || GIT_LFS_SKIP_SMUDGE=1 git -c advice.detachedHead=false clone -q --depth 1 --branch "$2" "https://github.com/$1" "$3"
}
clone hajimehoshi/ebiten   v2.10.7 ebiten
clone ebitengine/purego    v0.11.3 purego
clone ebitengine/hideconsole v1.0.0 hideconsole
clone golang/sys           v0.47.0 xsys
clone golang/sync          v0.22.0 xsync

# Go 1.24 zamiast 1.25
for f in ebiten/go.mod purego/go.mod xsys/go.mod xsync/go.mod; do
  sed -i 's/^go 1\.2[5-9].*/go 1.24/; /^toolchain/d' "$f"
done
# purego: reflect.TypeAssert (Go 1.25) → zwykła asercja typu
sed -i 's/if variadic, ok := reflect.TypeAssert\[\[\]any\](args\[i\]); ok {/if variadic, ok := args[i].Interface().([]any); ok \&\& args[i].Type() == reflect.TypeOf([]any(nil)) {/' purego/func.go

# Ebitengine: po zmianie obrazu wysyła okno jeszcze 3 razy na zapas. Kotek rysuje zawsze całość
# (obraz.go), więc wystarczy raz; to połowa pracy dla systemu.
sed -i 's/const maxSkipCount = 4$/const maxSkipCount = 2/' ebiten/internal/ui/context.go
grep -q 'const maxSkipCount = 2$' ebiten/internal/ui/context.go

for m in github.com/ebitengine/debugui github.com/ebitengine/gomobile github.com/ebitengine/oto/v3 \
         github.com/gen2brain/mpeg github.com/go-text/typesetting github.com/hajimehoshi/bitmapfont/v4 \
         github.com/hajimehoshi/go-mp3 github.com/jakecoffman/cp/v2 github.com/jfreymuth/oggvorbis \
         github.com/jfreymuth/pulse github.com/jfreymuth/vorbis github.com/kisielk/errcheck \
         github.com/pierrec/lz4/v4 github.com/srwiley/rasterx golang.org/x/image golang.org/x/mod \
         golang.org/x/text golang.org/x/tools; do
  d="stubs/$(echo "$m" | tr '/.' '__')"; mkdir -p "$d"; echo "module $m" > "$d/go.mod"
done

# go.mod programu z lokalnymi replace
cd "$HERE"
python3 - "$DEPS" <<'EOF'
import re, sys, os
deps = sys.argv[1]
req = open(os.path.join(deps, 'ebiten/go.mod')).read()
mods = re.findall(r'^\s+(\S+)\s+(v\S+)', req, re.M)
real = {'github.com/ebitengine/purego': 'purego', 'github.com/ebitengine/hideconsole': 'hideconsole',
        'golang.org/x/sys': 'xsys', 'golang.org/x/sync': 'xsync'}
out = ['module deus', '', 'go 1.24', '',
       'require (', '\tgithub.com/ebitengine/purego v0.11.3', '\tgithub.com/hajimehoshi/ebiten/v2 v2.10.7',
       '\tgolang.org/x/sys v0.47.0', ')', '', 'replace (',
       '\tgithub.com/hajimehoshi/ebiten/v2 => ' + os.path.join(deps, 'ebiten')]
for m, v in mods:
    p = os.path.join(deps, real.get(m, 'stubs/' + m.replace('/', '_').replace('.', '_')))
    out.append(f'\t{m} => {p}')
out.append(')')
open('go.mod', 'w').write('\n'.join(out) + '\n')
EOF

export GOFLAGS=-mod=mod GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local CGO_ENABLED=0
mkdir -p build
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H windowsgui" -o build/Deus.exe .
GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/deus-x86_64 .
GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o build/deus-arm64 .
ls -la build
