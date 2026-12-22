package main

import (
	"encoding/json"
	"image"
	"math"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// On St Nicholas' Day and at Christmas the sitting cat wears a Santa hat. It comes in a puff of
// smoke when the cat sits down and goes the same way before it gets up, lies down or reads. A
// sneeze blows it off: it lands in front of the cat, which watches it until it comes back.
// The hat is drawn in two layers, the cone behind the cat and the fur in front of it, so the
// ears stay on top. The pictures and the numbers come from zrodla/grafika/probka_czapka.py
// ("zasoby"). For testing on any day: DEUS_HAT=1.

const (
	hatSize  = 64 // one picture; the middle of the fur is at (hatX, hatY)
	hatX     = 32
	hatY     = 40
	hatSway  = 4 // how far the tip goes to each side, art px
	hatMid   = 9.0
	hatDelay = 0.35 // s of sitting before it comes
	hatLeave = 0.5  // s the cat waits for the hat to go

	hatG, hatVX, hatVY = 300.0, 36.0, -78.0 // blown off, art px/s
	hatHop             = 0.22               // the little bounce after landing, s
	hatLie             = 2.75               // from the sneeze until it goes back to the head
	hatBack            = 0.3                // the second puff is that much later
)

type hatState int

const (
	hatNone hatState = iota
	hatComing
	hatOn
	hatGoing
	hatOff // in the air or on the floor
)

type hatPuff struct {
	img  *ebiten.Image
	t    float64 // < 0 = there is none
	x, y float64 // canvas art px
}

type hat struct {
	Rows  int                 `json:"rows"`
	Level int                 `json:"level"` // the row of the hat that is not tilted
	Pos   map[string][][3]int `json:"pos"`   // in every frame: place on the strip and the row (tilt)
	Puffs [2][][8]float64     `json:"puffs"` // around the head, on the floor

	back, front [][]*ebiten.Image // [tilt][sway]
	fly         []*ebiten.Image   // turned by 6 degrees more in each

	state  hatState
	t      float64
	puffs  [2]hatPuff
	tip, v float64 // the tip follows the head like on a spring
	hx, hy float64 // where the head was, from the middle of the pose
	known  bool

	// blown off
	x, y, deg, f float64 // start: middle of the hat, tilt, 1 or -1 = which way it flies
	vx, fall     float64
	lie          float64
	leave        bool // it will not go back to the head
	gone         bool // the first puff has begun
}

func (h *hat) load() {
	raw, err := assetFS.ReadFile("assets/czapka.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, h); err != nil {
		panic(err)
	}
	cell := func(im *ebiten.Image, c, r int) *ebiten.Image {
		return im.SubImage(image.Rect(c*hatSize, r*hatSize, (c+1)*hatSize, (r+1)*hatSize)).(*ebiten.Image)
	}
	worn, fly := loadImage("czapka.png"), loadImage("czapka_lot.png")
	for r := range h.Rows {
		var b, f []*ebiten.Image
		for c := range 2*hatSway + 1 {
			b, f = append(b, cell(worn, 2*c, r)), append(f, cell(worn, 2*c+1, r))
		}
		h.back, h.front = append(h.back, b), append(h.front, f)
	}
	for i := range 60 {
		h.fly = append(h.fly, cell(fly, i%10, i/10))
	}
	for i := range h.puffs {
		h.puffs[i] = hatPuff{img: ebiten.NewImage(hatSmokeW, hatSmokeH), t: -1}
	}
}

const hatSmokeW, hatSmokeH, hatSmokeUp = 104, 120, 78

var hatTest = os.Getenv("DEUS_HAT") != ""

func isHatDay(t time.Time) bool {
	return t.Month() == time.December && (t.Day() == 6 || t.Day() >= 24 && t.Day() <= 26)
}

// hatFits: the cat can do it with the hat on.
func hatFits(state string) bool {
	switch state {
	case "sit", "wave", "yawn", "wash", "sneeze", "ear", "butterfly":
		return true
	}
	return false
}

// hatHead is the place of the hat on the current frame of the strip.
func (p *Pet) hatHead() (q [3]int, ok bool) {
	f := p.hat.Pos[p.anim]
	if !hatFits(p.state) || p.frame >= len(f) {
		return
	}
	return f[p.frame], true
}

// headAt is the same place on the canvas, f = which way the cat looks.
func (p *Pet) headAt(q [3]int) (x, y, f float64) {
	sx, sy, a := p.spriteRect()
	if p.flip {
		return sx + float64(a.W-q[0]), sy + float64(q[1]), -1
	}
	return sx + float64(q[0]), sy + float64(q[1]), 1
}

// hatWorn: the hat can be seen on the head.
func (p *Pet) hatWorn() bool {
	h := &p.hat
	if _, ok := p.hatHead(); !ok {
		return false
	}
	switch h.state {
	case hatComing:
		return h.t >= puffCover
	case hatOn:
		return true
	case hatGoing:
		return h.t < puffCover
	case hatOff:
		return !h.leave && h.t >= h.lie+hatBack+puffCover
	}
	return false
}

func (h *hat) set(s hatState) { h.state, h.t = s, 0 }

// leaving: the cat only waits for the hat to go before it does the next thing.
func (h *hat) leaving() bool { return h.state == hatGoing || h.state == hatOff && h.leave }

// hatWaits is asked by next: the hat has to go before the cat starts something it cannot do in it.
func (p *Pet) hatWaits(state string) bool {
	h := &p.hat
	if h.state == hatNone || hatFits(state) {
		return false
	}
	switch h.state {
	case hatComing, hatOn:
		p.hatPuffHead()
		h.set(hatGoing)
	case hatOff:
		if !h.leave && h.t < h.lie+hatBack {
			h.leave = true
			h.lie = math.Min(h.lie, math.Max(h.t, h.fall+hatHop+0.1))
		} else if !h.leave { // already on its way back to the head
			p.hatPuffHead()
			h.set(hatGoing)
		}
	}
	p.dur = math.Min(p.dur, p.t) // ask again on every tick
	return true
}

// hatGone: now the cat can do what it was waiting for.
func (p *Pet) hatGone() {
	p.hat.set(hatNone)
	if len(p.queue) > 0 && !hatFits(p.queue[0]) && !p.menu.open {
		p.next()
	}
}

func (p *Pet) hatPuffHead() {
	if q, ok := p.hatHead(); ok {
		x, y, f := p.headAt(q)
		p.hat.smoke(0, x+4*f, y-11)
	}
}

func (h *hat) smoke(n int, x, y float64) {
	q := &h.puffs[n]
	q.t, q.x, q.y = 0, math.Round(x), math.Round(y)
}

// shift keeps the loose hat and the smoke in place when the canvas moves, see shiftArt.
func (h *hat) shift(d float64) {
	h.x -= d
	for i := range h.puffs {
		h.puffs[i].x -= d
	}
}

func (p *Pet) updateHat() {
	h := &p.hat
	h.t += dt
	for i := range h.puffs {
		if q := &h.puffs[i]; q.t >= 0 {
			if q.t += dt; q.t >= puffLife {
				q.t = -1
			}
		}
	}
	if h.state == hatNone {
		if p.state == "sit" && p.t > hatDelay && len(p.queue) == 0 && (hatTest || isHatDay(time.Now())) {
			p.hatPuffHead()
			h.set(hatComing)
			h.tip, h.v, h.known = 0, 0, false
		}
		return
	}
	q, ok := p.hatHead()
	if !ok { // the cat was picked up with the mouse
		if h.state == hatOff || h.state == hatGoing {
			h.puffs[1].t = -1
		}
		h.set(hatNone)
		return
	}
	switch h.state {
	case hatComing:
		if h.t > hatLeave {
			h.set(hatOn)
		}
	case hatOn:
		if !hatTest && !isHatDay(time.Now()) { // midnight has just passed
			p.hatPuffHead()
			h.set(hatGoing)
		}
	case hatGoing:
		if h.t > hatLeave {
			p.hatGone()
			return
		}
	case hatOff:
		if h.t >= h.lie && !h.gone {
			h.gone = true
			x, _, _, _ := h.flight(h.lie)
			h.smoke(1, x+5*h.f, giftFloor-13)
		}
		if h.leave {
			if h.t > h.lie+hatLeave {
				p.hatGone()
				return
			}
		} else if was := h.t - dt; was < h.lie+hatBack && h.t >= h.lie+hatBack {
			p.hatPuffHead()
			h.tip, h.v, h.known = 0, 0, false
		} else if h.t > h.lie+hatBack+hatLeave {
			h.set(hatOn)
		}
	}
	// the tip stays behind when the head moves
	a := p.anims[p.anim]
	x, y := float64(q[0]-a.W/2-a.In), float64(q[1]-a.H)
	if h.known {
		h.v += (y-h.hy)*1.5 - (x-h.hx)*3
	}
	h.hx, h.hy, h.known = x, y, true
	h.v -= (h.tip*90 + h.v*7) * dt
	h.tip = math.Max(-hatSway, math.Min(hatSway, h.tip+h.v*dt*1.2))
}

// blowHat is called at the moment of the sneeze.
func (p *Pet) blowHat() {
	h := &p.hat
	q, ok := p.hatHead()
	if !ok || h.state != hatOn && h.state != hatComing {
		return
	}
	x, y, f := p.headAt(q)
	h.set(hatOff)
	h.deg, h.f, h.leave, h.gone, h.lie = 6, f, false, false, hatLie
	a := h.deg * math.Pi / 180
	h.x, h.y = x+f*hatMid*math.Sin(a), y-hatMid*math.Cos(a)
	low := hatLow - h.y
	h.fall = (-hatVY + math.Sqrt(hatVY*hatVY+2*hatG*low)) / hatG
	// it has to land on the screen, also when the cat sits in the corner
	x0, _, x1, _ := usable()
	left := (math.Max(x0, float64(p.actX)) - p.baseX) / p.scale()
	right := (math.Min(x1, float64(p.actX+p.winW)) - p.baseX) / p.scale()
	room := right - 20 - h.x
	if f < 0 {
		room = h.x - left - 20
	}
	h.vx = (math.Max(14, math.Min(hatVX*h.fall+3, room)) - 3) / h.fall
}

// hatLow is where the middle of the hat is when it stands on the floor.
const hatLow = giftFloor - 4 - hatMid

// flight: the middle of the fur, the turn (degrees) and the sway of the tip, t s after the sneeze.
func (h *hat) flight(t float64) (x, y, deg, sway float64) {
	if t < h.fall {
		u := t / h.fall
		x, y = h.vx*t, h.y+hatVY*t+hatG*t*t/2
		deg = h.deg + (360-h.deg)*math.Pow(u, 0.9)
	} else {
		r := t - h.fall
		k := math.Min(1, r/hatHop)
		x, y = h.vx*h.fall+3*k, hatLow-20*k*(1-k)
		sway = hatSway * math.Exp(-3.2*r) * math.Cos(r*15)
	}
	a := deg * math.Pi / 180
	return h.x + h.f*(x-hatMid*math.Sin(a)), y + hatMid*math.Cos(a), deg, sway
}

func hatTip(v float64) int { return int(math.Round(v)) + hatSway }

// drawWorn draws the cat in the hat; geo puts a picture of the strip on the screen.
func (p *Pet) drawWorn(dst layer, img *ebiten.Image, op *ebiten.DrawImageOptions) {
	q, _ := p.hatHead()
	o := &ebiten.DrawImageOptions{}
	o.GeoM.Translate(float64(q[0]-hatX), float64(q[1]-hatY))
	o.GeoM.Concat(op.GeoM)
	c := hatTip(p.hat.tip)
	dst.DrawImage(p.hat.back[q[2]][c], o)
	dst.DrawImage(img, op)
	dst.DrawImage(p.hat.front[q[2]][c], o)
}

// drawHat draws the hat that has been blown off, and the smoke.
func (p *Pet) drawHat(dst layer, ox, oy, px float64) {
	h := &p.hat
	put := artDrawer(dst, ox, oy, px)
	if h.state == hatOff && h.t < h.lie+puffCover {
		x, y, deg, sway := h.flight(h.t)
		x = math.Round(x) - h.f*hatX
		if h.t < h.fall {
			put(h.fly[int(math.Round(deg/6))%60], x, y-hatY, h.f, 1, 1)
		} else {
			c := hatTip(sway)
			put(h.back[h.Level][c], x, y-hatY, h.f, 1, 1)
			put(h.front[h.Level][c], x, y-hatY, h.f, 1, 1)
		}
	}
	for i := range h.puffs {
		q := &h.puffs[i]
		x0, y0 := q.x-hatSmokeW/2, q.y-hatSmokeUp
		if q.t >= 0 && paintPuff(q.img, h.Puffs[i], q.x, q.y, x0, y0, q.t) {
			put(q.img, x0, y0, 1, 1, puffAlpha(q.t))
		}
	}
}
