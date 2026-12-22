package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// The halo of runes around the head of the reading cat. The far half of the ring is
// drawn behind the cat, so it hides behind the ears; the near half goes over the ears
// and the forehead. The same drawing in Python: zrodla/grafika/probka_aureoli.py.

const (
	haloW, haloH = 96, 54 // layer size (art px), its left edge is the left edge of the sprite
	haloUp       = 16     // how far the layer reaches above the sprite

	haloX, haloY   = 47, 11 // centre of the ring in the sprite
	haloRX, haloRY = 36, 10
	haloTilt       = -5 * math.Pi / 180 // the same as the line of the eyes and of the ear tips
	haloTurn       = 25.6               // seconds per turn
	haloN          = 24                 // runes in the ring

	haloIn  = 1.8 // seconds in which the runes light up one by one...
	haloOut = 1.2 // ...and go out before the book is put away
)

// made-up signs, 3x5
var runes = []string{"#.##.###.#..#..", ".#.#.#.#..#.###", "#.##.#.#.#.##.#", "##.#.###.#..#.#", ".#.###.#.#.##.#", "#..##.#.##.##.."}

var (
	runeNear = color.NRGBA{190, 255, 178, 255}
	runeFar  = color.NRGBA{74, 190, 106, 255}
	runeGlow = color.NRGBA{40, 176, 96, 255}
	runeRim  = color.NRGBA{22, 70, 44, 255} // keeps the runes readable on light fur
)

type halo struct {
	back, front *ebiten.Image
	t           float64 // own clock: the ring turns also while the menu is open
	step, frame int     // what the layers show now
}

// haloLit says how many of the runes shine, 0-1.
func (p *Pet) haloLit() float64 { return math.Min(p.haloParts()) }

// haloParts: how many runes are already lit and how many have not gone out yet, 0-1.
func (p *Pet) haloParts() (in, out float64) {
	if p.state != "read" {
		return 0, 0
	}
	return clamp01(p.t / haloIn), clamp01((p.dur - p.t) / haloOut)
}

// runeOn is the brightness of rune i. The runes light up and go out in the same order,
// the way the ring turns: the first one lit is the first one to disappear.
func runeOn(i int, in, out float64) float64 {
	return math.Min(clamp01((in*(haloN+4)-float64(i))/4), clamp01((out*(haloN+4)-float64(haloN-1-i))/4))
}

// updateHalo redraws the layers 10 times a second and whenever the cat changes its frame.
func (p *Pet) updateHalo() {
	h := &p.halo
	if h.back == nil {
		h.back, h.front = ebiten.NewImage(haloW, haloH), ebiten.NewImage(haloW, haloH)
	}
	step := int(h.t * 10)
	if step == h.step && p.frame == h.frame {
		return
	}
	h.step, h.frame = step, p.frame
	a := p.anims[p.anim]
	in, out := p.haloParts()
	back, front := drawHalo(h.t/haloTurn, (math.Sin(h.t*2)+1)/2, in, out, func(x, y int) bool {
		return a.Opaque(p.variant, p.frame, x, y)
	})
	h.back.WritePixels(back.Pix)
	h.front.WritePixels(front.Pix)
	repainted++
}

// haloAngle spreads the runes evenly along the ellipse, so they do not crowd at its sides.
var haloAngle = func() func(u float64) float64 {
	const n = 720
	var d [n + 1]float64
	for i := 1; i <= n; i++ {
		a, b := 2*math.Pi*float64(i-1)/n, 2*math.Pi*float64(i)/n
		d[i] = d[i-1] + math.Hypot(haloRX*(math.Cos(b)-math.Cos(a)), haloRY*(math.Sin(b)-math.Sin(a)))
	}
	return func(u float64) float64 {
		u = (u - math.Floor(u)) * d[n]
		i := 0
		for d[i] < u {
			i++
		}
		return 2 * math.Pi * float64(i) / n
	}
}()

