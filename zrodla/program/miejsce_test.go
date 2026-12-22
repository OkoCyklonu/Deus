package main

import (
	"math"
	"testing"
)

func TestPlaceIsWhereItIsPutMostOften(t *testing.T) {
	for _, c := range []struct {
		name   string
		places []float64
		want   float64
	}{
		{"one", []float64{0.3}, 0.3},
		{"mostly on the left", []float64{0.2, 0.9, 0.22, 0.5, 0.18}, 0.2},
		{"moved for good", []float64{0.1, 0.1, 0.1, 0.1, 0.8, 0.8, 0.8, 0.8}, 0.8},
		{"one trip changes nothing", []float64{0.1, 0.1, 0.1, 0.1, 0.8}, 0.1},
	} {
		if at, ok := favourite(c.places); !ok || math.Abs(at-c.want) > 0.03 {
			t.Errorf("%s: %.2f, %v", c.name, at, ok)
		}
	}
	if _, ok := favourite(nil); ok {
		t.Error("never put anywhere, but it has a place")
	}
}

func TestCatLivesAtItsPlace(t *testing.T) {
	for _, at := range []float64{0, 0.3, 1} {
		near := func(likes bool) (near, asleep float64) {
			p := waterCat(t)
			p.water.wait = 1e9
			x0, _, x1, _ := usable()
			p.cfg.Scale = 1
			home := p.clampX(x0 + at*(x1-x0-p.baseW()))
			for range 3 {
				p.setState("drag")
				p.baseX = home
				p.putDown()
			}
			if len(p.cfg.Places) != 3 {
				t.Fatalf("remembers %v", p.cfg.Places)
			}
			if !likes {
				p.cfg.Places = nil
			}
			all, sleeps := 0.0, 0.0
			p.run(12*3600, func() bool {
				here := 0.0
				if math.Abs(p.baseX-home) < 100 {
					here = 1
				}
				all++
				near += here
				if p.state == "sleep" {
					sleeps++
					asleep += here
				}
				return false
			})
			return near / all, asleep / sleeps
		}
		with, nap := near(true)
		without, _ := near(false)
		t.Logf("place %.1f: there %.0f%% of the time (%.0f%% of the sleep), without liking it %.0f%%", at, with*100, nap*100, without*100)
		if with < without+0.15 || with > 0.9 || nap < 0.6 {
			t.Errorf("place %.1f: too seldom or too often", at)
		}
	}
}

func TestOldPlacesAreForgotten(t *testing.T) {
	p := waterCat(t)
	for range 50 {
		p.setState("drag")
		p.putDown()
	}
	if n := len(p.cfg.Places); n != placesKept {
		t.Errorf("keeps %d places", n)
	}
}
