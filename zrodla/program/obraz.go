package main

import (
	"image"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// Saving power. Every redrawn frame costs three times: here, in the X server and in the
// compositor, and the cat changes its pose only a few times a second. So Draw does not paint
// at once, it makes a list of what should be on the screen, and the list is painted only when
// it differs from the last one. Without painting the engine does not touch the window either
// (SetScreenClearedEveryFrame(false) in main.go).

type drawing struct {
	img    *ebiten.Image
	geo    ebiten.GeoM
	color  ebiten.ColorScale
	filter ebiten.Filter
	clip   image.Rectangle // empty = whole screen
}

// repainted counts the changes inside the pictures that are made on the fly (halo, smoke...).
// Whoever changes such a picture must increase it.
var repainted int

type picture struct {
	now, last []drawing
	version   int
	size      image.Point
	at        time.Time
}

// layer is what the drawing functions paint on.
type layer struct {
	pic  *picture
	clip image.Rectangle
}

func (l layer) DrawImage(im *ebiten.Image, o *ebiten.DrawImageOptions) {
	l.pic.now = append(l.pic.now, drawing{im, o.GeoM, o.ColorScale, o.Filter, l.clip})
}

// paint puts the list on the screen if anything has changed. Once a second it paints anyway,
// in case the system has lost our picture.
func (c *picture) paint(dst *ebiten.Image) {
	size := dst.Bounds().Size()
	if slices.Equal(c.now, c.last) && c.version == repainted && c.size == size && time.Since(c.at) < time.Second {
		c.now = c.now[:0]
		return
	}
	dst.Clear()
	for _, d := range c.now {
		to := dst
		if !d.clip.Empty() {
			to = dst.SubImage(d.clip).(*ebiten.Image)
		}
		o := &ebiten.DrawImageOptions{GeoM: d.geo, ColorScale: d.color, Filter: d.filter}
		to.DrawImage(d.img, o)
	}
	c.now, c.last = c.last[:0], c.now
	c.version, c.size, c.at = repainted, size, time.Now()
}

// slowTicks: nothing moves fast on the sleeping cat, so it is painted only every so many ticks. The
// engine makes up for at most 5 ticks at once, see loopStep.
const slowTicks = 3

// nobodyAfter (s): so long without a touch, and even the loop may slow down.
const nobodyAfter = 60

// dozes: the cat sleeps and nobody wants anything from it.
func (p *Pet) dozes() bool {
	return p.state == "sleep" && !p.menu.open && !p.pressed && !p.blank && p.blankIn == 0
}

// loopStep is the time between two turns of the main loop. It makes up for the missed ticks, so
// the time goes on as usual; only a click would be noticed a little later.
func (p *Pet) loopStep() time.Duration {
	if p.dozes() && p.company.idle > nobodyAfter {
		return slowTicks * time.Second / TPS
	}
	return time.Second / TPS
}

// scratch is an empty RGBA picture to paint on and pass to WritePixels, which copies it.
func scratch(w, h int) []byte {
	n := 4 * w * h
	if cap(scratchPix) < n {
		scratchPix = make([]byte, n)
	}
	pix := scratchPix[:n]
	clear(pix)
	return pix
}

var scratchPix []byte

// pacer makes the main loop run TPS times a second instead of with every refresh of the
// display: nothing changes between two ticks.
type pacer struct{ next time.Time }

// waitStep: with the menu open or the mouse held the loop runs at
// the display's pace, and where vsync is off (Windows) this is what keeps it at 60 frames.
func (c *pacer) waitStep(step time.Duration) {
	now := time.Now()
	if c.next = c.next.Add(step); c.next.After(now) && c.next.Sub(now) <= step {
		time.Sleep(c.next.Sub(now))
	} else {
		c.next = now
	}
}
