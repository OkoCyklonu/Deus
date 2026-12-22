package main

import (
	"encoding/json"
	"image"
	"math"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

// About once an hour a little parchment reminds of drinking water: a rolled one comes out of a
// puff of smoke beside the sitting cat, unrolls when the smoke is gone and shows a withered plant
// that gets a drop and revives. After 20 s it rolls up and vanishes; a click does the same at once
// and the cat waves. It never takes the keyboard, and it waits while the cat is busy or asleep and
// while a program covers the whole screen. The pictures come from
// zrodla/grafika/probka_roslinka.py ("zasoby"). For testing: DEUS_WATER=1 (after 3 s, then often).

const (
	paperW, paperH        = 44, 54
	paperTop, paperBottom = 10, 11 // the rods; what is between them unrolls
	paperOff              = 55     // from the middle of the cat to the middle of the parchment
	paperY                = 41     // the middle, canvas art px
	plantX, plantY        = 10, 14 // on the parchment
	plantFPS              = 20

	waterRolled = 1.35 // s from the puff until it starts to unroll
	waterUnroll = 1.1
	waterPlant  = 2.55 // the plant begins
	waterShow   = 20.0
	waterSlow   = 0.9 // rolling up by itself...
	waterFast   = 0.4 // ...and after a click
)

type water struct {
	wait float64 // s until the next one
	up   bool
	t    float64 // since the puff
	// closing
	closing bool
	c       float64 // since it began to roll up
	roll    float64 // how long that takes
	gone    bool    // the second puff has begun
	x, y    float64 // the middle, canvas art px

	paper *ebiten.Image
	plant []*ebiten.Image
	Puffs [2][][8]float64
	puffs [2]hatPuff
}

var waterTest = os.Getenv("DEUS_WATER") != ""

func (w *water) load() {
	raw, err := assetFS.ReadFile("assets/woda.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, &w.Puffs); err != nil {
		panic(err)
	}
	w.paper = loadImage("pergamin.png")
	w.plant = loadStrip("roslinka.png", 71)
	for i := range w.puffs {
		w.puffs[i] = hatPuff{img: ebiten.NewImage(hatSmokeW, hatSmokeH), t: -1}
	}
	w.rest()
	if waterTest {
		w.wait = 3
	}
}

// rest: the next one comes in about an hour.
func (w *water) rest() {
	w.up = false
	w.wait = rnd(52, 68) * 60
	if waterTest {
		w.wait = 15
	}
}

func (w *water) smoke(n int) {
	w.puffs[n].t, w.puffs[n].x, w.puffs[n].y = 0, w.x, w.y
}

// shift keeps it in place when the canvas moves, see shiftArt.
func (w *water) shift(d float64) {
	w.x -= d
	for i := range w.puffs {
		w.puffs[i].x -= d
	}
}

func (w *water) close(roll float64) {
	if w.up && !w.closing {
		w.closing, w.c, w.roll = true, 0, roll
	}
}

// drop takes it away at once, without the smoke.
func (w *water) drop() {
	if w.up {
		w.rest()
	}
	w.puffs[0].t, w.puffs[1].t = -1, -1
}

// waterFits: the cat just sits and nothing else is going on.
func (p *Pet) waterFits() bool {
	return p.state == "sit" && p.t > 0.5 && len(p.queue) == 0 && !p.menu.open && !p.fire.on && !p.giftDue() &&
		p.company.idle < leftAlone && p.company.greet == 0 &&
		(p.hat.state == hatNone || p.hat.state == hatOn)
}

func (p *Pet) startWater() {
	w := &p.water
	w.up, w.t, w.closing, w.gone = true, 0, false, false
	// on the side of the face, or on the other one if the window ends there
	side := -p.dir()
	k := p.scale()
	left, right := (float64(p.actX)-p.baseX)/k, (float64(p.actX+p.winW)-p.baseX)/k
	if x := CW/2 + side*paperOff; x-paperW/2 < left-0.5 || x+paperW/2 > right+0.5 {
		side = -side
	}
	w.x, w.y = CW/2+side*paperOff, paperY
	w.smoke(0)
	p.do("ear", "sit")
}

func (p *Pet) updateWater() {
	w := &p.water
	for i := range w.puffs {
		if q := &w.puffs[i]; q.t >= 0 {
			if q.t += dt; q.t >= puffLife {
				q.t = -1
			}
		}
	}
	if !w.up {
		if p.cfg.NoWater {
			return
		}
		if w.wait -= dt; w.wait > 0 || !p.waterFits() {
			return
		}
		if busyFullscreen() {
			w.wait = 5 // ask again
			return
		}
		p.startWater()
		return
	}
	if p.state == "drag" {
		w.drop() // the cat goes away with the window
		return
	}
	w.t += dt
	if w.closing {
		w.c += dt
		if w.c >= w.roll && !w.gone {
			w.gone = true
			w.smoke(1)
		}
		if w.c >= w.roll+puffCover {
			w.rest()
		}
		return
	}
	switch p.state {
	case "sit", "ear", "wave", "pet":
	default:
		w.close(waterFast) // the cat was asked to do something else
		return
	}
	if w.t >= waterShow {
		w.close(waterSlow)
	} else if p.state == "sit" && len(p.queue) == 0 {
		p.dur = math.Max(p.dur, p.t+waterShow-w.t+waterSlow+1) // stays with it
	}
}

// open is how much of the parchment is unrolled, 0-1.
func (w *water) open() float64 {
	k := smooth((w.t - waterRolled) / waterUnroll)
	if w.closing {
		k *= 1 - smooth(w.c/w.roll)
	}
	return k
}

// height of the parchment now, art px
func (w *water) height() int {
	return paperTop + paperBottom + int(math.Round((paperH-paperTop-paperBottom)*w.open()))
}

func (w *water) visible() bool { return w.up && w.t >= puffCover }

// corner of the parchment now, canvas art px; it hovers
func (w *water) corner() (x, y float64) {
	return math.Round(w.x - paperW/2), math.Round(w.y - float64(w.height())/2 + 2.2*math.Sin(w.t*2))
}

// hitWater: mx, my in DIP of the window.
func (p *Pet) hitWater(mx, my float64) bool {
	w := &p.water
	if !w.visible() || w.closing {
		return false
	}
	ox, oy := p.canvasOrigin()
	x, y := w.corner()
	u, v := (mx-ox)/p.scale()-x, (my-oy)/p.scale()-y
	return u >= 0 && u < paperW && v >= 0 && v < float64(w.height())
}

func (p *Pet) clickWater() {
	p.water.close(waterFast)
	p.click()
}

// toggleWater is asked for in the menu.
func (p *Pet) toggleWater() {
	p.cfg.NoWater = !p.cfg.NoWater
	saveConfig(p.cfg)
	if p.cfg.NoWater {
		p.water.close(waterFast)
	} else if !p.water.up {
		p.water.rest()
	}
}

func waterLabel(off bool) string {
	if off {
		return "woda_off"
	}
	return "woda_on"
}

func (p *Pet) drawWater(dst layer, ox, oy, px float64) {
	w := &p.water
	put := artDrawer(dst, ox, oy, px)
	if w.visible() {
		x, y := w.corner()
		upper := w.height() - paperBottom
		part := func(im *ebiten.Image, y0, y1 int) *ebiten.Image {
			b := im.Bounds()
			return im.SubImage(image.Rect(b.Min.X, b.Min.Y+y0, b.Max.X, b.Min.Y+y1)).(*ebiten.Image)
		}
		put(part(w.paper, 0, upper), x, y, 1, 1, 1)
		if n := min(30, upper-plantY); n > 0 {
			put(part(w.plant[w.plantFrame()], 0, n), x+plantX, y+plantY, 1, 1, 1)
		}
		put(part(w.paper, paperH-paperBottom, paperH), x, y+float64(upper), 1, 1, 1)
	}
	for i := range w.puffs {
		q := &w.puffs[i]
		x0, y0 := math.Round(q.x)-hatSmokeW/2, math.Round(q.y)-hatSmokeUp
		if q.t >= 0 && paintPuff(q.img, w.Puffs[i], q.x, q.y, x0, y0, q.t) {
			put(q.img, x0, y0, 1, 1, puffAlpha(q.t))
		}
	}
}

// plantFrame: it revives once and stays green; now and then it sparkles again.
func (w *water) plantFrame() int {
	const from, to, every = 1.9, 3.5, 5.0
	t := math.Max(0, w.t-waterPlant)
	if t > to {
		t = math.Min(to, from+math.Mod(t-to, every))
	}
	return min(len(w.plant)-1, int(t*plantFPS))
}
