package main

import (
	"math/rand"
	"slices"
	"testing"
	"time"
)

// share of the time spent in a state
func share(spent map[string]float64, states ...string) float64 {
	sum, all := 0.0, 0.0
	for s, d := range spent {
		all += d
		if slices.Contains(states, s) {
			sum += d
		}
	}
	return sum / all
}

func liveAt(t *testing.T, tempo int, night, hours float64) map[string]float64 {
	b := testBrain(tempo, 1)
	b.night = night
	return live(t, b, hours, around{pounce: true}, nil)
}

func TestNeedNightHours(t *testing.T) {
	at := func(h, m int) float64 { return nightAt(time.Date(2026, 11, 10, h, m, 0, 0, time.Local)) }
	for _, c := range []struct {
		h, m     int
		from, to float64
	}{{12, 0, 0, 0}, {20, 59, 0, 0}, {21, 0, 0.1, 0.5}, {22, 0, 0.5, 0.9}, {23, 0, 1, 1}, {3, 0, 1, 1}, {5, 59, 1, 1}, {7, 0, 0.3, 0.7}, {8, 0, 0, 0}} {
		if n := at(c.h, c.m); n < c.from || n > c.to {
			t.Errorf("%d:%02d: night %.2f", c.h, c.m, n)
		}
	}
}

func TestNeedSleepComesAtNight(t *testing.T) {
	for tempo := range 3 {
		day, night := share(liveAt(t, tempo, 0, 48), "sleep"), share(liveAt(t, tempo, 1, 48), "sleep")
		if day < 0.04 || day > 0.25 || night < 0.4 || night > 0.8 {
			t.Errorf("tempo %d: asleep %.0f%% of the day and %.0f%% of the night", tempo, day*100, night*100)
		}
	}
}

func TestNeedYawnsWhenSleepy(t *testing.T) {
	fresh, tired := needs{}, needs{sleepy: 0.8}
	w := func(n needs, s string) float64 {
		for _, o := range n.weights() {
			if o.state == s {
				return o.weight
			}
		}
		t.Fatalf("no %s", s)
		return 0
	}
	if w(tired, "yawn") < 4*w(fresh, "yawn") || w(tired, "walk") > w(fresh, "walk") {
		t.Error("a sleepy cat should yawn more and walk less")
	}
}

// Woken up in the night it soon goes back to sleep; in the day it does not.
func TestNeedBackToSleepAfterWaking(t *testing.T) {
	once := stripTime(t)
	back := func(night, sleepy float64) float64 {
		var times []float64
		for seed := range int64(200) {
			b := testBrain(paceNormal, seed)
			b.night, b.needs = night, needs{sleepy: sleepy, curious: 0.5}
			b.begin("sleep")
			b.tick(5)
			b.plan("wave", "sit")
			now := 0.0
			for b.state != "sleep" || now == 0 {
				if len(b.queue) == 0 {
					b.plan(b.choose(around{pounce: true})...)
				}
				next, rest := b.queue[0], b.queue[1:]
				b.begin(next)
				b.queue = rest
				d, ok := once[next]
				if !ok {
					d = b.dur
				}
				if next != "sleep" {
					b.tick(d)
					now += d
				}
			}
			times = append(times, now)
		}
		slices.Sort(times)
		return times[len(times)/2] / 60
	}
	night, day := back(1, 0.7), back(0, 0.4)
	t.Logf("asleep again after %.1f min in the night, %.1f min in the day", night, day)
	if night > 3 || day < 2*night {
		t.Errorf("asleep again after %.1f min in the night, %.1f min in the day", night, day)
	}
}

func TestNeedToWash(t *testing.T) {
	soon := func(after string) (n int) {
		for seed := range int64(1000) {
			b := testBrain(paceNormal, seed)
			b.needs = needs{}
			if after != "" {
				b.begin(after)
			}
			b.begin("sit")
			if slices.Contains(b.choose(around{}), "wash") {
				n++
			}
		}
		return
	}
	if clean, dirty := soon(""), soon("drag"); dirty < 2*clean {
		t.Errorf("washes %d times when clean and %d after being carried", clean, dirty)
	}
}

func TestNeedsStayInRange(t *testing.T) {
	for tempo := range paces {
		b := testBrain(tempo, 1)
		b.dice = rand.New(rand.NewSource(3))
		before := b.needs
		live(t, b, 24, around{pounce: true}, func() {
			for _, v := range []float64{b.sleepy, b.bored, b.curious, b.untidy, b.lonely} {
				if v < 0 || v > 1 {
					t.Fatalf("tempo %d: %+v", tempo, b.needs)
				}
			}
		})
		if b.show() && b.needs != before {
			t.Error("the show changed the needs")
		}
	}
}
