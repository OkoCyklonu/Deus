package main

import (
	"math"
	"math/rand"
)

// The brain decides what the cat does, for how long and in what order. It knows nothing about
// windows, pictures and the mouse: the body (pet.go) tells it how the time goes (tick) and what
// is around (around), and plays what is in the queue. So a whole day can be tried out in a
// moment, see mozg_test.go.

// dice is where the brain takes its chances from; tests give it their own.
type dice interface {
	Float64() float64
	Intn(n int) int
	Shuffle(n int, swap func(i, j int))
}

type brain struct {
	dice  dice
	tempo int // index into paces

	state    string
	t, dur   float64  // since the state began; how long it is meant to last
	queue    []string // states to play next, see plan
	lastPick string
	homing   bool     // the next walk leads to the favourite place
	there    string   // what it is going to do when it gets there
	bag      []string // what is left to show, see nextShown

	needs         // see potrzeby.go
	night float64 // how much of a night it is, or how surely nobody is there; the body keeps it up to date
}

// around is what the brain has to know about the world.
type around struct {
	present bool // the birthday present is due
	fire    bool // the fireworks are on
	pounce  bool // there is room ahead for a jump
	away    bool // it is not at its favourite place, see miejsce.go
}

func newBrain(tempo int) *brain {
	b := &brain{tempo: tempo, dice: rand.New(rand.NewSource(rand.Int63()))}
	b.needs = needs{sleepy: b.rnd(0, 0.5), bored: b.rnd(0.2, 0.6), curious: b.rnd(0.2, 0.8), untidy: b.rnd(0, 0.6)}
	return b
}

func (b *brain) rnd(from, to float64) float64 { return from + b.dice.Float64()*(to-from) }

// tick: s seconds have passed.
func (b *brain) tick(s float64) {
	b.t += s
	if !b.show() {
		b.grow(b.state, s/b.pace().rest, b.night)
	}
}

// begin enters a state at once, forgets the queue and settles how long the state will last.
// States that play a strip once end with it; 60 s is only a safety limit.
func (b *brain) begin(s string) {
	b.queue = nil
	b.state, b.t, b.dur = s, 0, 60
	if !b.show() {
		b.feel(s)
	}
	switch s {
	case "sit":
		b.dur = b.rest(7, 15)
		if b.show() {
			b.dur = b.rnd(1.5, 3) // a breath between two numbers
		}
	case "lie":
		b.dur = b.rest(12, 24)
	case "read":
		b.dur = b.rest(14, 28)
	case "watch":
		b.dur = b.rnd(9, 18)
	case "back":
		b.dur = b.rest(6, 12)
	case "sleep":
		b.dur = b.rest(45, 100)
		if !b.show() {
			b.dur *= 1 + (nightSleep-1)*b.night
		}
	case "float":
		b.dur = b.rest(7, 12)
	case "peek":
		b.dur = 120
	case "drop":
		b.dur = 15
	}
}

// plan fills the queue with the given states and all the transitions between them.
func (b *brain) plan(states ...string) {
	var q []string
	at := posture(b.state)
	if b.state == "walk" {
		q = append(q, "stop")
	}
	for _, s := range states {
		if s == "sleep" && at != asleep && !b.show() && b.state != "yawn" && b.dice.Float64() < 0.75 {
			q = append(q, path(at, sitting)...)
			at = sitting
			q = append(q, "yawn")
		}
		q = append(q, path(at, posture(s))...)
		q = append(q, s)
		at = posture(s)
	}
	b.queue = q
}

// choose picks the next activity.
func (b *brain) choose(w around) []string {
	there := b.there
	b.there, b.homing = "", false
	if w.present { // midnight has just passed
		return []string{"present"}
	}
	if w.fire {
		if b.state == "watch" && b.dice.Float64() < 0.25 {
			return []string{"wave", "watch"} // turns round for it
		}
		return []string{"watch"}
	}
	if b.show() {
		if b.state != "sit" {
			return []string{"sit"}
		}
		return []string{b.nextShown(w.pounce)}
	}
	if there != "" && b.state == "walk" {
		return []string{there}
	}
	opts := b.weights()
	for i, o := range opts {
		switch o.state {
		case "sit", "lie", "read", "back", "sleep", "float":
		case "pounce":
			if !w.pounce {
				opts[i].weight = 0
			}
			fallthrough
		default:
			opts[i].weight *= b.pace().active
		}
	}
	total := 0.0
	for _, o := range opts {
		if o.state != b.lastPick {
			total += o.weight
		}
	}
	r := b.dice.Float64() * total
	for _, o := range opts {
		if o.state == b.lastPick {
			continue
		}
		if r -= o.weight; r < 0 {
			b.lastPick = o.state
			if w.away && b.dice.Float64() < homeFirst[o.state] {
				b.homing = true
				if o.state != "walk" {
					b.there = o.state
				}
				return []string{"walk"}
			}
			return []string{o.state}
		}
	}
	return []string{"sit"}
}

