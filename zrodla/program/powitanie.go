package main

import (
	"math"
	"os"
	"strconv"
)

// The cat knows whether somebody is there: the system says for how long nobody has touched the
// mouse or the keyboard (idleTime in platform_*.go; never which key it was). When nobody is, it
// mostly sleeps, and when somebody comes back it is glad: a little after half an hour, a lot
// after eight. The time is kept on the disk too, so it also greets after the computer was off.
// For testing: DEUS_GREET=1 or 9 (starts as after so many hours).

const (
	missAfter = 30 * 60       // s
	missMuch  = 8 * 3600      // s
	leftAlone = 5 * 60        // s without a touch: nobody is there
	greetFor  = 10 * 60.0     // s: later it is too late to greet
	seenEvery = int64(5 * 60) // s between savings
)

type company struct {
	poll  float64 // s until we ask the system again
	idle  float64 // s since the last touch
	known bool    // Seen has been compared with the time of the start
	saved int64   // the value of Seen on the disk

	greet float64 // s of the absence the cat is going to greet after; 0 = no greeting
	t     float64 // s since the return
	ask   float64 // s until it asks again whether a film is on
	joy   int     // hearts still to come
	joyIn float64
}

func (p *Pet) updateCompany() {
	c := &p.company
	if c.poll -= dt; c.poll <= 0 {
		c.poll = 1
		p.lookForSomebody()
	}
	if c.joy > 0 {
		if p.state != "wave" {
			c.joyIn = 0
		} else if c.joyIn -= dt; c.joyIn <= 0 {
			c.joy--
			c.joyIn = 0.45
			p.spawnHeart()
			p.parts[len(p.parts)-1].x += math.Round(rnd(-9, 9))
		}
	}
	if c.greet == 0 {
		return
	}
	if c.t += dt; c.t > greetFor {
		c.greet = 0
	} else if c.ask -= dt; c.t > 2 && c.ask <= 0 && !p.hidden && p.canGreet() {
		if c.ask = 1; !busyFullscreen() {
			p.greetOwner()
		}
	}
}

func (p *Pet) lookForSomebody() {
	c := &p.company
	now := clock().Unix()
	idle, ok := idleTime()
	if !ok {
		idle = 0 // cannot be told: as long as the cat runs, somebody may be there
	}
	c.idle = idle
	touched := now - int64(idle)
	if !c.known {
		c.known = true
		touched = now // somebody has just switched it on
		if h, err := strconv.ParseFloat(os.Getenv("DEUS_GREET"), 64); err == nil {
			p.cfg.Seen = now - int64(h*3600)
		}
	}
	if gap := touched - p.cfg.Seen; p.cfg.Seen > 0 && gap >= missAfter {
		c.greet, c.t = float64(gap), 0
		p.lonely = math.Min(1, float64(gap)/missMuch)
	}
	if touched > p.cfg.Seen || p.cfg.Seen > now { // or the clock was wrong
		p.cfg.Seen = touched
	}
	if d := p.cfg.Seen - c.saved; d >= seenEvery || d < 0 {
		c.saved = p.cfg.Seen
		saveConfig(p.cfg)
	}
}

// alone is 0-1: how sure the cat is that nobody is there.
func (c *company) alone() float64 {
	return math.Max(0, math.Min(1, (c.idle-leftAlone)/600))
}

func (p *Pet) canGreet() bool {
	switch p.state {
	case "present", "drag", "peek", "watch", "drop", "pet":
		return false
	}
	return !p.menu.open && !p.pressed && !p.fire.on && !p.giftDue() && !p.water.up
}

func (p *Pet) greetOwner() {
	c := &p.company
	much := c.greet >= missMuch
	c.greet = 0
	switch {
	case !much:
		c.joy = 1
		p.do("ear", "wave", "sit")
	case p.roomAhead(pounceArt):
		c.joy = 6
		p.do("ear", "wave", "pounce", "wave", "sit")
	default:
		c.joy = 6
		p.do("ear", "wave", "butterfly", "wave", "sit")
	}
	c.joyIn = 0
}
