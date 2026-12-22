package main

import (
	"encoding/json"
	"image"
	"image/color"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// On the birthday a present waits instead of the cat, every time the program starts. It hops
// until it is clicked; then the lid flies off, the cat jumps out and waves, butterflies come
// out and the wishes light up like runes. If the program is running at midnight, the cat
// turns into the present by itself. The picture, the times and the numbers are the same as in
// prezent() in zrodla/grafika/probka_pomysly.py. For testing: DEUS_STATE=present.

const (
	birthMonth = time.March
	birthDay   = 6
)

// All times in seconds from the click.
const (
	giftOpen  = 0.45 // it shakes first
	giftWave  = giftOpen + 0.9
	giftWords = giftOpen + 1.6
	giftGo    = giftOpen + 6.4 // the box goes up in smoke, the cat stays
	giftEnd   = giftGo + 1.6

	giftRoom = 34 // art px needed above the canvas
	giftHop  = 1.6
	giftCalm = 24.0 // after that long it hops less often
	giftRest = 4 * giftHop

	boxW, boxH, lidW = 62, 36, 68
	giftX            = CW / 2
	giftFloor        = CH - 1

	puffCover = 0.15 // the smoke hides what is behind it
	puffLife  = 1.5
)

type gift struct {
	year    int // when it was last given
	fromCat bool

	box, lid, spin *ebiten.Image
	dark           *ebiten.Image // inside of the box
	sign           *image.NRGBA
	words, smoke   *ebiten.Image
	wordsDone      bool
	Moths          [][5]float64   `json:"moths"` // x, side, delay, height, phase
	Puffs          [][][8]float64 `json:"puffs"` // balls: dx, dy, r, life, up, phase, ex, ey
}

func (g *gift) load() {
	raw, err := assetFS.ReadFile("assets/prezent.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, g); err != nil {
		panic(err)
	}
	g.box, g.lid, g.sign = loadImage("prezent.png"), loadImage("wieczko.png"), loadPNG("napis.png")
	g.dark = ebiten.NewImage(1, 1)
	g.dark.Fill(color.RGBA{40, 27, 26, 255})
	g.spin = ebiten.NewImage(90, 90)
	g.words = ebiten.NewImage(g.sign.Rect.Dx()+2*signPad, g.sign.Rect.Dy()+2*signPad)
	g.smoke = ebiten.NewImage(smokeW, smokeH)
}

func isBirthday(t time.Time) bool { return t.Month() == birthMonth && t.Day() == birthDay }

// giftDue: it is the day, and this run has not given the present yet.
func (p *Pet) giftDue() bool {
	now := time.Now()
	return isBirthday(now) && p.gift.year != now.Year()
}

// startGift is called by setState.
func (p *Pet) startGift() {
	p.gift.year = time.Now().Year()
	p.gift.fromCat = p.placed // false when the program has just started
	p.gift.wordsDone = false
	p.flip = false
	p.setAnim("siedzi")
}

func (p *Pet) openGift() {
	if p.phase == 0 {
		p.phase, p.t = 1, 0
	}
}

// inBox: the box is on the screen, and the cat (if it can be seen at all) sits inside.
func (p *Pet) inBox() bool {
	if p.state != "present" {
		return false
	}
	if p.phase == 0 {
		return !p.gift.fromCat || p.t >= puffCover
	}
	return p.t < giftGo+puffCover
}

func (p *Pet) updateGift() {
	if p.inBox() {
		p.frame, p.frameT, p.variant = 0, 0, 'a' // the cat will start from its rest pose
	}
	if p.phase == 1 && p.t > giftEnd {
		if len(p.queue) == 0 {
			p.setState("sit")
		} else if p.loopStart() {
			p.next()
		}
	}
}

// giftJump: how high the box is and how much it is squashed.
func giftJump(t float64) (up, k float64) {
	period := giftHop
	if t > giftCalm {
		t, period = t-giftCalm, giftRest
	}
	t = math.Mod(t, period)
	for _, h := range [][2]float64{{0.7, 9}, {1.15, 5}} {
		t0, d := h[0], 0.2+h[1]*0.016
		switch {
		case t >= t0-0.12 && t < t0:
			return 0, 1 - 0.1*math.Sin((t-t0+0.12)/0.12*math.Pi/2)
		case t >= t0 && t < t0+d:
			u := (t - t0) / d
			return h[1] * 4 * u * (1 - u), 1.05
		case t >= t0+d && t < t0+d+0.14:
			return 0, 0.92
		}
	}
	return 0, 1
}

// artDrawer draws pictures at whole art pixels of the canvas.
func artDrawer(dst layer, ox, oy, px float64) func(im *ebiten.Image, x, y, kx, ky, alpha float64) {
	return func(im *ebiten.Image, x, y, kx, ky, alpha float64) {
		if alpha <= 0 {
			return
		}
		o := &ebiten.DrawImageOptions{}
		o.GeoM.Scale(kx, ky)
		o.GeoM.Translate(math.Round(x), math.Round(y))
		o.GeoM.Scale(px, px)
		o.GeoM.Translate(math.Round(ox), math.Round(oy))
		o.ColorScale.ScaleAlpha(float32(alpha))
		dst.DrawImage(im, o)
	}
}

// drawBox draws the present and the cat in it.
func (p *Pet) drawBox(dst layer, ox, oy, px float64) {
	put := artDrawer(dst, ox, oy, px)
	g, t := &p.gift, p.t
	up, k, shake, tilt := 0.0, 1.0, 0.0, 0.0
	if p.phase == 0 {
		if up, k = giftJump(t); up > 0 {
			tilt = math.Round(math.Sin(t*34) * 1.2)
		}
	} else if t < giftOpen {
		shake = math.Round(math.Sin(t*60) * 1.6)
	}
	const rim = giftFloor - boxH
	open := p.phase == 1 && t >= giftOpen
	if open {
		put(g.dark, giftX-boxW/2+2, rim-2, boxW-4, 3, 1)
		p.drawInside(put, rim)
	}
	w, h := math.Round(boxW*(1+(1-k)*0.5)), math.Round(boxH*k)
	put(g.box, giftX-math.Floor(w/2)+shake+tilt, giftFloor-h-math.Round(up), w/boxW, h/boxH, 1)
	if !open {
		put(g.lid, giftX-lidW/2+2*shake+tilt, giftFloor-h-math.Round(up)-float64(g.lid.Bounds().Dy())+4, 1, 1, 1)
	}
}

// drawInside draws the cat jumping up like on a spring; the box hides everything below the rim.
func (p *Pet) drawInside(put func(im *ebiten.Image, x, y, kx, ky, alpha float64), rim int) {
	a, i, x := p.anims["siedzi"], 0, 0
	if t := p.t - giftWave; t > 0 && p.t < giftGo-0.8 {
		wave := p.anims["macha"]
		total := 0.0
		for f := range wave.Frames {
			total += wave.Hold(f)
		}
		if t = math.Mod(t, total+0.5); t < total {
			x = a.Out - wave.In // both poses stand in the same place
			a = wave
			for t >= a.Hold(i) {
				t -= a.Hold(i)
				i++
			}
		}
	}
	s := p.t - giftOpen
	rise := 1 - math.Exp(-5.2*s)*math.Cos(s*8.5)
	top := giftFloor + int(math.Round((1-rise)*64)) + 2 - a.H - 10
	im := a.Frame('a', i)
	b := im.Bounds()
	if show := min(a.H, rim+1-top); show > 0 {
		b.Max.Y = b.Min.Y + show
		put(im.SubImage(b).(*ebiten.Image), float64(giftX-a.W/2+x), float64(top), 1, 1, 1)
	}
}

// drawWishes draws what is in front: the flying lid, the smoke, the butterflies and the words.
func (p *Pet) drawWishes(dst layer, ox, oy, px float64) {
	put := artDrawer(dst, ox, oy, px)
	g := &p.gift
	if p.phase == 0 {
		if g.fromCat {
			p.drawPuff(put, 2, giftFloor-43, p.t)
		}
		return
	}
	s := p.t - giftOpen
	if s >= 0 && s < 1 {
		// turned in art pixels, so that it stays pixel art
		g.spin.Clear()
		o := &ebiten.DrawImageOptions{}
		o.GeoM.Translate(-lidW/2, -float64(g.lid.Bounds().Dy())/2)
		o.GeoM.Rotate(s * 210 * math.Pi / 180)
		o.GeoM.Translate(45, 45)
		g.spin.DrawImage(g.lid, o)
		repainted++
		put(g.spin, giftX-45+70*s, giftFloor-boxH-8-45-150*s+190*s*s, 1, 1, 1-smooth((s-0.5)/0.4))
	}
	p.drawPuff(put, 0, giftFloor-boxH-4, s+0.05)
	p.drawPuff(put, 1, giftFloor-20, p.t-giftGo)
	for _, m := range g.Moths {
		u := (s - 0.15 - m[2]) / 6.2
		if u <= 0 || u >= 1 {
			continue
		}
		x := giftX + m[0] + m[1]*62*smooth(u*5) + math.Sin(p.t*1.7+m[4])*9
		y := boxH + m[3]*smooth(u*5)*0.95 + math.Sin(p.t*2.3+m[4]*2)*5
		put(p.bookImg[[]int{0, 1, 2, 1}[int(p.t*13+m[4])%4]], x-5, giftFloor-y, 1, 1, math.Min(1, math.Min(u*14, (1-u)*8)))
	}
	if p.t > giftWords {
		p.lightWords(p.t - giftWords)
		put(g.words, float64(giftX-g.sign.Rect.Dx()/2-signPad), giftFloor-132-signPad, 1, 1, 1-smooth((p.t-giftGo-0.6)/0.9))
	}
}

const signPad = 10 // room for the glow

// lightWords lights the letters one after another, t seconds after the first.
func (p *Pet) lightWords(t float64) {
	g := &p.gift
	if g.wordsDone {
		return
	}
	w, h := g.sign.Rect.Dx()+2*signPad, g.sign.Rect.Dy()+2*signPad
	alpha := make([]float64, w*h)
	g.wordsDone = true
	for y := range g.sign.Rect.Dy() {
		for x := range g.sign.Rect.Dx() {
			if c := g.sign.NRGBAAt(x, y); c.A > 0 {
				on := smooth((t - float64(c.R-1)*0.07) / 0.22)
				alpha[(y+signPad)*w+x+signPad] = 255 * on
				if on < 1 {
					g.wordsDone = false
				}
			}
		}
	}
	near, wide := blur(alpha, w, h, 1.1), blur(alpha, w, h, 3)
	pix := make([]byte, 4*w*h)
	for i := range alpha {
		a, b := math.Min(170, 0.6*near[i]+0.7*wide[i])/255, alpha[i]/255
		for k, c := range [4][2]uint8{{runeGlow.R, 190}, {runeGlow.G, 255}, {runeGlow.B, 178}, {255, 255}} {
			pix[i*4+k] = uint8(float64(c[0])*a*(1-b) + float64(c[1])*b)
		}
	}
	g.words.WritePixels(pix)
	repainted++
}

// ---- the cartoon puff of smoke

const (
	smokeX = -MX // where its picture begins on the canvas
	smokeY = -giftRoom
	smokeW = CW + 2*MX
	smokeH = CH + giftRoom
)

// puffTones: how much smaller the circle is, how far it moves towards the light, its colour.
// All the shadows are drawn first and all the lights last, so the balls look like one cloud.
var puffTones = []struct {
	k, off float64
	col    color.RGBA
}{
	{1, 0, color.RGBA{124, 93, 76, 255}},
	{0.94, 0.06, color.RGBA{185, 149, 125, 255}},
	{0.84, 0.16, color.RGBA{213, 175, 146, 255}},
	{0.68, 0.3, color.RGBA{230, 196, 167, 255}},
	{0.46, 0.46, color.RGBA{243, 214, 187, 255}},
}

// drawPuff draws puff n around (the middle of the box, y), s seconds after it began.
func (p *Pet) drawPuff(put func(im *ebiten.Image, x, y, kx, ky, alpha float64), n int, y, s float64) {
	if paintPuff(p.gift.smoke, p.gift.Puffs[n], giftX, y, smokeX, smokeY, s) {
		put(p.gift.smoke, smokeX, smokeY, 1, 1, puffAlpha(s))
	}
}

func puffAlpha(s float64) float64 { return 1 - 0.8*smooth((s-0.45)/0.65) }

// paintPuff paints the smoke around (cx, cy) into im, whose corner is at (x0, y0) of the canvas,
// s seconds after it began; false when there is none.
func paintPuff(im *ebiten.Image, puff [][8]float64, cx, cy, x0, y0, s float64) bool {
	if s < 0 || s >= puffLife {
		return false
	}
	pop := 1 - math.Pow(1-clamp01((s+0.05)/0.16), 3) // there almost at once
	pop += 0.07 * math.Sin(clamp01((s-0.1)/0.2)*math.Pi)
	var balls [][3]float64
	for _, b := range puff {
		dx, dy, r, life, up, ph, ex, ey := b[0], b[1], b[2], b[3], b[4], b[5], b[6], b[7]
		if s >= life {
			continue
		}
		u := clamp01((s - 0.28) / (life - 0.28))
		far := pop * (1 + 0.75*(1-(1-u)*(1-u)))
		shrink := pop * (1 - 0.55*u)
		if r *= pop * (1 - math.Pow(u, 1.9)); r > 0.7 {
			balls = append(balls, [3]float64{cx + dx*far + ex*shrink + math.Sin(ph+s*4)*2*u,
				math.Min(cy+dy*far+ey*shrink, giftFloor-r*0.55) - up*math.Pow(u, 1.5), r})
		}
	}
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	pix := make([]byte, 4*w*h)
	for _, t := range puffTones {
		for _, b := range balls {
			r := b[2] * t.k
			if r < 0.8 {
				continue
			}
			x, y := b[0]-b[2]*t.off*0.8-x0, b[1]-b[2]*t.off-y0
			for v := max(0, int(math.Ceil(y-r))); v <= min(h-1, int(giftFloor-1-y0), int(math.Floor(y+r))); v++ {
				half := math.Sqrt(math.Max(0, r*r-(float64(v)-y)*(float64(v)-y)))
				for u := max(0, int(math.Ceil(x-half))); u <= min(w-1, int(math.Floor(x+half))); u++ {
					i := 4 * (v*w + u)
					pix[i], pix[i+1], pix[i+2], pix[i+3] = t.col.R, t.col.G, t.col.B, 255
				}
			}
		}
	}
	im.WritePixels(pix)
	repainted++
	return true
}
