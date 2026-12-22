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
				if s := float64(n-since) * dt; s > 330 && !waiting {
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
