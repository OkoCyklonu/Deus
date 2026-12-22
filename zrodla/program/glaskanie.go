package main

import (
	"encoding/json"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Petting: when the cursor strokes the head of the sitting cat, the cat shuts its eyes, lays its
// ears flat, lifts its chin and leans its head towards the hand, wherever it goes. No click is
// needed. A cat that lies, reads or walks sits up first; a sleeping one is left alone. The
// pictures and the numbers come from zrodla/grafika/probka_glaskania.py ("zasoby"), where the
// same behaviour can be tried out in a browser.
//
// The strip has the way in first (petIn frames) and then the head from far left to far right.
// The tail is separate and goes on waving as on the sitting cat.

const (
	petIn    = 8
	petFrame = 0.07  // s for one frame of the way in and out
	petQuick = 0.035 // the same when the cat has something else to do
	petKeep  = 0.8   // s of bliss after the hand has gone
	petWait  = 2.5   // s the cat waits for the hand after it had to sit up first
	petTouch = 0.15  // s on the head before it counts: the cursor may only be passing by
	petRise  = 0.6   // the same for a cat that would have to sit up
	petHeart = 9.0   // s between the hearts
	petStill = 6.0   // s of a hand that does not move: it is only a cursor left lying there
)

type petting struct {
	Left  int       `json:"left"`  // how many places of the head there are to the left of the middle
	Heads []float64 `json:"heads"` // the middle of the head in each, on the strip
	HeadY float64   `json:"headY"`
	Tail  [2]int    `json:"tail"` // where the strip of the tail goes
	tail  []*ebiten.Image

	known        bool    // the cursor was somewhere a moment ago:
	x, y         float64 // canvas art px
	wx, wy       float64 // the same on the screen, so that a walking cat does not count as a stroke
	inside, path float64 // for how long it has been on the head and how far it went there
	still        float64 // s since it moved

	joy   float64 // 0 = just sits, petIn = the way in is over
	lean  float64 // where the head is going, in places from the middle
	level int     // the place where it is seen
	since float64 // s without the hand
	heart float64 // s until the next one
	leave bool    // something else is waiting
	tailF int
	tailT float64
}

func (h *petting) load() {
	raw, err := readAsset("glaszcze.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, h); err != nil {
		panic(err)
	}
	h.tail = loadStrip("glaszcze_ogon.png", 8)
}

// petted: the hand is on the cat and it likes it.
func (h *petting) petted() bool { return h.since < petKeep && !h.leave }

// strokes watches the cursor (DIP of the window): whether it is on the head and how it moves there.
func (p *Pet) strokes(mx, my float64) {
	h := &p.pet
	ox, oy := p.canvasOrigin()
	x, y := (mx-ox)/p.scale(), (my-oy)/p.scale()
	wx, wy := (float64(p.actX)+mx)/p.scale(), (float64(p.actY)+my)/p.scale()
	d := math.Hypot(wx-h.wx, wy-h.wy)
	if !h.known {
		d = 0
	}
	h.x, h.y, h.wx, h.wy, h.known = x, y, wx, wy, true
	if h.still += dt; d > 0.2 {
		h.still = 0
	}
	if !p.onHead(mx, my) {
		h.inside, h.path = 0, 0
		return
	}
	h.inside += dt
	h.path += d
}

// handOff: whatever the hand has done so far does not count.
func (h *petting) handOff() { h.inside, h.path, h.known = 0, 0, false }

// handOn: it is on the head and alive.
func (h *petting) handOn() bool { return h.inside > 0 && h.still < petStill }

// onHead: the cursor is on the head, or at least on the cat when its head is not where the
// sitting cat has it. A hand that is already there is not lost easily.
func (p *Pet) onHead(mx, my float64) bool {
	h := &p.pet
	sx, sy, a := p.spriteRect()
	switch p.state {
	case "pet":
		x := h.x - sx
		if p.flip {
			x = float64(a.W) - x
		}
		rx, ry := 30.0, 27.0
		if h.petted() {
			rx, ry = 46, 38
		}
		return math.Pow((x-h.Heads[h.Left+h.level])/rx, 2)+math.Pow((h.y-sy-h.HeadY)/ry, 2) < 1
	case "sit":
		x := h.x - sx - float64(a.W)/2 - p.sitHead()
		return math.Pow(x/30, 2)+math.Pow((h.y-sy-h.HeadY)/27, 2) < 1
	}
	return p.hitCat(mx, my)
}

// sitHead is how far the head of the sitting cat is from the middle of its strip.
func (p *Pet) sitHead() float64 {
	h, a := &p.pet, p.anims["siedzi"]
	d := h.Heads[h.Left] - float64(h.Tail[0]) - float64(a.W)/2
	if p.flip {
		return -d
	}
	return d
}

// canPet: the cat has time for it.
func (p *Pet) canPet() bool {
	switch p.state {
	case "sit", "lie", "read", "back", "walk":
	default:
		return false
	}
	return len(p.queue) == 0 && !p.menu.open && !p.pressed && !p.fire.on && !p.giftDue() && !p.hidden &&
		p.hat.state != hatOff && !(p.leaf.on && p.leaf.held)
}

// lookForHand is called on every tick with the place of the cursor.
func (p *Pet) lookForHand(mx, my float64) {
	h := &p.pet
	p.strokes(mx, my)
	if p.state == "pet" || !p.canPet() || h.still > 0.1 {
		return
	}
	if p.state == "sit" && h.inside > petTouch && h.path > 3 || h.inside > petRise && h.path > 15 {
		p.do("pet", "sit")
		if p.state != "pet" { // it takes a moment, the hand may not be there exactly when it is ready
			h.since = petKeep - petWait
		}
	}
}

// startPet: the state begins.
func (p *Pet) startPet() {
	h := &p.pet
	h.joy, h.lean, h.level, h.leave = 0, 0, 0, false
	h.since = math.Min(h.since, 0)
	h.heart = 0.6
	p.dur = math.Inf(1)
}

// updatePet moves the head; hand = false when it cannot be petted now (the menu is open).
func (p *Pet) updatePet(hand bool) {
	h := &p.pet
	a := p.anims["siedzi"]
	if h.tailT += dt; h.tailT >= a.Hold(h.tailF) {
		h.tailT -= a.Hold(h.tailF)
		h.tailF = (h.tailF + 1) % a.Frames
	}
	if h.since += dt; hand && h.handOn() && !h.leave {
		h.since = 0
	}
	right := len(h.Heads) - 1 - h.Left
	goal := 0.0
	if h.joy >= petIn && h.petted() && (h.handOn() || h.since > 0 && h.since < 0.25) {
		sx, _, b := p.spriteRect()
		x := h.x - sx
		if p.flip {
			x = float64(b.W) - x
		}
		if x -= h.Heads[h.Left]; x < 0 {
			goal = x * float64(h.Left) / 19
		} else {
			goal = x * float64(right) / 23
		}
		goal = math.Max(-float64(h.Left), math.Min(float64(right), goal)) + 0.6*math.Sin(p.t*2.4) // rubs a little by itself
	}
	most := 26 * dt // no place of the head is left out
	h.lean += math.Max(-most, math.Min(most, (goal-h.lean)*(1-math.Exp(-9*dt))))
	if math.Abs(h.lean-float64(h.level)) > 0.6 { // some reserve, so that it does not shake between two pictures
		h.level = max(-h.Left, min(right, int(math.Round(h.lean))))
	}
	switch {
	case h.petted():
		h.joy = math.Min(petIn, h.joy+dt/petFrame)
	case h.level == 0:
		one := petFrame
		if h.leave {
			one = petQuick
		}
		h.joy = math.Max(0, h.joy-dt/one)
	}
	if h.joy >= petIn {
		p.frame = petIn + h.Left + h.level
		if h.heart -= dt; h.heart <= 0 && h.petted() {
			h.heart = petHeart
			p.spawnHeart()
			add(&p.bored, -0.1)
			add(&p.lonely, -0.25)
		}
	} else {
		p.frame = int(h.joy)
	}
}

// over: the cat sits as usual again.
func (h *petting) over() bool { return !h.petted() && h.joy <= 0 }

// afterPet lets the tail go on from where it was.
func (p *Pet) afterPet() {
	p.pet.handOff() // it has to be stroked again
	if p.state == "sit" {
		p.frame, p.frameT = p.pet.tailF, p.pet.tailT
	}
}

// drawTail draws what is under the cat being petted; op puts its strip on the screen.
func (p *Pet) drawTail(dst layer, op *ebiten.DrawImageOptions) {
	h := &p.pet
	o := &ebiten.DrawImageOptions{}
	o.GeoM.Translate(float64(h.Tail[0]), float64(h.Tail[1]))
	o.GeoM.Concat(op.GeoM)
	dst.DrawImage(h.tail[h.tailF], o)
}
