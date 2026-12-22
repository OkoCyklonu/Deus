package main

import (
	"math/rand"
	"testing"
	"time"
)

// The whole cat (without drawing) lives through ordinary days and holidays while somebody clicks
// it, drags it and changes its size. It must not get stuck, leave the screen or miss a holiday.
// Needs an X display on Linux and must not run on the real config: see testy.sh.
func TestLife(t *testing.T) {
	old := clock
	defer func() { clock = old }()
	for _, c := range []struct {
		name, start       string
		hours             float64
		tempo             int
		poked             bool
		hat, fire, opened bool // what has to happen
	}{
		{name: "calm", start: "2026-11-10 10:00", hours: 24, tempo: 0, poked: true},
		{name: "normal, left alone", start: "2026-11-10 10:00", hours: 24, tempo: 1},
		{name: "normal", start: "2026-11-10 10:00", hours: 24, tempo: 1, poked: true},
		{name: "lively", start: "2026-11-10 10:00", hours: 24, tempo: 2, poked: true},
		{name: "show", start: "2026-11-10 10:00", hours: 12, tempo: 3, poked: true},
		{name: "Christmas", start: "2026-12-23 23:00", hours: 76, tempo: 1, poked: true, hat: true},
		{name: "New Year", start: "2026-12-31 23:50", hours: 1, tempo: 1, poked: true, fire: true},
		{name: "New Year, switched on late", start: "2027-01-01 11:00", hours: 1, tempo: 1, fire: true},
		{name: "birthday", start: "2027-03-05 23:30", hours: 24, tempo: 1, poked: true, opened: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			start, err := time.ParseInLocation("2006-01-02 15:04", c.start, time.Local)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			clock = func() time.Time { return start.Add(time.Duration(float64(n) * dt * float64(time.Second))) }
			who := rand.New(rand.NewSource(1))
			p := NewPet()
			p.cfg = Config{Scale: 2, X: -1, Pace: c.tempo}
			p.tempo, p.tall = c.tempo, true
			p.dice = rand.New(rand.NewSource(1))
			p.setState("sit")
			p.place()

			var hat, fire, opened bool
			last, since := "", 0
			for total := int(c.hours * 3600 / dt); n < total; n++ {
				p.Update()
				p.place()
				if c.poked && who.Intn(900) == 0 && p.state != "peek" {
					poke(p, who)
				}
				if p.state != last {
					last, since = p.state, n
				}
				waiting := p.state == "present" && p.phase == 0 // until it is clicked
				limit := 330.0
				if p.state == "sleep" {
					limit = 800 // a calm cat at night
				}
				if s := float64(n-since) * dt; s > limit && !waiting {
					t.Fatalf("stuck in %s for %.0f s, queue %v", p.state, s, p.queue)
				}
				// a pose may stand a little beyond the edge: the canvas is wider than the cat
				x0, _, x1, _ := usable()
				if x, room := p.baseX, 15*p.scale(); x < x0-room || x > x1-p.baseW()+room {
					t.Fatalf("off the screen in %s: x = %.0f, scale %d", p.state, x, p.cfg.Scale)
				}
				hat = hat || p.hatWorn()
				fire = fire || p.fire.on
				opened = opened || p.state == "present" && p.phase == 1
			}
			if hat != c.hat || fire != c.fire || opened != c.opened {
				t.Errorf("hat %v, fireworks %v, present opened %v", hat, fire, opened)
			}
		})
	}
}

// Made bigger next to the edge, whatever it is doing, the cat still has to end up on the screen.
func TestBiggerAtTheEdge(t *testing.T) {
	p := NewPet()
	p.cfg = Config{Scale: 1, X: -1, Pace: 1}
	p.tempo, p.tall = 1, true
	p.place()
	for _, s := range []string{"walk", "stop", "sitdown", "standup", "stretch", "turnaway", "turnback", "liedown", "getup", "wave", "pounce"} {
		for _, flip := range []bool{false, true} {
			for _, right := range []bool{false, true} {
				for _, scale := range []int{2, 3, 4} {
					p.queue, p.leaf.on = nil, false
					p.setScale(1)
					p.setState("sit")
					p.flip = flip
					x0, _, x1, _ := usable()
					p.baseX = x0
					if right {
						p.baseX = x1 - p.baseW()
					}
					p.setState(s)
					p.flip, p.queue = flip, []string{"sit"}
					for i := 0; i < 12; i++ {
						p.Update()
						p.place()
					}
					if p.state != s {
						continue
					}
					p.setScale(scale)
					for i := 0; i < int(8/dt) && p.state != "sit"; i++ {
						p.Update()
						p.place()
					}
					// turning round moves the canvas by up to 6 art px at any size
					if x, room := p.baseX, 6*p.scale(); x < x0-room || x > x1-p.baseW()+room {
						t.Errorf("%s, flip %v, right %v, scale %d: sits at %.0f, room %.0f..%.0f", s, flip, right, scale, x, x0, x1-p.baseW())
					}
				}
			}
		}
	}
}

func poke(p *Pet, who *rand.Rand) {
	switch who.Intn(9) {
	case 0, 1:
		p.click()
	case 2:
		p.do("sleep")
	case 3:
		p.play()
	case 4:
		p.do("read")
	case 5:
		p.do("stretch", "sit")
	case 6:
		p.setScale(1 + who.Intn(4))
	case 7:
		p.setPace(who.Intn(4))
	case 8:
		if p.state != "present" {
			p.setState("drag")
			p.baseX = p.clampX(who.Float64() * 4000)
			p.do("sit")
		}
	}
}

// Let go of while the Christmas hat is anywhere at all, the cat has to come down.
func TestLandsWithTheHat(t *testing.T) {
	old := clock
	defer func() { clock = old }()
	clock = func() time.Time { return time.Date(2026, 12, 24, 15, 0, 0, 0, time.Local) }
	p := NewPet()
	p.cfg = Config{Scale: 2, X: -1, Pace: 1}
	p.tempo, p.tall = 1, true
	for _, s := range []hatState{hatComing, hatOn, hatOff, hatGoing} {
		for wait := 0.0; wait < 6; wait += 0.25 {
			p.queue = nil
			p.setState("sit")
			p.dur = 1e6
			p.hat.set(hatOn)
			if s == hatOff {
				p.do("sneeze", "sit")
				for i := 0; i < int(20/dt) && p.hat.state != hatOff; i++ {
					p.Update()
					p.place()
				}
			} else {
				p.hat.set(s)
			}
			for i := 0; i < int(wait/dt); i++ {
				p.Update()
				p.place()
			}
			p.setState("drag") // a quick flick: caught and let go of in the same tick
			p.do("sit")
			for i := 0; i < int(15/dt) && p.state == "drag"; i++ {
				p.Update()
				p.place()
			}
			if p.state == "drag" {
				t.Errorf("hat state %d, after %.2f s: hangs in the air, queue %v, hat now %d", s, wait, p.queue, p.hat.state)
			}
		}
	}
}
