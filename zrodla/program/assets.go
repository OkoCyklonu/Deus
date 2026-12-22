package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"image"
	"image/draw"
	"image/png"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/*
var assetFS embed.FS

// Anim is one looping pose. Variant "a" has open eyes the whole loop,
// variant "b" (if present) contains a blink.
type Anim struct {
	Name    string
	W, H    int
	Frames  int
	FPS     float64
	Blink   bool
	Once    bool         // play once and stay on the last frame (no loop)
	MS      []int        // optional duration of every frame in ms, instead of FPS
	In, Out int          // where the first/last pose stands relative to the strip centre (art px)
	Move    []float64    // art px the cat moves forward during every frame (pounce)
	Fly     [][2]float64 // butterfly at the start of every frame: x from the centre, height above the floor
	Puff    [2]float64   // where the sneeze comes out, same units
	img     map[byte][]*ebiten.Image
	pix     map[byte]*image.Alpha // which pixels are visible, for clicks and the halo
}

// Hold is how long frame i stays on screen, in seconds.
func (a *Anim) Hold(i int) float64 {
	if i < len(a.MS) {
		return float64(a.MS[i]) / 1000
	}
	return 1 / a.FPS
}

func (a *Anim) Frame(variant byte, i int) *ebiten.Image {
	f, ok := a.img[variant]
	if !ok {
		f = a.img['a']
	}
	return f[i%len(f)]
}

// Opaque reports whether pixel (x,y) of frame i is visible.
func (a *Anim) Opaque(variant byte, i, x, y int) bool {
	p, ok := a.pix[variant]
	if !ok {
		p = a.pix['a']
	}
	if x < 0 || y < 0 || x >= a.W || y >= a.H {
		return false
	}
	return p.AlphaAt(i%a.Frames*a.W+x, y).A > 0
}

type metaEntry struct {
	W      int     `json:"w"`
	H      int     `json:"h"`
	Frames int     `json:"frames"`
	FPS    float64 `json:"fps"`
	Blink  bool    `json:"blink"`
	Once   bool    `json:"once"`
	MS     []int   `json:"ms"`
	In     int     `json:"in"`
	Out    int     `json:"out"`

	Move []float64    `json:"move"`
	Fly  [][2]float64 `json:"fly"`
	Puff [2]float64   `json:"puff"`
}

// readAsset reads an embedded file. In the release build the pictures of the surprises are
// called *.bin and cannot be pulled out of the program by accident, see ukryj.py.
func readAsset(name string) ([]byte, error) {
	b, err := assetFS.ReadFile("assets/" + name)
	if err == nil && strings.HasSuffix(name, ".bin") {
		for i := range b {
			b[i] ^= 0x5a
		}
	}
	return b, err
}

func loadPNG(name string) *image.NRGBA {
	b, err := readAsset(name)
	if err != nil {
		panic(err)
	}
	im, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		panic(err)
	}
	n := image.NewNRGBA(im.Bounds())
	draw.Draw(n, n.Bounds(), im, im.Bounds().Min, draw.Src)
	return n
}

func loadImage(name string) *ebiten.Image {
	return ebiten.NewImageFromImage(loadPNG(name))
}

// loadStrip cuts a horizontal strip into n equal frames.
func loadStrip(name string, n int) (out []*ebiten.Image) {
	return cutStrip(loadPNG(name), n)
}

func cutStrip(src image.Image, n int) (out []*ebiten.Image) {
	im := ebiten.NewImageFromImage(src)
	w, h := im.Bounds().Dx()/n, im.Bounds().Dy()
	for i := 0; i < n; i++ {
		out = append(out, im.SubImage(image.Rect(i*w, 0, (i+1)*w, h)).(*ebiten.Image))
	}
	return out
}

func loadAnims() map[string]*Anim {
	raw, err := readAsset("anims.json")
	if err != nil {
		panic(err)
	}
	var meta map[string]metaEntry
	if err := json.Unmarshal(raw, &meta); err != nil {
		panic(err)
	}
	out := map[string]*Anim{}
	for name, m := range meta {
		a := &Anim{Name: name, W: m.W, H: m.H, Frames: m.Frames, FPS: m.FPS, Blink: m.Blink, Once: m.Once, MS: m.MS, In: m.In, Out: m.Out,
			Move: m.Move, Fly: m.Fly, Puff: m.Puff,
			img: map[byte][]*ebiten.Image{}, pix: map[byte]*image.Alpha{}}
		variants := []byte{'a'}
		if m.Blink {
			variants = append(variants, 'b')
		}
		for _, v := range variants {
			p := loadPNG(name + "_" + string(v) + ".png")
			mask := image.NewAlpha(p.Rect)
			draw.Draw(mask, mask.Rect, p, image.Point{}, draw.Src)
			a.pix[v] = mask
			strip := ebiten.NewImageFromImage(p)
			for i := 0; i < m.Frames; i++ {
				r := image.Rect(i*m.W, 0, (i+1)*m.W, m.H)
				a.img[v] = append(a.img[v], strip.SubImage(r).(*ebiten.Image))
			}
		}
		out[name] = a
	}
	return out
}
