package main

import (
	"image"
	"image/color"
	"math"
)

// the body keeps its colour, everything else in motylek.png is wing
var mothBody = color.NRGBA{0x36, 0x26, 0x23, 0xff}

// newMoth gives the next butterfly wings of another colour, clearly different from the last one.
func (p *Pet) newMoth() {
	p.hue = math.Mod(p.hue+rnd(50, 310), 360)
	p.moth = cutStrip(paintMoth(loadPNG("motylek.png"), p.hue, rnd(0.45, 0.8), rnd(0.8, 1)), 3)
}

// paintMoth recolours the wings, keeping their four shades: edge, wing, light part, spot.
// Even the edge keeps at least 0.4 of brightness, so no butterfly is ever black.
func paintMoth(im *image.NRGBA, hue, sat, val float64) *image.NRGBA {
	for y := im.Rect.Min.Y; y < im.Rect.Max.Y; y++ {
		for x := im.Rect.Min.X; x < im.Rect.Max.X; x++ {
			c := im.NRGBAAt(x, y)
			if c.A == 0 || c == mothBody {
				continue
			}
			switch {
			case c.G < 0x70:
				c = hsv(hue, sat, val*0.5)
			case c.G < 0x90:
				c = hsv(hue, sat, val*0.82)
			case c.G < 0xb0:
				c = hsv(hue, sat*0.7, val)
			default:
				c = hsv(hue, sat*0.2, 1)
			}
			im.SetNRGBA(x, y, c)
		}
	}
	return im
}

func hsv(h, s, v float64) color.NRGBA {
	f := func(n float64) uint8 {
		k := math.Mod(n+h/60, 6)
		return uint8(math.Round(255 * (v - v*s*math.Max(0, math.Min(1, math.Min(k, 4-k))))))
	}
	return color.NRGBA{f(5), f(3), f(1), 255}
}

// ---- the butterfly that lives in the book
//
// Sometimes a butterfly the colour of the leaf flies out of the book, circles the head,
// rests on the tip of an ear and goes back between the pages. The times are counted from a
// beginning of the reading loop; the same numbers are in zrodla/grafika/probka_pomysly.py.

const (
	bookMothChance = 0.25
	bookMothFrom   = 2.5  // s of reading before it may come: the runes are lit by then
	bookMothTime   = 9.95 // how long it is out
	earFrom, earTo = 6.8, 8.2
)

// time, x from the centre of the cat, height above the floor
var bookPath = [][3]float64{{0, 12, 38}, {.7, 22, 52}, {1.5, 44, 66}, {2.3, 52, 88}, {3.2, 30, 104}, {4, 2, 105}, {4.8, -24, 100},
	{5.5, -34, 84}, {6.2, -19, 88}, {earFrom, -10, 80}, {earTo, -10, 80}, {8.7, 8, 98}, {9.2, 30, 74}, {9.6, 22, 50}, {9.9, 12, 38}}

// where the butterfly sits on the ear in every frame of "czyta"
var earTips = [][2]float64{{-10, 80}, {-9.5, 80}, {-9, 80}, {-9, 79}, {-9.5, 79}, {-9.5, 79}, {-9, 79}, {-10, 80}}

// updateBookMoth lets the butterfly out at the beginning of a loop of the reading animation.
func (p *Pet) updateBookMoth() {
	if p.state != "read" {
		p.bookMoth = false
		return
	}
	if p.bookMoth && p.bookT == 0 && (p.t < bookMothFrom || p.dur-p.t < bookMothTime || !p.loopStart()) {
		return
	}
	if p.bookMoth {
		p.bookT += dt
	}
}

// bookMothAt is the place of the butterfly u seconds after it left the book.
func (p *Pet) bookMothAt(u float64) (x, y, alpha float64, wing int, ok bool) {
	last := bookPath[len(bookPath)-1][0]
	if !p.bookMoth || u <= 0 || u >= last {
		return
	}
	wing = int(u * 13)
	if u > earFrom && u < earTo {
		q := earTips[p.frame%len(earTips)]
		x, y = q[0], q[1]
		wing = int(u * 3) // folds and opens the wings slowly
	} else {
		i := 0
		for u > bookPath[i+1][0] {
			i++
		}
		a, b, c, d := bookPath[max(0, i-1)], bookPath[i], bookPath[i+1], bookPath[min(len(bookPath)-1, i+2)]
		k := (u - b[0]) / (c[0] - b[0])
		f := func(n int) float64 { // Catmull-Rom
			return .5 * (2*b[n] + (c[n]-a[n])*k + (2*a[n]-5*b[n]+4*c[n]-d[n])*k*k + (3*b[n]-a[n]-3*c[n]+d[n])*k*k*k)
		}
		x, y = f(1), f(2)+math.Sin(u*9)*1.2
	}
	// melts away as well when the reading is cut short
	alpha = clamp01(math.Min(math.Min(u, last-u)/0.3, (p.dur-p.t)/0.4))
	return x, y, alpha, wing, true
}
