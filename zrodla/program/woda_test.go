package main

import (
	"image"
	"math"
	"math/rand"
	"testing"
	"time"
)

func waterCat(t *testing.T) *Pet {
	old, busy := clock, busyFullscreen
	t.Cleanup(func() { clock, busyFullscreen = old, busy })
	clock = func() time.Time { return time.Date(2026, 11, 10, 12, 0, 0, 0, time.Local) }
	busyFullscreen = func() bool { return false }
	p := NewPet()
	p.cfg = Config{Scale: 2, X: -1, Pace: paceNormal}
	p.tempo, p.tall = paceNormal, true
	p.dice = rand.New(rand.NewSource(1))
	p.setState("sit")
	p.place()
	return p
}

func (p *Pet) run(seconds float64, until func() bool) bool {
	for i := 0; i < int(seconds/dt); i++ {
		p.Update()
		p.place()
		if until() {
			return true
		}
	}
	return false
}

func (p *Pet) waterUp() bool { return p.water.up }
func never() bool            { return false }

func TestWaterComesAboutOnceAnHour(t *testing.T) {
	p := waterCat(t)
	shows, was := 0, false
	p.run(24*3600, func() bool {
		if p.water.up && !was {
			shows++
		}
		was = p.water.up
		return false
	})
	if shows < 19 || shows > 27 {
		t.Errorf("%d reminders in 24 hours", shows)
	}
}

func TestWaterGoesAwayByItself(t *testing.T) {
	p := waterCat(t)
	p.water.wait = 0
	if !p.run(600, p.waterUp) {
		t.Fatal("it never came")
	}
	up := 0
	waved := false
	p.run(60, func() bool { up++; waved = waved || p.state == "wave"; return !p.water.up })
	if s := float64(up) * dt; s < 19 || s > 23 {
		t.Errorf("it was there for %.1f s", s)
	}
	if waved {
		t.Error("the cat waved although nobody clicked")
	}
}

func TestClickOnWaterWavesAndClosesIt(t *testing.T) {
	p := waterCat(t)
	p.water.wait = 0
	p.run(600, p.waterUp)
	p.run(5, never)
	ox, oy := p.canvasOrigin()
	x, y := ox+p.water.x*p.scale(), oy+p.water.y*p.scale()
	if !p.hitWater(x, y) {
		t.Fatal("the middle of the parchment does not take the click")
	}
	if p.hitWater(ox+CW/2*p.scale(), oy+80*p.scale()) {
		t.Error("the cat itself counts as the parchment")
	}
	p.clickWater()
	hearts := 0
	if !p.run(1, func() bool { hearts = max(hearts, len(p.parts)); return !p.water.up }) {
		t.Error("still there a second after the click")
	}
	if p.state != "wave" || hearts == 0 {
		t.Errorf("state %s, hearts %d", p.state, hearts)
	}
}

func TestWaterWaits(t *testing.T) {
	for name, prepare := range map[string]func(p *Pet){
		"asleep":       func(p *Pet) { p.setState("sleep"); p.dur = 1e6 },
		"switched off": func(p *Pet) { p.cfg.NoWater = true },
		"fullscreen":   func(p *Pet) { busyFullscreen = func() bool { return true } },
	} {
		p := waterCat(t)
		p.water.wait = 0
		prepare(p)
		if p.run(1200, p.waterUp) {
			t.Errorf("%s: it came", name)
		}
	}
}

func TestWaterDoesNotKeepTheCatFromItsOrders(t *testing.T) {
	p := waterCat(t)
	p.water.wait = 0
	p.run(600, p.waterUp)
	p.run(5, never)
	p.do("read")
	if !p.run(3, func() bool { return p.state == "read" }) {
		t.Errorf("still in %s", p.state)
	}
	if p.water.up {
		t.Error("the parchment stayed")
	}
}

// The whole parchment has to be inside the window and on the screen, wherever the cat sits.
func TestWaterFitsInTheWindow(t *testing.T) {
	p := waterCat(t)
	for _, tall := range []bool{true, false} {
		for scale := 1; scale <= 4; scale++ {
			for _, flip := range []bool{false, true} {
				for _, at := range []float64{0, 0.05, 0.5, 0.95, 1} {
					x0, _, x1, _ := usable()
					p.water.drop()
					p.queue = nil
					p.setState("sit")
					p.cfg.Scale, p.tall, p.flip, p.water.wait = scale, tall, flip, 1e9
					p.baseX = x0 + at*(x1-x0-p.baseW())
					p.center()
					p.winW = 0
					p.run(1, never)
					p.startWater()
					k, ox := p.scale(), p.baseX-float64(p.actX)
					left, right := ox+(p.water.x-paperW/2)*k, ox+(p.water.x+paperW/2)*k
					if left < -1 || right > float64(p.winW)+1 {
						t.Errorf("tall %v scale %d flip %v at %.2f: parchment %.0f-%.0f in a window %d wide", tall, scale, flip, at, left, right, p.winW)
					}
					if math.Abs(p.water.x-CW/2) < 50 {
						t.Errorf("it covers the cat")
					}
				}
			}
		}
	}
}

// Clicks beside the cat belong to the program below.
func TestOnlyTheCatAndTheParchmentTakeClicks(t *testing.T) {
	p := waterCat(t)
	p.run(1, never)
	ox, oy := p.canvasOrigin()
	at := func(x, y float64) bool {
		q := image.Pt(int(ox+x*p.scale()), int(oy+y*p.scale()))
		for _, r := range p.clickable() {
			if q.In(r) {
				return true
			}
		}
		return false
	}
	if !at(CW/2, 80) {
		t.Error("the cat does not take clicks")
	}
	if at(-20, 40) || at(CW+20, 40) || at(CW/2, 5) {
		t.Error("the empty place around the cat takes clicks")
	}
	p.startWater()
	p.run(6, never)
	if !at(p.water.x, p.water.y) {
		t.Error("the parchment does not take clicks")
	}
	if at(CW-p.water.x, 40) {
		t.Error("the other side of the cat takes clicks")
	}
}

func TestMenuHasRoomForEverything(t *testing.T) {
	p := waterCat(t)
	p.cfg.FloorUp = 100 // "Na dol ekranu" comes too
	p.menu.Open()
	defer p.menu.close()
	if n := len(p.menu.items); n != menuMost {
		t.Errorf("%d items, room for %d", n, menuMost)
	}
	for _, it := range p.menu.items {
		if p.menu.labels[it.label] == nil || p.menu.icons[it.label] == nil {
			t.Errorf("no picture for %s", it.label)
		}
	}
}