// chooseGame: chase a butterfly, or stalk and pounce when there is room for it.
func (b *brain) chooseGame(pounce bool) string {
	if pounce && b.dice.Float64() < 0.5 {
		return "pounce"
	}
	return "butterfly"
}

// changeTempo also stretches or shortens what is left of the current rest.
func (b *brain) changeTempo(i int) {
	k := paces[i].rest / b.pace().rest
	b.tempo = i
	switch b.state {
	case "sit", "lie", "read", "back", "sleep", "float":
		// the last moments are for landing softly, leave them alone
		if left := b.dur - b.t; left > sleepLift {
			left = math.Max(sleepLift, left*k)
			if b.show() {
				left = math.Min(left, 4)
			}
			b.dur = b.t + left
		}
	}
}

// pace says how lively the cat is. Only resting (sitting, lying, reading, sleeping...)
// takes more or less time; a sneeze always lasts the same, but comes more or less often.
type pace struct {
	rest   float64 // multiplies the time spent in one resting state
	active float64 // multiplies the chance of picking something lively
}

const paceNormal = 1

var paces = []pace{{2.5, 0.6}, {1, 1}, {0.45, 1.4}, {0.25, 1}} // calm, normal, lively, show

func (b *brain) pace() pace { return paces[b.tempo] }

// show: the cat goes through everything it can do, with short breaks in between.
func (b *brain) show() bool { return b.tempo == 3 }

// rest draws the length of a resting state.
func (b *brain) rest(from, to float64) float64 {
	if b.show() {
		return b.rnd(4, 6)
	}
	return b.rnd(from, to) * b.pace().rest
}

// nextShown takes the next activity out of a shuffled bag, so that nothing
// comes again before everything else has been shown.
func (b *brain) nextShown(pounce bool) string {
	for {
		if len(b.bag) == 0 {
			b.bag = []string{"lie", "read", "back", "sleep", "walk", "float", "peek", "stretch", "yawn", "wash",
				"ear", "sneeze", "butterfly", "pounce", "wave"}
			b.dice.Shuffle(len(b.bag), func(i, j int) { b.bag[i], b.bag[j] = b.bag[j], b.bag[i] })
			if b.bag[0] == b.lastPick {
				b.bag = append(b.bag[1:], b.bag[0])
			}
		}
		s := b.bag[0]
		b.bag = b.bag[1:]
		if s == "pounce" && !pounce {
			continue
		}
		b.lastPick = s
		return s
	}
}

// stripOf is the animation of every state that has one of its own.
var stripOf = map[string]string{
	"sit":       "siedzi",
	"lie":       "lezy",
	"read":      "czyta",
	"watch":     "tylem",
	"back":      "tylem",
	"sleep":     "spi",
	"wave":      "macha",
	"pet":       "glaszcze",
	"walk":      "idzie",
	"stretch":   "przeciaga",
	"yawn":      "ziewa",
	"wash":      "myje",
	"sneeze":    "kicha",
	"ear":       "ucho",
	"butterfly": "motyl",
	"pounce":    "skacze",
	"standup":   "wstaje",
	"sitdown":   "siada",
	"doze":      "zasypia",
	"wake":      "budzi",
	"stop":      "staje",
	"liedown":   "kladzie",
	"getup":     "podnosi",
	"takebook":  "ksiazka",
	"putbook":   "odklada",
	"turnaway":  "odwraca",
	"turnback":  "wraca",
	"liftoff":   "wzlatuje",
	"land":      "laduje",
	"float":     "lewituje",
	"peek":      "idzie",
	"drag":      "lewituje",
}

// ---- postures and transitions
//
// Sitting is the hub: every other posture has a way in from it and a way out
// back to it. To get from one state to another the cat plays these transitions,
// so any state can be requested at any time with p.do("state", ...).

const (
	sitting = iota
	standing
	asleep
	lying
	reading
	backwards
	floating
)

var (
	wayIn = map[int]string{standing: "standup", asleep: "doze", lying: "liedown",
		reading: "takebook", backwards: "turnaway", floating: "liftoff"}
	wayOut = map[int]string{standing: "sitdown", asleep: "wake", lying: "getup",
		reading: "putbook", backwards: "turnback", floating: "land"}
)

// posture in which the state ends
func posture(state string) int {
	switch state {
	case "walk", "peek", "stretch", "pounce", "stop", "drop":
		return standing
	case "sleep":
		return asleep
	case "lie":
		return lying
	case "read":
		return reading
	case "back", "watch":
		return backwards
	case "float", "drag":
		return floating
	}
	for k, v := range wayIn {
		if v == state {
			return k
		}
	}
	return sitting // sit, wave, pet, yawn, wash, sneeze, ear, butterfly and every way out
}

func transition(state string) bool {
	if state == "stop" {
		return true
	}
	for k := range wayIn {
		if state == wayIn[k] || state == wayOut[k] {
			return true
		}
	}
	return false
}

func path(from, to int) (q []string) {
	if from == to {
		return nil
	}
	if from != sitting {
		q = append(q, wayOut[from])
	}
	if to != sitting {
		q = append(q, wayIn[to])
	}
	return q
}
