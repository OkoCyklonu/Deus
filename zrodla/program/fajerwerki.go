package main

import (
	"math"
	"math/rand"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// New Year's Eve: from 23:55 to 0:10 small fireworks go off above the cat, which sits with
// its back to us and watches them, and turns round to wave. If the program was not running at midnight, the first thing the cat does on the
// 1st of January is to watch them for a minute, once a year (Config.NewYear).
// For testing: DEUS_NEWYEAR=1 plays the minute
// at the start, DEUS_NOW="2026-12-31 23:54:50" sets the clock (nothing is remembered then).

const (
	fireMinute  = 60.0 // s of the show that makes up for a missed midnight
	fireDrag    = 1.7
	fireHead    = 6         // the head seen from behind is that far from the middle of the canvas
	fireHorizon = 74.0      // y where the rockets come from, hidden behind the cat
	fireW       = CW + 2*MX // the picture: the whole window and giftRoom above the canvas
	fireH       = CH + giftRoom
)

type fireworks struct {
	on      bool
	missed  bool    // the minute on the 1st of January, not the real midnight
	t, wait float64 // since the start; until the next rocket
	rung    bool    // it has struck midnight

	img     *ebiten.Image
	rockets []rocket
	sparks  []spark
}

type rocket struct {
	x, x1, y1, t, up float64 // from the horizon at x to the burst at (x1, y1) in up seconds
	near             float64 // 1 = the nearest, smaller = farther
	kind             int
	ramp             *[4][3]uint8
}

type spark struct {
	x, y, vx, vy, g, t, life float64
	trail                    int
	fat                      bool
	blink                    bool
	ramp                     *[4][3]uint8
}

// from the hot middle to the last glow
var fireRamps = [][4][3]uint8{
	{{255, 232, 205}, {236, 120, 92}, {200, 74, 58}, {124, 36, 38}},    // red
	{{255, 244, 208}, {246, 204, 112}, {212, 150, 66}, {130, 84, 38}},  // gold
	{{240, 255, 226}, {190, 255, 178}, {128, 176, 104}, {66, 92, 52}},  // green, like the runes
	{{255, 250, 238}, {243, 214, 187}, {213, 175, 146}, {124, 93, 76}}, // cream, like the smoke
}

// clock is the time for everything that depends on the calendar.
var clock = func() func() time.Time {
	at, err := time.ParseInLocation("2006-01-02 15:04:05", os.Getenv("DEUS_NOW"), time.Local)
	if err != nil {
		return time.Now
	}
	shift := time.Until(at)
	return func() time.Time { return time.Now().Add(shift) }
}()

var (
	fireTest    = os.Getenv("DEUS_NEWYEAR") != ""
	clockIsTest = os.Getenv("DEUS_NOW") != ""
)

func isNewYearNight(t time.Time) bool {
	return t.Month() == time.December && t.Day() == 31 && t.Hour() == 23 && t.Minute() >= 55 ||
		isNewYearDay(t) && t.Hour() == 0 && t.Minute() < 10
}

func isNewYearDay(t time.Time) bool { return t.Month() == time.January && t.Day() == 1 }

// fireSeen remembers that this New Year has been celebrated.
func (p *Pet) fireSeen(year int) {
	if p.cfg.NewYear != year && !fireTest {
		p.cfg.NewYear = year
		if !clockIsTest {
			saveConfig(p.cfg)
		}
	}
}

// updateFire starts and ends the show and sends up the rockets.
func (p *Pet) updateFire() {
	p.moveFire()
	f, now := &p.fire, clock()
	switch p.state {
	case "present", "drag":
		return
	}
	night := isNewYearNight(now)
	if !f.on {
		switch {
		case night:
			f.missed = false
		case fireTest && p.ticks < TPS, isNewYearDay(now) && p.cfg.NewYear != now.Year():
			f.missed = true
			p.fireSeen(now.Year())
		default:
			return
		}
		f.on, f.t, f.wait, f.rung = true, 0, 1.2, isNewYearDay(now)
		if p.state != "peek" { // it comes back first, then pickNext sends it here
			p.do("watch")
		}
	}
	if f.missed && f.t >= fireMinute || !f.missed && !night {
		f.on = false
		if p.state == "watch" {
			p.dur = math.Min(p.dur, p.t+2.5) // until the last sparks go out
		}
		return
	}
	watching := false
	switch p.state {
	case "watch", "turnaway", "turnback", "wave":
		watching = true
	}
	if !f.missed && isNewYearDay(now) {
		p.fireSeen(now.Year())
		if !f.rung { // midnight!
			f.rung = true
			if watching {
				for range 5 {
					p.launch()
				}
				p.heartDue = true
				p.do("wave", "watch")
			}
		}
	}
	if !watching { // the cat was asked to do something else
		return
	}
	if f.missed {
		f.t += dt // the minute lasts a minute also when it was interrupted
	}
	if f.wait -= dt; f.wait <= 0 {
		a, b := f.pace(now)
		f.wait = rnd(a, b)
		p.launch()
	}
}

// visible: the show goes on, or its last sparks are still falling.
func (f *fireworks) visible() bool { return f.on || len(f.rockets)+len(f.sparks) > 0 }

// pace: the shortest and the longest pause between two rockets.
func (f *fireworks) pace(now time.Time) (a, b float64) {
	if f.missed {
		switch {
		case f.t < 6:
			return 1.5, 2.5
		case f.t > fireMinute-9:
			return 0.25, 0.6
		}
		return 0.8, 2
	}
	switch m := now.Minute(); {
	case m >= 59:
		return 2, 4
	case m >= 55:
		return 4, 8
	case m < 2:
		return 0.3, 1
	case m < 5:
		return 1.2, 3
	}
	return 2.5, 6
}

// watchNext is what the cat does during the show, asked by pickNext.
func (p *Pet) watchNext() {
	if p.state == "watch" && rand.Float64() < 0.25 {
		p.do("wave", "watch") // turns round for it
	} else {
		p.do("watch")
	}
}

// launch sends up a rocket. The show is far away, behind the cat and right in front of its eyes:
// the rockets come out from behind its back, where the horizon would be, and spread around its
// head. The farther ones are smaller and burst lower.
func (p *Pet) launch() {
	x := float64(CW/2 - fireHead)
	if p.flip {
		x = CW/2 + fireHead
	}
	near := rnd(0.55, 1)
	k := (near - 0.55) / 0.45
	p.fire.rockets = append(p.fire.rockets, rocket{x: x + rnd(-9, 9), x1: x + rnd(-1, 1)*(24+18*k), y1: 17 - 24*k + rnd(-7, 7),
		up: rnd(0.8, 1.1), t: -rnd(0, 0.25), near: near, kind: rand.Intn(4), ramp: &fireRamps[rand.Intn(len(fireRamps))]})
}

func (r *rocket) at(t float64) (x, y float64) {
	u := clamp01(t / r.up)
	return r.x + (r.x1-r.x)*u*u, fireHorizon + (r.y1-fireHorizon)*(1-(1-u)*(1-u))
}

func (f *fireworks) burst(r *rocket) {
	turn := rnd(0, 2*math.Pi)
	add := func(a, v, life float64, s spark) {
		s.x, s.y, s.vx, s.vy = r.x1, r.y1, math.Cos(a)*v*r.near, math.Sin(a)*v*r.near
		s.g *= r.near
		s.fat = r.near > 0.8
		s.life = life * rnd(0.85, 1.15)
		f.sparks = append(f.sparks, s)
	}
	ring := func(n int, v, life float64, s spark) {
		for i := range n {
			add(turn+float64(i)*2*math.Pi/float64(n), v*rnd(0.95, 1.05), life, s)
		}
	}
	other := &fireRamps[rand.Intn(len(fireRamps))]
	switch r.kind {
	case 0: // a ball
		s := spark{g: 9, trail: 4, ramp: r.ramp, blink: true}
		ring(16, 34, 1.25, s)
		ring(10, 21, 1.15, s)
		ring(5, 9, 1, s)
	case 1: // a ring with another colour inside
		ring(18, 33, 1.2, spark{g: 8, trail: 3, ramp: r.ramp})
		ring(7, 14, 1.3, spark{g: 8, ramp: other, blink: true})
	case 2: // a willow: long golden branches that hang down
		ring(15, 29, 2, spark{g: 21, trail: 14, ramp: &fireRamps[1]})
		ring(7, 15, 1.8, spark{g: 19, trail: 10, ramp: &fireRamps[1]})
	case 3: // a star
		for i := range 5 {
			for _, v := range []float64{12, 20, 28, 35} {
				add(turn+float64(i)*2*math.Pi/5, v, 1.2, spark{g: 8, trail: 2, ramp: r.ramp})
			}
		}
		ring(10, 13, 0.9, spark{g: 8, ramp: other, blink: true})
	}
}

func (f *fireworks) moveFire(step float64) {
	up := f.rockets[:0]
	for _, r := range f.rockets {
		if r.t += step; r.t < r.up {
			up = append(up, r)
		} else {
			f.burst(&r)
		}
	}
	f.rockets = up
	alive := f.sparks[:0]
	for _, s := range f.sparks {
		if s.t += step; s.t < s.life {
			alive = append(alive, s)
		}
	}
	f.sparks = alive
}

func (p *Pet) moveFire() { p.fire.moveFire(dt) }

// shift keeps the fireworks in place when the canvas moves, see shiftArt.
func (f *fireworks) shift(d float64) {
	for i := range f.rockets {
		f.rockets[i].x -= d
		f.rockets[i].x1 -= d
	}
	for i := range f.sparks {
		f.sparks[i].x -= d
	}
}

// at: a quick burst that the air slows down, then slowly down.
func (s *spark) at(t float64) (x, y float64) {
	k := (1 - math.Exp(-fireDrag*t)) / fireDrag
	return s.x + s.vx*k, s.y + s.vy*k + s.g*(t-k)/fireDrag
}

// drawFire paints the sky behind the cat.
func (p *Pet) drawFire(dst layer, ox, oy, px float64) {
	f := &p.fire
	if len(f.rockets)+len(f.sparks) == 0 {
		return
	}
	if f.img == nil {
		f.img = ebiten.NewImage(fireW, fireH)
	}
	pix := make([]byte, 4*fireW*fireH)
	dot := func(x, y float64, c [3]uint8, a float64) {
		u, v := int(math.Floor(x))+MX, int(math.Floor(y))+giftRoom
		if u < 0 || v < 0 || u >= fireW || v >= fireH-1 || a <= 0 {
			return
		}
		i := 4 * (v*fireW + u)
		if b := uint8(a * 255); b >= pix[i+3] {
			for k := range c {
				pix[i+k] = uint8(float64(c[k]) * a)
			}
			pix[i+3] = b
		}
	}
	for i := range f.sparks {
		s := &f.sparks[i]
		u := s.t / s.life
		tone := 0 // stays bright for long and goes out quickly
		if u > 0.12 {
			tone = 1 + min(2, int((u-0.12)*2.6))
		}
		a := math.Min(1, (1-u)/0.15)
		for k := s.trail; k > 0; k-- { // the tail first, so that the head covers it
			if t := s.t - 0.035*float64(k); t > 0 {
				x, y := s.at(t)
				dot(x, y, s.ramp[min(3, tone+1)], a*(1-0.8*float64(k)/float64(s.trail+1)))
			}
		}
		if s.blink && u > 0.55 && int(s.t*12+float64(i))%3 == 0 {
			continue // crackles
		}
		x, y := s.at(s.t)
		dot(x, y, s.ramp[tone], a)
		if s.fat && u < 0.5 { // fat while hot
			dot(x+1, y, s.ramp[tone], a)
			dot(x, y+1, s.ramp[min(3, tone+1)], a)
			dot(x+1, y+1, s.ramp[min(3, tone+1)], a)
		}
		if s.t < 0.12 { // the flash
			for _, d := range [][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				dot(x+d[0], y+d[1], s.ramp[0], 1)
			}
		}
	}
	for i := range f.rockets {
		r := &f.rockets[i]
		for k := 5; k >= 0; k-- {
			if t := r.t - 0.03*float64(k); t > 0 {
				x, y := r.at(t)
				dot(x, y, fireRamps[1][min(3, k)], 1-float64(k)/6)
				if k < 2 && r.near > 0.8 {
					dot(x+1, y, fireRamps[1][k+1], 1)
				}
			}
		}
	}
	f.img.WritePixels(pix)
	repainted++
	artDrawer(dst, ox, oy, px)(f.img, -MX, -giftRoom, 1, 1, 1)
}