func drawHalo(turn, pulse, in, out float64, cat func(x, y int) bool) (back, front *image.RGBA) {
	var sign [2]*image.NRGBA
	for i := range sign {
		sign[i] = image.NewNRGBA(image.Rect(0, 0, haloW, haloH))
	}
	sinT, cosT := math.Sincos(haloTilt)
	for i := range haloN {
		on := runeOn(i, in, out)
		if on == 0 {
			continue
		}
		s, c := math.Sincos(haloAngle(float64(i)/haloN + turn))
		x := haloX + haloRX*c*cosT - haloRY*s*sinT
		y := haloUp + haloY + haloRX*c*sinT + haloRY*s*cosT
		near := (s + 1) / 2
		col := mix(runeFar, runeNear, near)
		col.A = uint8(255 * on * (0.62 + 0.38*near) * (0.86 + 0.14*pulse))
		// at the sides of the ring the runes are seen edge-on
		cols := []int{1}
		if s := math.Abs(s); s > 0.5 {
			cols = []int{0, 1, 2}
		} else if s > 0.2 {
			cols = []int{0, 2}
		}
		layer := sign[0]
		if s >= 0 {
			layer = sign[1]
		}
		x0, y0 := int(math.Round(x-float64(len(cols))/2)), int(math.Round(y-2.5))
		for r := range 5 {
			for k, q := range cols {
				if len(cols) == 1 || runes[i%len(runes)][r*3+q] == '#' {
					layer.SetNRGBA(x0+k, y0+r, col)
				}
			}
		}
	}
	return finish(sign[0], pulse, nil), finish(sign[1], pulse, cat)
}

// finish puts the glow under the runes and, where they pass over the cat, a dark rim.
func finish(sign *image.NRGBA, pulse float64, cat func(x, y int) bool) *image.RGBA {
	alpha := make([]float64, haloW*haloH)
	for i := range alpha {
		alpha[i] = float64(sign.Pix[i*4+3])
	}
	close, wide := blur(alpha, haloW, haloH, 1.1), blur(alpha, haloW, haloH, 3)
	out := image.NewRGBA(sign.Rect)
	light := 0.65 + 0.35*pulse
	for i, far := range wide {
		if far == 0 {
			continue // far from every rune: nothing to draw
		}
		var red, green, blue, full float64 // premultiplied, 0-255
		over := func(c color.NRGBA, a float64) {
			b := 1 - a
			red, green, blue, full = red*b+float64(c.R)*a, green*b+float64(c.G)*a, blue*b+float64(c.B)*a, full*b+255*a
		}
		if x, y := i%haloW, i/haloW; cat != nil && cat(x, y-haloUp) && nextToRune(alpha, x, y) {
			over(runeRim, 0.59)
		}
		over(runeGlow, min(170, (0.75*close[i]+0.9*far)*light)/255)
		sig := sign.Pix[i*4 : i*4+4]
		if sig[3] > 0 {
			over(color.NRGBA{sig[0], sig[1], sig[2], 255}, alpha[i]/255)
		}
		to := out.Pix[i*4 : i*4+4]
		to[0], to[1], to[2], to[3] = uint8(red), uint8(green), uint8(blue), uint8(full)
	}
	return out
}

func nextToRune(alpha []float64, x, y int) bool {
	for v := max(0, y-1); v <= min(haloH-1, y+1); v++ {
		for u := max(0, x-1); u <= min(haloW-1, x+1); u++ {
			if alpha[v*haloW+u] > 150 {
				return true
			}
		}
	}
	return false
}

var gaussKept = map[float64][]float64{}

// gauss is the shape of a blur; the same few are needed all the time, so they are kept.
func gauss(sigma float64) []float64 {
	k, ok := gaussKept[sigma]
	if !ok {
		n := int(math.Ceil(sigma * 3))
		k = make([]float64, 2*n+1)
		sum := 0.0
		for i := range k {
			d := float64(i - n)
			k[i] = math.Exp(-d * d / (2 * sigma * sigma))
			sum += k[i]
		}
		for i := range k {
			k[i] /= sum // here once and not at every pixel: dividing is slow
		}
		gaussKept[sigma] = k
	}
	return k
}

// blur is a Gaussian blur of a w x h layer, first along the rows, then along the columns.
func blur(src []float64, w, h int, sigma float64) []float64 {
	g := gauss(sigma)
	n := len(g) / 2
	mid, out := make([]float64, w), make([]float64, len(src))
	for y := range h {
		from, to := src[y*w:(y+1)*w], mid
		clear(to)
		left, right := w, 0 // the part of the row that is not empty
		for x, v := range from {
			if v == 0 {
				continue
			}
			first := max(0, x-n)
			k := g[first-x+n:]
			part := to[first:min(w, x+n+1)]
			for i := range part {
				part[i] += v * k[i]
			}
			left, right = min(left, first), first+len(part)
		}
		if right == 0 {
			continue
		}
		from = to[left:right]
		for t := max(0, y-n); t < min(h, y+n+1); t++ {
			q, to := g[t-y+n], out[t*w+left:t*w+right]
			for x, v := range from {
				to[x] += v * q
			}
		}
	}
	return out
}

func mix(a, b color.NRGBA, k float64) color.NRGBA {
	f := func(a, b uint8) uint8 { return uint8(math.Round(float64(a) + (float64(b)-float64(a))*k)) }
	return color.NRGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }
