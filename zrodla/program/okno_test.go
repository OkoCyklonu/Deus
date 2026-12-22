package main

import "testing"

// opener: the cat only sits (or does what each says); a window opens every 100 s, far px from it.
// It returns the sides that the cat turned to.
func opener(t *testing.T, windows int, far float64, where bool, each func(p *Pet)) (sides []float64) {
	p := waterCat(t)
	p.water.wait = 1e9
	oldOpen, oldSide := openWindows, windowSide
	defer func() { openWindows, windowSide = oldOpen, oldSide }()
	now := 0.0
	openWindows = func() (map[uintptr]bool, bool) {
		m := map[uintptr]bool{1: true, 2: true}
		for i := 0; i < int(now/100); i++ {
			m[uintptr(10+i)] = true
		}
		return m, true
	}
	windowSide = func(uintptr) (float64, bool, bool) { return far, where, true }
	was := "sit"
	for i := 0; i < int((float64(windows)*100+50)/dt); i++ {
		now += dt
		if p.state == "sit" && p.dur < 1e6 {
			p.dur = 1e9 // nothing of its own will
		}
		if each != nil {
			each(p)
		}
		p.updateWindows()
		p.Update()
		if p.state == "back" && was != "back" {
			sides = append(sides, p.dir())
		}
		was = p.state
	}
	return
}

func allAre(sides []float64, want float64) bool {
	for _, s := range sides {
		if s != want {
			return false
		}
	}
	return len(sides) > 0
}

func TestLooksAtNewWindow(t *testing.T) {
	right := opener(t, 40, 700, true, nil)
	if !allAre(right, 1) || len(right) < 5 || len(right) > 14 {
		t.Errorf("window on the right, 40 times: %v", right)
	}
	if left := opener(t, 40, -700, true, nil); !allAre(left, -1) {
		t.Errorf("window on the left: %v", left)
	}
}

func TestLooksToTheMiddle(t *testing.T) {
	for _, where := range []bool{true, false} { // right above the cat; nobody knows where
		for _, place := range []float64{0, 1} {
			sides := opener(t, 40, 10, where, func(p *Pet) {
				x0, _, x1, _ := usable()
				p.baseX = x0 + place*(x1-x0-p.baseW())
			})
			if !allAre(sides, 1-2*place) {
				t.Errorf("place %v, known %v: %v", place, where, sides)
			}
		}
	}
}

func TestWhenItDoesNotLook(t *testing.T) {
	for _, s := range []string{"sleep", "back", "peek"} {
		if n := opener(t, 15, 700, true, func(p *Pet) {
			if p.state != s {
				p.setState(s)
			}
			p.dur = 1e9
			if p.window.wait > 0 {
				t.Fatalf("%s: broken off", s)
			}
		}); s != "back" && len(n) != 0 {
			t.Errorf("%s: %v", s, n)
		}
	}
	if n := opener(t, 15, 700, true, func(p *Pet) { p.water.up = true }); len(n) != 0 {
		t.Errorf("during the reminder: %v", n)
	}
}

// The windows that were there, many at once (another desktop) and one that comes back from
// another desktop are nothing new; one closed and opened again is.
func TestWhatIsANewWindow(t *testing.T) {
	var n newWindow
	for i, step := range []struct {
		now  map[uintptr]bool
		want uintptr
	}{
		{map[uintptr]bool{1: true, 2: true}, 0},
		{map[uintptr]bool{1: true, 2: true, 3: true}, 3},
		{map[uintptr]bool{1: true, 2: true, 3: false}, 0},
		{map[uintptr]bool{1: true, 2: true, 3: true}, 0},
		{map[uintptr]bool{1: true, 4: true, 5: true}, 0},
		{map[uintptr]bool{1: true, 4: true}, 0},
		{map[uintptr]bool{1: true, 4: true, 5: true}, 5},
	} {
		id, ok := n.opened(step.now)
		if !ok {
			id = 0
		}
		if id != step.want {
			t.Errorf("step %d: %d, want %d", i, id, step.want)
		}
	}
}

// Turning the other way does not begin with a mirrored picture of the sitting cat.
func TestTurnsWithoutAJump(t *testing.T) {
	for _, flip := range []bool{false, true} {
		for _, side := range []float64{-1, 1} {
			p := waterCat(t)
			p.flip = flip
			p.turnTo = side
			p.do("back", "sit")
			want := 0
			if (side > 0) != flip {
				want = turnFrom
			}
			if p.state != "turnaway" || p.dir() != side || p.frame != want || p.turnTo != 0 {
				t.Errorf("flip %v, side %v: %s, %v, frame %d", flip, side, p.state, p.dir(), p.frame)
			}
		}
	}
}

// notices: the cat lives its own life at the given tempo, a window opens every so many seconds.
// How many of them did it turn to within 20 s? With rested it may care about every one.
func notices(t *testing.T, tempo, windows int, every float64, rested bool) (n int) {
	p := waterCat(t)
	p.water.wait = 1e9
	p.tempo = tempo
	oldOpen, oldSide := openWindows, windowSide
	defer func() { openWindows, windowSide = oldOpen, oldSide }()
	now := 0.0
	openWindows = func() (map[uintptr]bool, bool) {
		m := map[uintptr]bool{1: true}
		for i := 1; i <= int(now/every); i++ {
			m[uintptr(10+i)] = true
		}
		return m, true
	}
	windowSide = func(uintptr) (float64, bool, bool) { return 700, true, true }
	was, seen := 0.0, 0
	for i := 0; i < int((float64(windows)*every+50)/dt); i++ {
		now += dt
		if rested {
			p.window.wait = 0
			was = 0
		}
		p.updateWindows()
		p.Update()
		p.place()
		if w := int(now / every); p.window.wait > was && w > seen { // it has just decided to turn
			if now-float64(w)*every > 20 {
				t.Errorf("tempo %d: turned %.0f s late", tempo, now-float64(w)*every)
			}
			seen = w
			n++
		}
		was = p.window.wait
	}
	return
}

func TestNoticesWindowsInItsOwnLife(t *testing.T) {
	for tempo := range paces {
		n := notices(t, tempo, 240, 100, true)
		t.Logf("tempo %d: %d of 240", tempo, n)
		if n < 240/5 || n > 240*3/4 {
			t.Errorf("tempo %d: noticed %d of 240 windows", tempo, n)
		}
	}
}

// Somebody who changes windows every minute does not make the cat spin.
func TestDoesNotSpin(t *testing.T) {
	const hours = 3
	n := notices(t, paceNormal, hours*60, 60, false)
	t.Logf("%.1f times an hour", float64(n)/hours)
	if n < 2*hours || n > 9*hours {
		t.Errorf("%d times in %d hours", n, hours)
	}
}
