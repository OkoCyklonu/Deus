package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// The sleeping cat is painted 10 times a second at most, and still nothing is left out for long.
func TestSleepIsPaintedRarely(t *testing.T) {
	p := waterCat(t)
	p.setState("sleep")
	p.dur = 1e9
	dst := ebiten.NewImage(300, 400)
	paints, gap, longest := 0, 0, 0
	for range 20 * TPS {
		p.Update()
		p.ticks++
		p.Draw(dst)
		if gap++; p.painted == p.ticks {
			paints++
			longest, gap = max(longest, gap), 0
		}
	}
	if paints < 5*20 || paints > 10*20 || longest > 3 {
		t.Errorf("%d pictures in 20 s, the longest gap %d ticks", paints, longest)
	}
	// woken up, it is seen at once
	for _, s := range []string{"wake", "stretch", "sit"} {
		p.setState(s)
		p.ticks++
		if p.Draw(dst); p.painted != p.ticks {
			t.Errorf("%s: not painted at once", s)
		}
		p.setState("sleep")
		p.ticks++
		p.Draw(dst)
	}
}

// The loop slows down only when the cat sleeps and nobody is there.
func TestSlowsDownOnlyWhenNobodyIsThere(t *testing.T) {
	const fast, slow = time.Second / TPS, slowTicks * time.Second / TPS
	p := waterCat(t)
	check := func(what string, want time.Duration) {
		t.Helper()
		if got := p.loopStep(); got != want {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	p.company.idle = 3600
	check("sits", fast)
	p.setState("sleep")
	check("sleeps, nobody there", slow)
	p.company.idle = 5
	check("sleeps, somebody there", fast)
	p.company.idle = 3600
	p.pressed = true
	check("held", fast)
	p.pressed = false
	p.menu.Open()
	check("menu", fast)
	p.menu.close()
	p.setState("wake")
	check("wakes up", fast)
	if slowTicks > 5 {
		t.Error("the engine makes up for 5 ticks at most: the cat would live more slowly")
	}
}

// Waiting for a film to end, the cat asks about it once a second and not on every tick.
func TestAsksAboutTheFilmOnceASecond(t *testing.T) {
	p, pass := someone(t, gone(40))
	old := busyFullscreen
	defer func() { busyFullscreen = old }()
	asked := 0
	busyFullscreen = func() bool { asked++; return true }
	pass(60+40*60, never)
	asked = 0
	pass(60, never)
	if p.company.greet == 0 || asked < 30 || asked > 61 {
		t.Errorf("greeting still due %v, asked %d times in a minute", p.company.greet > 0, asked)
	}
}

// After it has turned to a window the cat does not care for ten minutes, so it does not ask
// either; what was opened in the meantime is old news.
func TestDoesNotAskAboutWindowsWhenItDoesNotCare(t *testing.T) {
	p := waterCat(t)
	old := openWindows
	defer func() { openWindows = old }()
	asked, now := 0, map[uintptr]bool{1: true}
	openWindows = func() (map[uintptr]bool, bool) { asked++; return now, true }
	look := func(seconds float64) {
		for range int(seconds / dt) {
			p.updateWindows()
		}
	}
	look(3)
	if asked == 0 {
		t.Fatal("does not look at all")
	}
	p.window.wait = 60
	asked = 0
	look(30)
	now = map[uintptr]bool{1: true, 2: true}
	look(29)
	if asked != 0 {
		t.Errorf("asked %d times", asked)
	}
	p.dice = always{}
	look(5)
	if asked == 0 || p.window.in > 0 || p.window.id != 0 {
		t.Errorf("asked %d times, looks at %d", asked, p.window.id)
	}
	now = map[uintptr]bool{1: true, 2: true, 3: true}
	look(1)
	if p.window.id != 3 {
		t.Errorf("a new window: looks at %d", p.window.id)
	}
}

// always: every chance comes true.
type always struct{}

func (always) Float64() float64            { return 0 }
func (always) Intn(int) int                { return 0 }
func (always) Shuffle(int, func(i, j int)) {}

// A config that cannot be written leaves the old one whole, and no half-written file stays.
func TestConfigIsNeverHalfWritten(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := configPath()
	want := Config{Scale: 3, X: 12, Pace: 2, Places: []float64{0.5}}
	saveConfig(want)
	saveConfig(want)
	if got := loadConfig(); got.Scale != 3 || got.X != 12 || got.Pace != 2 || len(got.Places) != 1 {
		t.Errorf("read back: %+v", got)
	}
	if err := os.Mkdir(p+".new", 0o755); err != nil { // the new file cannot be made
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(p+".new", "x"), nil, 0o644)
	saveConfig(Config{Scale: 1})
	if got := loadConfig(); got.Scale != 3 {
		t.Errorf("the old one is lost: %+v", got)
	}
}
