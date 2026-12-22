package main

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Two wooden planks with carved runes on the frame of the menu. The runes light up for a
// moment when the menu opens, and for as long as the mouse points at "Poczytaj".
// The planks come from zrodla/grafika/deseczki.py, the same timing in a preview:
// zrodla/grafika/probka_swiecenia.py.

const (
	plankN         = 5 // runes on a plank
	plankW, plankH = 13, 47
	plankX, plankY = 5, 7 // the first rune on the plank, the next ones 7 px lower
	plankGlow      = 9    // room for the glow on every side

	// seconds: after opening...
	runeStart = 0.12
	runeStep  = 0.09 // between one rune and the next
	runeRise  = 0.16
	runeHold  = 0.45
	runeFade  = 0.8
	// ...and while pointing at "Poczytaj"
	readStep = 0.06
	readRise = 0.2
	readFade = 0.35
)

type plank struct {
	wood  *ebiten.Image
	glow  *ebiten.Image
	x     int // on the frame, in its pixels; for the height see plankTop
	signs [plankN]int
	light [plankN][]float64 // the glow of every rune alone
	shown [plankN]float64   // what glow shows now
}

func newPlanks() [2]*plank {
	ps := [2]*plank{
		{wood: loadImage("deska_lewa.png"), x: 4, signs: [plankN]int{0, 3, 1, 5, 2}},
		{wood: loadImage("deska_prawa.png"), x: 97, signs: [plankN]int{4, 2, 0, 1, 3}},
	}
	const w, h = plankW + 2*plankGlow, plankH + 2*plankGlow
	for _, p := range ps {
		p.glow = ebiten.NewImage(w, h)
		for i := range p.signs {
			sign := make([]float64, w*h)
			p.dots(i, func(at int) { sign[at] = 255 })
			close, wide := blur(sign, w, h, 1.1), blur(sign, w, h, 3)
			for k := range sign {
				sign[k] = 0.75*close[k] + 0.9*wide[k]
			}
			p.light[i] = sign
		}
	}
	return ps
}

// dots calls f for every pixel of rune i, as an index into the glow picture.
func (p *plank) dots(i int, f func(at int)) {
	for k, ch := range runes[p.signs[i]] {
		if ch == '#' {
			f((plankGlow+plankY+i*7+k/3)*(plankW+2*plankGlow) + plankGlow + plankX + k%3)
		}
	}
}

func (p *plank) update(lit [plankN]float64) {
	if lit == p.shown {
		return
	}
	p.shown = lit
	out := image.NewRGBA(p.glow.Bounds()) // premultiplied
	put := func(at int, c [3]uint8, a float64) {
		for k := range 3 {
			out.Pix[at*4+k] = uint8(float64(out.Pix[at*4+k])*(1-a) + float64(c[k])*a)
		}
		out.Pix[at*4+3] = uint8(float64(out.Pix[at*4+3])*(1-a) + 255*a)
	}
	for at := range len(out.Pix) / 4 {
		sum := 0.0
		for i, v := range lit {
			sum += v * p.light[i][at]
		}
		put(at, [3]uint8{runeGlow.R, runeGlow.G, runeGlow.B}, math.Min(170, sum)/255)
	}
	for i, v := range lit {
		p.dots(i, func(at int) { put(at, [3]uint8{runeNear.R, runeNear.G, runeNear.B}, v) })
	}
	p.glow.WritePixels(out.Pix)
	repainted++
}

func smooth(v float64) float64 {
	v = clamp01(v)
	return v * v * (3 - 2*v)
}

func (m *Menu) resetRunes() {
	m.lit, m.warm, m.readT = [plankN]float64{}, [plankN]float64{}, 0
}

// lightRunes is called on every tick while the menu is open.
func (m *Menu) lightRunes() {
	reading := m.hover >= 0 && m.items[m.hover].label == "czytaj"
	if reading {
		m.readT += dt
	} else {
		m.readT = 0
	}
	pulse := 0.92 + 0.08*math.Cos(m.readT*2*math.Pi/1.6)
	t := float64(m.ticks)*dt - runeStart
	const full = (plankN-1)*runeStep + runeRise + runeHold // then all go out together
	for i := range m.lit {
		if !reading {
			m.warm[i] = math.Max(0, m.warm[i]-dt/readFade)
		} else if m.readT > float64(i)*readStep {
			m.warm[i] = math.Min(1, m.warm[i]+dt/readRise)
		}
		open := smooth((t-float64(i)*runeStep)/runeRise) * (1 - smooth((t-full)/runeFade))
		m.lit[i] = math.Max(open, smooth(m.warm[i])*pulse)
	}
}

// plankTop puts a plank in the middle of the empty stretch of its side of the frame (h pixels
// high): the left one between the leaf and the lower curl, the right one, a little higher,
// between the upper curl and the leaf.
func plankTop(side, h int) int {
	if side == 0 {
		return (57+h-42)/2 - plankH/2 - 1
	}
	return (33+h-60)/2 - plankH/2 - 4
}

// drawPlanks: x, y is the corner of the frame (DIP).
func (m *Menu) drawPlanks(dst layer, x, y float64) {
	for i, p := range m.planks {
		px, py := float64(p.x), float64(plankTop(i, m.frameH()/menuPx))
		m.img(dst, p.wood, x+px*menuPx, y+py*menuPx, menuPx, menuPx, 1)
		p.update(m.lit)
		if m.lit != [plankN]float64{} {
			m.img(dst, p.glow, x+(px-plankGlow)*menuPx, y+(py-plankGlow)*menuPx, menuPx, menuPx, 1)
		}
	}
}
