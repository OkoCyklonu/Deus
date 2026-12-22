package main

import "math"

// The favourite place: the cat remembers where it was put with the mouse and likes the spot where
// that happens most often. It comes back there now and then, above all to sleep. Only the place
// along the floor counts; how high the floor is was always settled by the last put.

const (
	placesKept = 12
	placeNear  = 0.08 // of the screen: as good as the same place
	placeFade  = 0.85 // every newer put makes the older ones count less
	homeNear   = 64.0 // art px: the shortest walk is not much shorter
)

// homeFirst: the chance that the cat goes to its place before doing it there.
var homeFirst = map[string]float64{"walk": 0.5, "sleep": 0.7, "lie": 0.25, "read": 0.25}

// likePlace is called when the mouse lets go of the cat.
func (p *Pet) likePlace() {
	x0, _, x1, _ := usable()
	at := (p.baseX + p.baseW()/2 - x0) / (x1 - x0)
	p.cfg.Places = append(p.cfg.Places, math.Round(at*1000)/1000)
	if n := len(p.cfg.Places); n > placesKept {
		p.cfg.Places = p.cfg.Places[n-placesKept:]
	}
}

// favourite is the middle of the spot with the most puts, as a part of the width of the screen.
func favourite(places []float64) (at float64, ok bool) {
	best := 0.0
	for _, a := range places {
		sum, all, w := 0.0, 0.0, 1.0
		for i := len(places) - 1; i >= 0; i-- { // the newest first
			if math.Abs(places[i]-a) <= placeNear {
				sum, all = sum+w*places[i], all+w
			}
			w *= placeFade
		}
		if all > best {
			best, at, ok = all, sum/all, true
		}
	}
	return
}

// homeAway is how far (art px, to the right) the favourite place is; 0 = here, or there is none.
func (p *Pet) homeAway() float64 {
	at, ok := favourite(p.cfg.Places)
	if !ok {
		return 0
	}
	x0, _, x1, _ := usable()
	d := (p.clampX(x0+at*(x1-x0)-p.baseW()/2) - p.baseX) / p.scale()
	if math.Abs(d) < homeNear {
		return 0
	}
	return d
}
