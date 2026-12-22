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

# Ebitengine: po zmianie obrazu pokazuje okno jeszcze 3 razy na zapas (maxSkipCount = 4 znaczy
# 4 pokazania). Każde pokazanie i tak rysuje ekran od nowa z gotowego obrazu, a kotek rysuje
# zawsze całość (obraz.go), więc wystarczy raz. Na Windowsie jedno pokazanie to kilka ms procesora.
sed -i 's/const maxSkipCount = [0-9]*$/const maxSkipCount = 1/' ebiten/internal/ui/context.go
grep -q 'const maxSkipCount = 1$' ebiten/internal/ui/context.go

# Ebitengine (OpenGL): na końcu KAŻDEJ klatki woła glFlush, nawet gdy nic nie narysowano.
# Na Windowsie przezroczyste okno idzie przez OpenGL, a sterownik AMD spala na samym glFlush
# ok. 12 ms procesora – przy 30 klatkach to ~37% rdzenia przy pustym oknie (pomiar 20.12.2026,
# test/Mini). Pusta klatka bez pokazywania nie potrzebuje sterownika wcale, więc ją pomijamy.
python3 - ebiten/internal/graphicscommand/commandqueue.go ebiten/internal/graphicsdriver/opengl/graphics.go <<'EOF'
import sys
q, g = sys.argv[1], sys.argv[2]
s = open(q).read()
if 'SkipsEmptyEndFrame' not in s:
    old = '''	if len(q.commands) == 0 && mode == graphicsdriver.FlushModeIntermediate {
		return nil
	}
'''
    assert old in s, 'commandqueue.go: nie znaleziono miejsca na łatkę'
    s = s.replace(old, old + '''
	// Deus: an empty frame that is not presented needs no work from the driver.
	if len(q.commands) == 0 && mode == graphicsdriver.FlushModeEndFrame {
		if d, ok := graphicsDriver.(interface{ SkipsEmptyEndFrame() bool }); ok && d.SkipsEmptyEndFrame() {
			q.vertices = q.vertices[:0]
			q.indices = q.indices[:0]
			q.tmpNumVertexFloats = 0
			q.uint32sBuffer.reset()
			for i, f := range q.finalizers {
				f()
				q.finalizers[i] = nil
			}
			q.finalizers = q.finalizers[:0]
			return nil
		}
	}
''', 1)
    open(q, 'w').write(s)
s = open(g).read()
if 'SkipsEmptyEndFrame' not in s:
    s += '''
// SkipsEmptyEndFrame reports that a frame with no commands and no present needs no End (Deus).
func (g *Graphics) SkipsEmptyEndFrame() bool {
	return true
}
'''
    open(g, 'w').write(s)
EOF
grep -q 'SkipsEmptyEndFrame' ebiten/internal/graphicscommand/commandqueue.go

# Ebitengine (Linux): mniej pytań do serwera X, opis w pliku
python3 "$HERE/latki_x11.py" ebiten

for m in github.com/ebitengine/debugui github.com/ebitengine/gomobile github.com/ebitengine/oto/v3 \
         github.com/gen2brain/mpeg github.com/go-text/typesetting github.com/hajimehoshi/bitmapfont/v4 \
         github.com/hajimehoshi/go-mp3 github.com/jakecoffman/cp/v2 github.com/jfreymuth/oggvorbis \
         github.com/jfreymuth/pulse github.com/jfreymuth/vorbis github.com/kisielk/errcheck \
         github.com/pierrec/lz4/v4 github.com/srwiley/rasterx golang.org/x/image golang.org/x/mod \
         golang.org/x/text golang.org/x/tools; do
  d="stubs/$(echo "$m" | tr '/.' '__')"; mkdir -p "$d"; echo "module $m" > "$d/go.mod"
done

# go.mod programu z lokalnymi replace. Ścieżki względne, bo Go zapisuje je w gotowym programie.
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
       '\tgithub.com/hajimehoshi/ebiten/v2 => ./_deps/ebiten']
for m, v in mods:
    p = './_deps/' + real.get(m, 'stubs/' + m.replace('/', '_').replace('.', '_'))
    out.append(f'\t{m} => {p}')
out.append(')')
open('go.mod', 'w').write('\n'.join(out) + '\n')
EOF

export GOFLAGS=-mod=mod GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local CGO_ENABLED=0
mkdir -p build
# Wersja dla ludzi: niespodzianki (prezent, czapka, sylwester) dostają neutralne nazwy i dochodzi
# liścik do AI. Źródła zostają czytelne. JAWNIE=1 sh zbuduj.sh buduje bez tego, do testów.
if [ -z "$JAWNIE" ]; then
  python3 "$HERE/ukryj.py" "$HERE" "$HERE/_ukryte"
  cd "$HERE/_ukryte"
  sed -i 's#=> \./_deps/#=> ../_deps/#' go.mod
fi
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H windowsgui" -o "$HERE/build/Deus.exe" .
python3 "$HERE/nosnik.py" "$HERE/build/Deus.exe"
GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$HERE/build/deus-x86_64" .
GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o "$HERE/build/deus-arm64" .
ls -la "$HERE/build"
