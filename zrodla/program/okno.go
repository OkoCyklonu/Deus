package main

import (
	"math"
	"os"
)

// When a program opens a window (or one comes back from the taskbar), the cat sometimes turns its
// back to us and looks that way: to the left or to the right. With the window right above it (or when nobody knows where it
// is) it looks towards the middle of the screen. It learns only that there is a new window and
// where, never whose or what is in it. The systems are asked in okno_linux.go and
// okno_windows.go. For testing: DEUS_LOOK=1 (every time).

const (
	windowsEvery = 0.7   // s between looks
	windowsRest  = 600.0 // s: after turning round it does not care for at least that long
	windowsLate  = 15.0  // s: when busy it finishes first, but later than that the window is old news
	turnFrom     = 2     // frame of "odwraca" to begin with when the cat turns the other way, see turnRound
)

var lookTest = os.Getenv("DEUS_LOOK") != ""

type newWindow struct {
	look  float64
	known map[uintptr]bool // nil until the first look
	id    uintptr          // the cat is about to look at this one
	in    float64          // s until then; 0 = nothing to look at
	late  float64          // s until it gives up
	wait  float64          // s until it may care again
	stale bool             // it has not looked for a while: what is new since then is old news
}

// opened compares the windows with those of the last look. Many at once is not somebody opening
// a program but, for example, another virtual desktop.
func (n *newWindow) opened(now map[uintptr]bool) (id uintptr, ok bool) {
	was, count := n.known, 0
	n.known = make(map[uintptr]bool, len(now))
	for w, here := range now {
		n.known[w] = here || was[w]
		if here && !was[w] {
			id = w
			count++
		}
	}
	return id, was != nil && count == 1
}

func (p *Pet) updateWindows() {
	n := &p.window
	n.wait -= dt
	if n.wait > 0 {
		n.stale = true // no need to ask the system
	} else if n.look -= dt; n.look <= 0 {
		n.look = windowsEvery
		if now, ok := openWindows(); ok {
			id, ok := n.opened(now)
			if n.stale {
				n.stale, ok = false, false
			}
			if ok && (lookTest || p.dice.Float64() < 0.35+0.3*p.curious) {
				n.id, n.in, n.late = id, p.rnd(0.3, 0.9), windowsLate // by then the window has found its place
			}
		}
	}
	if n.in <= 0 {
		return
	}
	if n.in -= dt; n.in > 0 {
		return
	}
	if n.late -= dt; n.late > 0 && !p.canLook() {
		n.in = dt // busy: try again in a moment
		return
	}
	n.in = 0
	far, where, ok := windowSide(n.id)
	if !ok || !p.canLook() {
		return
	}
	n.wait = windowsRest
	if lookTest {
		n.wait = 0
	}
	add(&p.curious, -0.3)
	p.turnTo = p.sideOf(far, where)
	p.do("back", "sit")
}

// canLook: what the cat breaks off for a new window. It does not wake up for it, except when it is
// showing everything it can do.
func (p *Pet) canLook() bool {
	switch p.state {
	case "sit", "lie", "read", "walk", "float":
	case "sleep":
		if !p.show() && !lookTest {
			return false
		}
	default:
		return false
	}
	return !p.heartDue && p.company.greet == 0 && p.canGreet()
}

// sideOf: -1 = look to the left, 1 = to the right. far is how far to the right of the cat's own
// window the middle of the new one is (physical pixels).
func (p *Pet) sideOf(far float64, where bool) float64 {
	far = far/dsf() - float64(p.slack)
	if !where || math.Abs(far) < p.baseW()/2 {
		x0, _, x1, _ := usable()
		far = (x0+x1)/2 - (p.baseX + p.baseW()/2)
	}
	return math.Copysign(1, far)
}

// turnRound: "odwraca" goes through the left side, and through the right one when mirrored. Its
// first pictures look the other way, so a cat that has to be mirrored begins with the one where
// the head and the tail are on the same side as when it sat.
func (p *Pet) turnRound() {
	if flip := p.turnTo > 0; p.turnTo != 0 && flip != p.flip {
		p.flip = flip
		p.frame = turnFrom
	}
	p.turnTo = 0
}
