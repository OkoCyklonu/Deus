package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// Once in a while the cat comes back from behind the edge of the screen with a leaf in its
// mouth. It stops, lets go of the leaf, and the leaf rocks down like a feather, lies on the
// floor for a moment and vanishes in smoke and sparks.

const (
	leafChance = 0.25 // how many of the walks off the screen bring a leaf
	leafHold   = 0.35 // s between stopping and letting go
	leafW      = 3.6  // how fast it rocks, rad/s
	leafAmp    = 11.0 // how far to the sides, art px
	leafV      = 13.0 // how fast it falls, art px/s
	leafLie    = 0.9  // s on the floor
	leafFade   = 0.45
	leafAfter  = 0.9 // s the cat still watches the place where it was
)

// how the head moves in every frame of "idzie" and "staje": right and up, art px.
// Measured by head_moves in zrodla/grafika/probka_pomysly.py.
var (
	headWalk = [][2]float64{{0, 0}, {0, -1}, {0, 0}, {0, 1}, {0, 0}, {0, -1}, {0, 0}, {0, 1}}
	headStop = [][2]float64{{11, 1}, {8, 1}, {5, 1}, {3, 2}, {0, 2}, {0, 3}, {0, 3}, {0, 3}, {0, 3}}
)

var sparkColors = []color.NRGBA{{80, 88, 48, 255}, {118, 126, 70, 255}, {150, 158, 92, 255}}

type leaf struct {
	on   bool
	held bool // still in the mouth
	// centre of the leaf: wx is a place on the screen (DIP), so the leaf stays put when the
	// window moves; y is in canvas art px
	wx, y float64
	t     float64 // since the cat let go of it
	land  float64 // when it reaches the floor
	gone  bool    // turned into smoke
	turn  int     // which of the 9 pictures, 4 = level
}

const leafFloor = CH - 1 - 4.0

// leafFall is the way of the leaf s seconds after letting go: it rushes through the middle and
// almost hangs at the ends. k = -1..1 is where in the swing it is.
func leafFall(s float64) (dx, dy, k float64) {
	u := clamp01(s / 0.8)
	amp := -u * u * (3 - 2*u) // towards the outside first, away from the cat
	k = amp * math.Sin(leafW*s)
	return leafAmp * k, leafV*s + leafV*0.9/(2*leafW)*math.Sin(2*leafW*s), k
}

// takeLeaf puts a new leaf in the mouth of the cat.
func (p *Pet) takeLeaf() {
	p.leaf = leaf{on: true, held: true, turn: 4}
	p.holdLeaf()
}

func (p *Pet) holdLeaf() {
	var m [2]float64
	p.leaf.turn = 4
	if p.anim == "staje" {
		m = headStop[min(p.frame, len(headStop)-1)]
	} else {
		m = headWalk[p.frame%len(headWalk)]
		p.leaf.turn = 4 + []int{0, -1, 0, 1}[p.frame%4] // sways with the steps
	}
	sx, _, _ := p.spriteRect()
	p.leaf.wx = p.baseX + (math.Floor(sx)+6+m[0])*p.scale()
	p.leaf.y = CH - 1 - 40 - m[1]
}

func (p *Pet) dropLeaf() {
	l := &p.leaf
	l.held, l.t, l.land = false, 0, 0
	for y0 := l.y; ; l.land += dt {
		if _, dy, _ := leafFall(l.land); y0+dy >= leafFloor {
			return
		}
	}
}

// leafPos is the centre of the leaf in canvas art px.
func (p *Pet) leafPos() (x, y float64) {
	l := &p.leaf
	x, y = (l.wx-p.baseX)/p.scale(), l.y
	if !l.held {
		dx, dy, _ := leafFall(math.Min(l.t, l.land))
		x, y = x+dx, math.Min(y+dy, leafFloor)
	}
	return
}

func (p *Pet) updateLeaf() {
	l := &p.leaf
	if !l.on {
		return
	}
	if p.state == "drag" {
		l.on = false // the window goes away from the place where the leaf was
		return
	}
	if l.held {
		if p.state == "peek" || p.state == "walk" || p.state == "stop" || (p.state == "drop" && p.t < leafHold) {
			p.holdLeaf()
			return
		}
		p.dropLeaf() // also when the cat was called to do something else
	}
	l.t += dt
	if l.t < l.land {
		_, _, k := leafFall(l.t)
		l.turn = 4 + int(math.Round(k*3.4))
		return
	}
	l.turn = 4
	if !l.gone && l.t >= l.land+leafLie {
		l.gone = true
		p.leafSmoke()
	}
	if l.t > l.land+leafLie+leafFade {
		l.on = false
	}
}

func (p *Pet) leafSmoke() {
	x, _ := p.leafPos()
	for i := range 7 {
		p.parts = append(p.parts, particle{strip: p.puff, x: x - 9 + float64(i)*1.5, y: CH - 1 - 9, vx: rnd(-14, 14), vy: rnd(-22, -6),
			drag: 3, life: -0.04 * float64(i), max: rnd(0.7, 1.2)})
	}
	for range 16 {
		p.parts = append(p.parts, particle{strip: p.spark[rand.Intn(len(p.spark))], x: x + rnd(-6, 6), y: CH - 1 - 4,
			vx: rnd(-9, 9), vy: -rnd(10, 26), life: -rnd(0.02, 0.3), max: 1.1})
	}
}

func (p *Pet) drawLeaf(dst *ebiten.Image, ox, oy, px float64) {
	l := &p.leaf
	if !l.on {
		return
	}
	x, y := p.leafPos()
	if !l.held && l.t >= l.land {
		y++ // lies flat on the floor
	}
	o := &ebiten.DrawImageOptions{}
	o.GeoM.Translate(math.Round(x)-9, math.Round(y)-9)
	o.GeoM.Scale(px, px)
	o.GeoM.Translate(math.Round(ox), math.Round(oy))
	if !l.held {
		o.ColorScale.ScaleAlpha(float32(1 - clamp01((l.t-l.land-leafLie)/leafFade)))
	}
	dst.DrawImage(p.leafImg[max(0, min(8, l.turn))], o)
}

func loadSparks() (out [][]*ebiten.Image) {
	for _, c := range sparkColors {
		im := ebiten.NewImage(1, 1)
		im.Fill(c)
		out = append(out, []*ebiten.Image{im})
	}
	return
}
