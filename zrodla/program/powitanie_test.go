package main

import (
	"testing"
	"time"
)

// someone is a made-up owner: at says for how many seconds nobody has touched the computer.
func someone(t *testing.T, at func(now float64) float64) (p *Pet, pass func(seconds float64, until func() bool) bool) {
	p = waterCat(t)
	p.water.wait = 1e9
	p.company = company{}
	now, start := 0.0, clock()
	old := idleTime
	t.Cleanup(func() { idleTime = old })
	clock = func() time.Time { return start.Add(time.Duration(now * float64(time.Second))) }
	idleTime = func() (float64, bool) { return at(now), true }
	return p, func(seconds float64, until func() bool) bool {
		for i := 0; i < int(seconds/dt); i++ {
			now += dt
			p.updateCompany()
			p.Update()
			p.place()
			if until() {
				return true
			}
		}
		return false
	}
}

// gone from the first minute for the given time
func gone(minutes float64) func(float64) float64 {
	return func(now float64) float64 {
		if now > 60 && now < 60+minutes*60 {
			return now - 60
		}
		return 0
	}
}

func greeting(t *testing.T, minutes float64) (greeted bool, hearts int) {
	p, pass := someone(t, gone(minutes))
	pass(60+minutes*60, never)
	if p.company.greet != 0 {
		t.Errorf("%.0f min: greets an empty room", minutes)
	}
	last := 0
	greeted = pass(20, func() bool { return p.state == "wave" })
	pass(25, func() bool {
		n := 0
		for _, q := range p.parts {
			if q.img == p.heart {
				n++
			}
		}
		if n > last {
			hearts += n - last
		}
		last = n
		return false
	})
	return
}

func TestGreetsAfterAnAbsence(t *testing.T) {
	if ok, _ := greeting(t, 20); ok {
		t.Error("greeted after 20 minutes")
	}
	ok, few := greeting(t, 40)
	if !ok || few < 1 {
		t.Errorf("after 40 minutes: greeted %v, hearts %d", ok, few)
	}
	ok, many := greeting(t, 9*60)
	if !ok || many < few+2 {
		t.Errorf("after 9 hours: greeted %v, hearts %d (after 40 minutes %d)", ok, many, few)
	}
}

func TestGreetsAfterTheComputerWasOff(t *testing.T) {
	for _, c := range []struct {
		hours float64
		want  bool
	}{{0.2, false}, {1, true}, {12, true}} {
		p, pass := someone(t, func(float64) float64 { return 0 })
		p.cfg.Seen = clock().Unix() - int64(c.hours*3600)
		if got := pass(20, func() bool { return p.state == "wave" }); got != c.want {
			t.Errorf("off for %.1f h: greeted %v", c.hours, got)
		}
	}
	p, pass := someone(t, func(float64) float64 { return 0 })
	p.cfg.Seen = 0
	if pass(20, func() bool { return p.company.greet > 0 }) {
		t.Error("the very first start is not a return")
	}
}

func TestGreetsOnlyOnce(t *testing.T) {
	p, pass := someone(t, gone(60))
	n, was := 0, false
	pass(3*3600, func() bool {
		if g := p.company.greet > 0; g != was {
			if was = g; g {
				n++
			}
		}
		return false
	})
	if n != 1 {
		t.Errorf("greeted %d times", n)
	}
}

func TestGreetingWaitsForTheFilmToEnd(t *testing.T) {
	p, pass := someone(t, gone(60))
	busyFullscreen = func() bool { return true }
	pass(61*60, never)
	if pass(60, func() bool { return p.state == "wave" }) {
		t.Error("waved over a film")
	}
	busyFullscreen = func() bool { return false }
	if !pass(20, func() bool { return p.state == "wave" }) {
		t.Error("forgot to greet")
	}
}

func TestSleepsWhenNobodyIsThere(t *testing.T) {
	asleep := func(minutes float64) float64 {
		p, pass := someone(t, gone(minutes))
		n, all := 0, 0
		pass(3*3600, func() bool {
			if all++; p.state == "sleep" {
				n++
			}
			return false
		})
		return float64(n) / float64(all)
	}
	if with, without := asleep(0), asleep(170); without < 2*with || without < 0.4 {
		t.Errorf("asleep %.0f%% of the time with somebody there, %.0f%% alone", with*100, without*100)
	}
}

func TestWaterWaitsForSomebody(t *testing.T) {
	p, pass := someone(t, gone(120))
	pass(20*60, never)
	p.water.wait = 0
	if pass(60*60, p.waterUp) {
		t.Error("reminded an empty room")
	}
	if pass(41*60-5, never); !pass(20*60, p.waterUp) {
		t.Error("did not come after the return")
	}
}

func TestSeenIsRemembered(t *testing.T) {
	p, pass := someone(t, gone(600))
	pass(20*60, never)
	if got := loadConfig().Seen; got < clock().Unix()-20*60-5 || got > clock().Unix()-14*60 {
		t.Errorf("saved %d s ago, the owner left 19 min ago", clock().Unix()-got)
	}
	_ = p
}

func TestGreetsAtEveryTempo(t *testing.T) {
	for tempo := range paces {
		p, pass := someone(t, func(float64) float64 { return 0 })
		p.tempo, p.cfg.Pace = tempo, tempo
		p.cfg.Seen = clock().Unix() - 9*3600
		if !pass(30, func() bool { return p.state == "wave" && p.company.joy > 0 }) {
			t.Errorf("tempo %d: no greeting", tempo)
		}
	}
}
