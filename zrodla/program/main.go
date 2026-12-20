// Deus — a little smoke-spirit cat that lives in the corner of your screen.
package main

import (
	"image"
	"log"
	"net"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

type game struct{ p *Pet }

func (g *game) Update() error              { return g.p.Tick() }
func (g *game) Draw(s *ebiten.Image)       { g.p.Draw(s) }
func (g *game) Layout(w, h int) (int, int) { return g.p.Layout(w, h) }

func main() {
	// only one cat at a time (e.g. autostart copy + pendrive copy)
	ln, err := net.Listen("tcp", "127.0.0.1:47391")
	if err != nil {
		os.Exit(0)
	}
	defer ln.Close()

	p := NewPet()

	ebiten.SetWindowTitle("Deus")
	ebiten.SetWindowIcon([]image.Image{loadPNG("icon.png"), loadPNG("icon64.png"), loadPNG("icon32.png")})
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeDisabled)
	ebiten.SetTPS(TPS)
	ebiten.SetScreenClearedEveryFrame(false) // see obraz.go
	ebiten.SetVsyncEnabled(vsync)            // see platform_*.go
	p.place()

	opts := &ebiten.RunGameOptions{
		ScreenTransparent: true,
		SingleThread:      singleThread,
		SkipTaskbar:       true,
		InitUnfocused:     true,
		X11ClassName:      "Deus",
		X11InstanceName:   "deus",
	}
	if err := ebiten.RunGameWithOptions(&game{p}, opts); err != nil {
		log.Fatal(err)
	}
}
