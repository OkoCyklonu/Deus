package main

import (
	"testing"
	"time"
)

// On Hyprland the window is small and gets room for the fireworks only for the show. That room
// has to stay until the last sparks have gone out, or they are cut off.
func TestRoomForTheLastSparks(t *testing.T) {
	old := clock
	defer func() { clock = old }()
	clock = func() time.Time { return time.Date(2027, 1, 1, 0, 11, 0, 0, time.Local) } // it is over

	p := NewPet()
	p.cfg = Config{Scale: 2, X: -1, Pace: paceNormal, NewYear: 2027}
	p.tall = false
	small := int(p.baseH())

	p.fire.on = true
	p.launch()
	p.updateFire()
	if p.fire.on {
		t.Fatal("the show should have ended")
	}
	for i := 0; len(p.fire.rockets)+len(p.fire.sparks) > 0; i++ {
		if _, h := p.windowSize(); h != small+giftRoom*p.cfg.Scale {
			t.Fatalf("%.1f s after the end: %d rockets and %d sparks in the air, but the window is %d high",
				float64(i)*dt, len(p.fire.rockets), len(p.fire.sparks), h)
		}
		if i > 10*TPS {
			t.Fatal("the sparks never go out")
		}
		p.updateFire()
	}
	if _, h := p.windowSize(); h != small {
		t.Fatalf("the window should be small again, it is %d high", h)
	}
}
