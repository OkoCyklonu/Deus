package main

import (
	"encoding/json"
	"math/rand"
	"slices"
	"testing"
)

// These tests need no screen: the brain knows nothing about windows and pictures.

func testBrain(tempo int, seed int64) *brain {
	b := newBrain(tempo)
	b.dice = rand.New(rand.NewSource(seed))
	b.begin("sit")
	return b
}

// stripTime is how long the animation of a state lasts, for the states that play it once.
func stripTime(t *testing.T) map[string]float64 {
	raw, err := assetFS.ReadFile("assets/anims.json")
	if err != nil {
		t.Fatal(err)
	}
	var meta map[string]metaEntry
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatal(err)
	}
	out := map[string]float64{"walk": 6, "peek": 20} // depend on the screen; about that long
	for state, strip := range stripOf {
		m, ok := meta[strip]
		if !ok {
			t.Fatalf("state %s has no strip %q", state, strip)
		}
		if a := (Anim{FPS: m.FPS, MS: m.MS}); m.Once {
			for f := range m.Frames {
				out[state] += a.Hold(f)
			}
		}
	}
	return out
}

// live runs the brain alone and says how many seconds it spent in every state.
func live(t *testing.T, b *brain, hours float64, w around, each func()) map[string]float64 {
	once, spent := stripTime(t), map[string]float64{}
	for now := 0.0; now < hours*3600; {
		d, ok := once[b.state]
		if !ok {
			d = b.dur
		}
		b.tick(d)
		spent[b.state] += d
		now += d
		if b.state == "sleep" && len(b.queue) == 0 {
			b.awake = 0
			b.plan("stretch", "sit")
		} else if len(b.queue) == 0 {
			b.plan(b.choose(w)...)
		}
		next, rest := b.queue[0], b.queue[1:]
		b.begin(next)
		b.queue = rest
		if each != nil {
			each()
		}
	}
	return spent
}

func TestDayHasEverythingInIt(t *testing.T) {
	for tempo := range paces {
		spent := live(t, testBrain(tempo, 1), 24, around{pounce: true}, nil)
		for _, s := range []string{"sit", "lie", "read", "back", "sleep", "walk", "float", "peek", "stretch", "yawn",
			"wash", "ear", "sneeze", "butterfly", "pounce"} {
			if spent[s] == 0 {
				t.Errorf("tempo %d: not once a day: %s", tempo, s)
			}
		}
	}
}

func TestCalmCatRestsMoreThanLively(t *testing.T) {
	resting := func(tempo int) (sum float64) {
		spent := live(t, testBrain(tempo, 1), 48, around{pounce: true}, nil)
		for _, s := range []string{"sit", "lie", "read", "back", "sleep"} {
			sum += spent[s]
		}
		return sum / 48 / 3600
	}
	if calm, normal, lively := resting(0), resting(1), resting(2); calm <= normal || normal <= lively {
		t.Errorf("resting: calm %.2f, normal %.2f, lively %.2f", calm, normal, lively)
	}
}

func TestSleepsMoreOftenWhenLongAwake(t *testing.T) {
	sleeps := func(awake float64) (n int) {
		b := testBrain(paceNormal, 1)
		for range 5000 {
			b.awake, b.lastPick = awake, ""
			if slices.Contains(b.choose(around{}), "sleep") {
				n++
			}
		}
		return
	}
	if fresh, tired := sleeps(0), sleeps(1000); tired < 3*fresh {
		t.Errorf("sleep chosen %d times when fresh, %d when tired", fresh, tired)
	}
}

func TestNoPounceWithoutRoom(t *testing.T) {
	for tempo := range paces {
		if s := live(t, testBrain(tempo, 1), 24, around{}, nil)["pounce"]; s > 0 {
			t.Errorf("tempo %d: jumped for %.0f s with no room", tempo, s)
		}
	}
}

func TestShowRepeatsNothingUntilAllIsShown(t *testing.T) {
	b := testBrain(3, 1)
	for round := range 20 {
		seen := map[string]bool{}
		for range 15 {
			s := b.nextShown(true)
			if seen[s] {
				t.Fatalf("round %d: %s twice", round, s)
			}
			seen[s] = true
		}
	}
}

// Wherever the cat is, it gets to any other state only through the right transitions.
func TestPlanGoesThroughSitting(t *testing.T) {
	for from := range stripOf {
		for to := range stripOf {
			if from == "drag" || to == "drag" {
				continue
			}
			b := testBrain(paceNormal, 1)
			b.begin(from)
			b.plan(to)
			at := posture(from)
			for _, s := range b.queue {
				switch {
				case s == wayOut[at] && at != sitting:
					at = sitting
				case at == sitting && transition(s) && s != "stop":
					at = posture(s)
				case posture(s) != at:
					t.Fatalf("%s -> %s: %v, but %s does not start in posture %d", from, to, b.queue, s, at)
				}
			}
			if b.queue[len(b.queue)-1] != to {
				t.Fatalf("%s -> %s ends with %v", from, to, b.queue)
			}
		}
	}
}

func TestPresentAndFireworksComeFirst(t *testing.T) {
	b := testBrain(paceNormal, 1)
	if got := b.choose(around{present: true, fire: true}); !slices.Equal(got, []string{"present"}) {
		t.Errorf("on the birthday: %v", got)
	}
	for range 100 {
		if got := b.choose(around{fire: true}); got[len(got)-1] != "watch" {
			t.Errorf("during the fireworks: %v", got)
		}
	}
}
