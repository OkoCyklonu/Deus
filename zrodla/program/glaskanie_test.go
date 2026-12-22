package main

import (
	"math"
	"testing"
)

// petCat sits in the middle of the screen; move puts the cursor at a place of the canvas (art px)
// and lives through one tick.
func petCat(t *testing.T) (p *Pet, move func(x, y float64)) {
	p = waterCat(t)
	p.setState("sit")
	p.place()
	return p, func(x, y float64) {
		ox, oy := p.canvasOrigin()
		p.lookForHand(ox+x*p.scale(), oy+y*p.scale())
		if p.menu.open {
			p.idle()
		} else {
			p.Update()
		}
		p.place()
	}
}

// head is the middle of the head of the sitting cat on the canvas.
func (p *Pet) head() (x, y float64) {
	sx, sy, a := p.spriteRect()
	return sx + float64(a.W)/2 + p.sitHead(), sy + p.pet.HeadY
}

// stroke moves the hand to and fro around the place x, y.
func stroke(p *Pet, move func(x, y float64), x, y, seconds float64) {
	for i := range int(seconds / dt) {
		move(x+3*math.Sin(float64(i)*0.4), y-8)
	}
}

func TestIsPettedByStrokingAlone(t *testing.T) {
	for _, flip := range []bool{false, true} {
		p, move := petCat(t)
		p.flip = flip
		x, y := p.head()
		stroke(p, move, x, y, 1.5)
		if p.state != "pet" || p.pet.joy < petIn {
			t.Fatalf("flip %v: %s, joy %v", flip, p.state, p.pet.joy)
		}
		if len(p.parts) == 0 {
			t.Error("no heart")
		}
		// the head goes after the hand, on both sides, one place at a time
		for _, side := range []float64{-1, 1, -1} {
			was, steps := p.pet.level, 0
			for i := range 40 {
				move(x+side*20+math.Sin(float64(i)), y)
				if d := p.pet.level - was; d > 1 || d < -1 {
					t.Errorf("the head jumped by %d", d)
				} else if d != 0 {
					steps++
				}
				was = p.pet.level
			}
			seen := float64(p.pet.level)
			if flip {
				seen = -seen
			}
			if seen*side < 4 || steps < 4 {
				t.Errorf("flip %v: hand on side %v, head at %v after %d steps", flip, side, seen, steps)
			}
		}
		base := p.baseX
		for range 3 * TPS {
			move(300, -200)
		}
		if p.state != "sit" {
			t.Errorf("the hand has gone and the cat is still in %s", p.state)
		}
		if d := math.Abs(p.baseX - base); d > 5*p.scale() {
			t.Errorf("moved by %v", d)
		}
	}
}

// Going in and out must not move the cat on the screen.
func TestPettingDoesNotShiftTheCat(t *testing.T) {
	for _, flip := range []bool{false, true} {
		p, move := petCat(t)
		p.flip = flip
		where := func() float64 { // the leaf side of the pose on the screen
			sx, _, a := p.spriteRect()
			return p.baseX/p.scale() + sx + float64(a.W/2) - p.dir()*float64(a.In)
		}
		x0 := where()
		x, y := p.head()
		stroke(p, move, x, y, 1)
		if p.state != "pet" {
			t.Fatal(p.state)
		}
		if d := where() - x0; math.Abs(d) > 0.01 {
			t.Errorf("flip %v: shifted by %v art px", flip, d)
		}
	}
}

func TestPassingCursorIsNotPetting(t *testing.T) {
	p, move := petCat(t)
	x, y := p.head()
	for i := range 40 {
		move(x+float64(i-20)*22, y)
	}
	if p.state != "sit" {
		t.Errorf("a passing cursor: %s", p.state)
	}
	for range 3 * TPS {
		move(x, y)
	}
	if p.state != "sit" {
		t.Errorf("a cursor that just stands there: %s", p.state)
	}
}

// A cursor left on the cat does not keep it from its life.
func TestStillHandIsForgotten(t *testing.T) {
	p, move := petCat(t)
	x, y := p.head()
	stroke(p, move, x, y, 2)
	for range int((petStill - 1) / dt) {
		move(x, y)
	}
	if p.state != "pet" {
		t.Errorf("gave up too early: %s", p.state)
	}
	for range 4 * TPS {
		move(x, y)
	}
	if p.state == "pet" {
		t.Error("petted by a cursor that does not move")
	}
}

func TestClickMenuAndMouseWhilePetted(t *testing.T) {
	p, move := petCat(t)
	x, y := p.head()
	begin := func() {
		p.setState("sit")
		p.pet.handOff()
		if stroke(p, move, x, y, 1.5); p.state != "pet" {
			t.Fatal(p.state)
		}
	}
	begin()
	p.click()
	n := 0
	for ; p.state != "wave" && n < 3*TPS; n++ {
		move(x+math.Sin(float64(n)), y)
	}
	if p.state != "wave" || float64(n)*dt > 0.8 {
		t.Errorf("click: %s after %.2f s", p.state, float64(n)*dt)
	}
	begin()
	p.menu.Open()
	for range 3 * TPS {
		p.pet.handOff()
		p.idle()
	}
	if p.pet.joy > 0 {
		t.Error("menu: still blissful")
	}
	p.menu.close()
	if p.Update(); p.state != "sit" {
		t.Errorf("after the menu: %s", p.state)
	}
	begin()
	p.setState("drag")
	p.do("sit")
	if !p.run(5, func() bool { return p.state == "sit" }) {
		t.Errorf("after being carried: %s", p.state)
	}
}

// A cat that does something else sits up for it; a sleeping one is left in peace.
func TestSitsUpToBePetted(t *testing.T) {
	for state, want := range map[string]bool{"lie": true, "read": true, "back": true, "walk": true, "sleep": false, "wash": false} {
		p, move := petCat(t)
		p.setState(state)
		got := false
		for i := 0; i < 8*TPS && !got; i++ {
			sx, sy, a := p.spriteRect()
			move(sx+float64(a.W)/2+4*math.Sin(float64(i)*0.4), sy+float64(a.H)*0.6)
			got = p.state == "pet"
			if state == "wash" && p.state != "wash" {
				break
			}
		}
		if got != want {
			t.Errorf("%s: petted %v, want %v (now %s)", state, got, want, p.state)
		}
	}
}

// The hat makes room for the hand and comes back.
func TestHatGoesForPetting(t *testing.T) {
	old := hatTest
	hatTest = true
	defer func() { hatTest = old }()
	p, move := petCat(t)
	if !p.run(3, func() bool { return p.hat.state == hatOn }) {
		t.Fatal("no hat")
	}
	x, y := p.head()
	if stroke(p, move, x, y, 2); p.state != "pet" || p.hat.state != hatNone {
		t.Errorf("%s, hat %v", p.state, p.hat.state)
	}
	for range 5 * TPS {
		move(300, -200)
	}
	if p.state == "sit" && p.hat.state != hatOn {
		t.Errorf("the hat has not come back: %v", p.hat.state)
	}
}
