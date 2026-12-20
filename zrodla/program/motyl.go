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
