package main

import (
	"math"
	"os"
	"time"
)

// Needs give the cat its reasons. Each is a hidden number from 0 to 1 that grows slowly and goes
// down when the cat does something about it; the strongest ones decide what it feels like doing,
// with some chance left (weights). Nothing ever shows them: they can only be guessed from what
// the cat does. "Tempo" makes them go faster or slower, "pokaz" leaves them alone.

type needs struct {
	sleepy  float64 // grows by itself, much faster at night, and a little from running about
	bored   float64 // grows while nothing happens
	curious float64 // grows slowly all the time
	untidy  float64 // the fur: after sleep, being carried and sneezing
	lonely  float64 // set when somebody comes back, see powitanie.go; passes with company
}

// minutes it takes a need to grow from 0 to 1 at the normal tempo
const (
	sleepyIn  = 24.0
	nightIn   = 3.0 // sleepiness in the middle of the night
	boredIn   = 5.0
	curiousIn = 8.0
	untidyIn  = 20.0
)

// nightSleep: how many times longer the cat sleeps in the middle of the night.
const nightSleep = 3.0

// nightAt says how much of a night it is, 0-1: it begins at 21:00, is deepest from 23:00 to
// 6:00 and is over by 8:00. For testing: DEUS_NIGHT=1 (always night).
func nightAt(t time.Time) float64 {
	if nightTest {
		return 1
	}
	h := float64(t.Hour()) + float64(t.Minute())/60
	switch {
	case h >= 23 || h < 6:
		return 1
	case h >= 21:
		return 0.3 + 0.7*(h-21)/2
	case h < 8:
		return (8 - h) / 2
	}
	return 0
}

var nightTest = os.Getenv("DEUS_NIGHT") != ""

func add(need *float64, d float64) { *need = math.Max(0, math.Min(1, *need+d)) }

// grow: s seconds have passed in the given state.
func (n *needs) grow(state string, s, night float64) {
	m := s / 60
	if state == "sleep" {
		add(&n.sleepy, -m/(1.3*(1+(nightSleep-1)*night)))
		return
	}
	add(&n.sleepy, m*((1-night)/sleepyIn+night/nightIn))
	switch state {
	case "sit", "lie", "back":
		add(&n.bored, m/boredIn)
	case "read":
		add(&n.bored, m/boredIn/2)
	}
	add(&n.curious, m/curiousIn)
	add(&n.lonely, -m/15)
	add(&n.untidy, m/untidyIn)
}

// feel: the cat begins something that changes how it feels.
func (n *needs) feel(state string) {
	switch state {
	case "wake":
		add(&n.untidy, 0.35)
	case "drag":
		add(&n.untidy, 0.5)
		add(&n.bored, -0.3)
	case "sneeze":
		add(&n.untidy, 0.25)
	case "wash":
		n.untidy = 0
	case "walk":
		add(&n.bored, -0.35)
		add(&n.sleepy, 0.02)
	case "float":
		add(&n.bored, -0.3)
	case "peek":
		add(&n.bored, -0.4)
		add(&n.curious, -0.3)
	case "butterfly":
		add(&n.bored, -0.5)
		add(&n.curious, -0.2)
		add(&n.sleepy, 0.04)
	case "pounce":
		add(&n.bored, -0.5)
		add(&n.sleepy, 0.05)
	case "read":
		add(&n.curious, -0.7)
	case "ear":
		add(&n.curious, -0.1)
	case "pet":
		add(&n.bored, -0.2)
	case "wave": // somebody has just clicked it
		add(&n.bored, -0.2)
		add(&n.lonely, -0.25)
	}
}

type option struct {
	state  string
	weight float64
}

// weights: how much the cat feels like doing each thing now.
func (n *needs) weights() []option {
	s, b, c, u := n.sleepy*n.sleepy, n.bored*n.bored, n.curious*n.curious, n.untidy*n.untidy
	fresh := 1 - 0.8*s // a sleepy cat does not run about
	return []option{
		{"sit", 24},
		{"lie", 9 + 16*s},
		{"read", (5 + 36*c) * fresh},
		{"back", 4 + 6*c},
		{"walk", (9 + 52*b) * fresh},
		{"float", (4 + 10*b) * fresh},
		{"peek", (2 + 10*b + 4*c) * fresh},
		{"stretch", 5 + 5*s},
		{"yawn", 1 + 22*s},
		{"wash", 3 + 45*u},
		{"sleep", 0.5 + 130*s*s},
		{"ear", (9 + 12*c) * fresh},
		{"sneeze", 2.5},
		{"butterfly", (3 + 12*b + 4*c) * fresh},
		{"pounce", (2 + 10*b) * fresh},
		{"wave", 40 * n.lonely * n.lonely}, // still glad that you are back
	}
}
