package main

import (
	"image/color"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Logical canvas (art pixels). The window is CW*scale x CH*scale device-independent pixels.
const (
	CW  = 100
	CH  = 110
	TPS = 30
)

// dt is the simulation step; DEUS_SPEED (testing only) makes time run faster.
var dt = func() float64 {
	if v, err := strconv.ParseFloat(os.Getenv("DEUS_SPEED"), 64); err == nil && v > 0 {
		return v / TPS
	}
	return 1.0 / TPS
}()

type particle struct {
	img          *ebiten.Image
	x, y, vx, vy float64
	life, max    float64
}

type Pet struct {
	anims map[string]*Anim
	zImg  *ebiten.Image
	heart *ebiten.Image
	menu  *Menu
	cfg   Config

	state    string
	phase    int // sub-step for multi-part states (peek)
	t, dur   float64
	anim     string
	frame    int
	frameT   float64
	variant  byte
	flip     bool    // mirror sprite horizontally
	offX     float64 // sprite offset inside canvas (art px)
	offY     float64
	targetX  float64
	vx       float64
	awake    float64 // seconds since last sleep
	lastPick string
	animDone bool    // a "once" animation has finished
	after    string  // state to enter after "stretch"; empty = pick at random
	shift    float64 // temporary window shift that lines up wide strips (DIP)
	parts    []particle
	zTimer   float64

	// window placement (DIP). base = canvas area; actual may be bigger while menu is open.
	baseX, baseY float64
	winW, winH   int
	actX, actY   int
	placed       bool

	// mouse
	pressed      bool
	dragging     bool
	pressSX      float64
	pressSY      float64
	grabX, grabY float64

	quit bool

	fsTimer float64
	hidden  bool
}

func NewPet() *Pet {
	p := &Pet{
		anims:   loadAnims(),
		zImg:    loadImage("z.png"),
		heart:   loadImage("heart.png"),
		cfg:     loadConfig(),
		variant: 'a',
	}
	p.menu = NewMenu(p)
	p.setState("sit")
	if st := os.Getenv("DEUS_STATE"); st != "" { // for testing
		p.setState(st)
	}
	return p
}

// ---------- screen geometry ----------

func dsf() float64 {
	if m := ebiten.Monitor(); m != nil {
		if s := m.DeviceScaleFactor(); s > 0 {
			return s
		}
	}
	return 1
}

func monitorSize() (float64, float64) {
	if m := ebiten.Monitor(); m != nil {
		w, h := m.Size()
		if w > 0 && h > 0 {
			return float64(w), float64(h)
		}
	}
	return 1920, 1080
}

// usable area in DIP, relative to the current monitor
func usable() (x0, y0, x1, y1 float64) {
	mw, mh := monitorSize()
	x0, y0, x1, y1 = 0, 0, mw, mh
	if x, y, w, h, ok := workArea(); ok {
		s := dsf()
		ax0, ay0 := float64(x)/s, float64(y)/s
		ax1, ay1 := float64(x+w)/s, float64(y+h)/s
		// accept only if it looks like it belongs to this monitor
		if ax1-ax0 > mw*0.5 && ay1-ay0 > mh*0.5 && ax1 <= mw+1 && ay1 <= mh+1 {
			x0, y0, x1, y1 = math.Max(0, ax0), math.Max(0, ay0), ax1, ay1
		}
	}
	return
}

func (p *Pet) scale() float64 { return float64(p.cfg.Scale) }
func (p *Pet) baseW() float64 { return CW * p.scale() }
func (p *Pet) baseH() float64 { return CH * p.scale() }

func (p *Pet) floorY() float64 {
	_, _, _, y1 := usable()
	return y1 - p.baseH() - p.cfg.FloorUp
}

func (p *Pet) clampX(x float64) float64 {
	x0, _, x1, _ := usable()
	return math.Max(x0, math.Min(x1-p.baseW(), x))
}

func (p *Pet) place() {
	if !p.placed {
		p.placed = true
		x0, _, x1, _ := usable()
		if p.cfg.X >= 0 {
			p.baseX = p.cfg.X
		} else {
			p.baseX = x1 - p.baseW() - 60
		}
		p.baseX = math.Max(x0, math.Min(x1-p.baseW(), p.baseX))
		p.baseY = p.floorY()
	}
	w, h := int(p.baseW()), int(p.baseH())
	ax, ay := p.baseX, p.baseY
	if p.menu.open {
		mw, mh := p.menu.size()
		if mw+8 > w {
			ax -= float64(mw+8-w) / 2
			w = mw + 8
		}
		if mh+8 > h {
			ay -= float64(mh + 8 - h)
			h = mh + 8
		}
		mwid, mhei := monitorSize()
		ax = math.Max(0, math.Min(mwid-float64(w), ax))
		ay = math.Max(0, math.Min(mhei-float64(h), ay))
	}
	if w != p.winW || h != p.winH {
		p.winW, p.winH = w, h
		ebiten.SetWindowSize(w, h)
	}
	ix, iy := int(math.Round(ax)), int(math.Round(ay))
	if ix != p.actX || iy != p.actY {
		p.actX, p.actY = ix, iy
		ebiten.SetWindowPosition(ix, iy)
	}
}

// ---------- behaviour ----------

func rnd(a, b float64) float64 { return a + rand.Float64()*(b-a) }

func (p *Pet) setAnim(name string) {
	if p.anim != name {
		p.anim = name
		p.frame = rand.Intn(4) // desync loops a bit
		p.frameT = 0
		p.variant = 'a'
		p.animDone = false
		if p.anims[name].Once {
			p.frame = 0
		}
	}
}

// facesLeft tells where the cat looks now; some strips are drawn facing right.
func (p *Pet) facesLeft() bool {
	if p.anim == "siedzi" || p.anim == "czyta" {
		return p.flip
	}
	return !p.flip
}

// stretchArt: the standing cat is 7 art px behind the centre of the "przeciaga" strip.
const stretchArt = 7

// stretch can be started from any state on the floor; next is the state that follows.
func (p *Pet) stretch(next string) {
	p.setState("stretch")
	p.after = next
}

func (p *Pet) setState(s string) {
	left, prev := p.facesLeft(), p.state
	p.baseX -= p.shift
	p.shift, p.after = 0, ""
	p.state, p.t, p.phase = s, 0, 0
	p.offX, p.offY, p.vx = 0, 0, 0
	switch s {
	case "sit":
		p.setAnim("siedzi")
		p.dur = rnd(7, 15)
		p.flip = rand.Intn(2) == 0
		if prev == "walk" || prev == "stretch" {
			p.flip = left // keep looking the same way
		}
	case "lie":
		p.setAnim("lezy")
		p.dur = rnd(12, 24)
		p.flip = rand.Intn(2) == 0
	case "read":
		p.setAnim("czyta")
		p.dur = rnd(14, 28)
		p.flip = rand.Intn(3) == 0
	case "back":
		p.setAnim("tylem")
		p.dur = rnd(6, 12)
		p.flip = rand.Intn(2) == 0
	case "sleep":
		p.setAnim("spi")
		p.dur = rnd(45, 100)
		p.zTimer = 0.5
		p.flip = rand.Intn(2) == 0
	case "wave":
		p.setAnim("macha")
		p.dur = 2.8
		p.flip = false
		p.spawnHeart()
	case "walk":
		p.setAnim("idzie")
		x0, _, x1, _ := usable()
		p.targetX = rnd(x0, x1-p.baseW())
		if math.Abs(p.targetX-p.baseX) < 80 {
			p.targetX = p.clampX(p.baseX + math.Copysign(160, rand.Float64()-0.5))
		}
		p.flip = p.targetX > p.baseX
		p.dur = 60
	case "stretch":
		p.anim = "" // always from the first frame
		p.setAnim("przeciaga")
		p.flip = !left
		p.dur = 60
		p.shift = stretchArt * p.scale()
		if left {
			p.shift = -p.shift
		}
		if p.placed && p.clampX(p.baseX+p.shift) != p.baseX+p.shift {
			// no room for the paws on this side: stretch the other way
			p.flip, p.shift = !p.flip, -p.shift
		}
		p.baseX += p.shift
	case "float":
		p.setAnim("lewituje")
		p.dur = rnd(7, 12)
		p.vx = rnd(-6, 6) * p.scale()
		p.flip = p.vx > 0
	case "peek":
		p.setAnim("idzie")
		_, _, x1, _ := usable()
		p.targetX = x1 - p.baseW()
		p.flip = true
		p.dur = 120
	case "drag":
		p.setAnim("lewituje")
		p.flip = false
	}
}

func (p *Pet) pickNext() {
	type opt struct {
		s string
		w float64
	}
	sleepW := 6.0
	if p.awake > 240 {
		sleepW = 40
	}
	opts := []opt{{"sit", 26}, {"lie", 14}, {"read", 12}, {"back", 6}, {"walk", 20},
		{"float", 7}, {"peek", 5}, {"stretch", 8}, {"sleep", sleepW}}
	total := 0.0
	for _, o := range opts {
		if o.s != p.lastPick {
			total += o.w
		}
	}
	r := rand.Float64() * total
	for _, o := range opts {
		if o.s == p.lastPick {
			continue
		}
		if r -= o.w; r <= 0 {
			p.lastPick = o.s
			p.setState(o.s)
			return
		}
	}
	p.setState("sit")
}

// walkArt is the walking speed in art px/s. It must match the "idzie" strip:
// a planted paw slides back 6.7 px per frame, and 6.7 * 6 fps = 40.
const walkArt = 40

func (p *Pet) walkSpeed() float64 { return walkArt * p.scale() } // DIP per second

func (p *Pet) Update() {
	p.t += dt
	if p.state != "sleep" {
		p.awake += dt
	}
	cur := p.anims[p.anim]

	switch p.state {
	case "sit", "lie", "read", "back":
		if p.t > p.dur {
			p.pickNext()
		}
	case "sleep":
		p.zTimer -= dt
		if p.zTimer <= 0 {
			p.zTimer = rnd(1.1, 1.8)
			p.spawnZ()
		}
		if p.t > p.dur {
			p.awake = 0
			p.stretch("sit")
		}
	case "stretch":
		if p.animDone || p.t > p.dur {
			if p.after != "" {
				p.setState(p.after)
			} else {
				p.pickNext()
			}
		}
	case "wave":
		if p.t > p.dur {
			p.setState("sit")
		}
	case "walk":
		dir := math.Copysign(1, p.targetX-p.baseX)
		p.baseX += dir * p.walkSpeed() * dt
		if (dir > 0 && p.baseX >= p.targetX) || (dir < 0 && p.baseX <= p.targetX) || p.t > p.dur {
			p.baseX = p.clampX(p.targetX)
			p.offY = 0
			p.pickNext()
		}
	case "float":
		lift := math.Min(1, math.Min(p.t, p.dur-p.t)/0.9)
		lift = math.Max(0, lift)
		p.offY = -lift * (6 + math.Sin(p.t*2.3)*2.5)
		p.baseX = p.clampX(p.baseX + p.vx*dt)
		if p.t > p.dur {
			p.offY = 0
			p.pickNext()
		}
	case "peek":
		p.updatePeek(cur)
	case "drag":
		p.offY = math.Sin(p.t*3) * 1.5
	}

	// animation frames
	p.frameT += dt
	if cur = p.anims[p.anim]; p.frameT >= cur.Hold(p.frame) {
		p.frameT -= cur.Hold(p.frame)
		p.frame++
		if cur.Once && p.frame >= cur.Frames {
			p.frame = cur.Frames - 1
			p.animDone = true
		}
		if p.frame >= cur.Frames {
			p.frame = 0
			p.variant = 'a'
			if cur.Blink && rand.Float64() < 0.35 {
				p.variant = 'b'
			}
		}
	}

	// particles
	alive := p.parts[:0]
	for _, q := range p.parts {
		q.life += dt
		q.x += q.vx * dt
		q.y += q.vy * dt
		if q.img == p.zImg {
			q.vx = math.Sin(q.life*2.5) * 4
		}
		if q.life < q.max {
			alive = append(alive, q)
		}
	}
	p.parts = alive
}

func (p *Pet) updatePeek(cur *Anim) {
	_, _, x1, _ := usable()
	edge := x1 - p.baseW()
	switch p.phase {
	case 0: // walk to the right edge of the screen
		p.baseX += p.walkSpeed() * dt
		if p.baseX >= edge {
			p.baseX = edge
			p.phase, p.t = 1, 0
		}
	case 1: // keep walking: slide out of the window = off the screen
		p.offX += walkArt * dt
		if p.offX > CW/2+float64(cur.W)/2+2 {
			p.phase, p.t = 2, 0
			p.dur = rnd(1.5, 3.5)
		}
	case 2: // hidden
		if p.t > p.dur {
			p.setAnim("zagladanie")
			p.flip = false
			p.offY = 0
			p.offX = float64(p.anims["zagladanie"].W)
			p.phase, p.t = 3, 0
		}
	case 3: // peek in
		w := float64(cur.W)
		k := math.Min(1, p.t/0.8)
		p.offX = w * (1 - easeOut(k))
		if k >= 1 {
			p.phase, p.t = 4, 0
			p.dur = rnd(4, 7)
		}
	case 4: // look
		p.offX = 0
		if p.t > p.dur {
			p.phase, p.t = 5, 0
		}
	case 5: // hide again
		w := float64(cur.W)
		k := math.Min(1, p.t/0.5)
		p.offX = w * easeIn(k)
		if k >= 1 {
			p.phase, p.t = 6, 0
			p.dur = rnd(0.8, 1.8)
		}
	case 6:
		if p.t > p.dur {
			p.setAnim("idzie")
			p.flip = false
			p.offX = CW/2 + float64(p.anims["idzie"].W)/2 + 2
			p.phase, p.t = 7, 0
		}
	case 7: // walk back in from the edge
		p.offX -= walkArt * dt
		if p.offX <= 0 {
			p.offX = 0
			p.setState("walk")
			x0, _, _, _ := usable()
			p.targetX = rnd(x0, edge-120)
			p.flip = false
		}
	}
}

func easeOut(k float64) float64 { return 1 - (1-k)*(1-k) }
func easeIn(k float64) float64  { return k * k }

func (p *Pet) spriteRect() (sx, sy float64, a *Anim) {
	a = p.anims[p.anim]
	if p.anim == "zagladanie" {
		sx = CW - float64(a.W) + 3 + p.offX // the strip has 3 px of empty padding; the cat must touch the screen edge
	} else {
		sx = math.Floor((CW-float64(a.W))/2) + p.offX
	}
	sy = CH - float64(a.H) - 1 + math.Round(p.offY)
	return
}

func (p *Pet) spawnZ() {
	sx, sy, a := p.spriteRect()
	hx := sx + float64(a.W)*0.62
	if p.flip {
		hx = sx + float64(a.W)*0.38
	}
	p.parts = append(p.parts, particle{img: p.zImg, x: hx, y: sy + 6, vy: -5.5, max: 3.2})
}

func (p *Pet) spawnHeart() {
	sx, sy, a := p.spriteRect()
	p.parts = append(p.parts, particle{img: p.heart, x: sx + float64(a.W)*0.72, y: sy + 4, vy: -9, max: 1.8})
}

// ---------- input ----------

// cursor in DIP relative to the actual window
func cursorDIP() (float64, float64) {
	cx, cy := ebiten.CursorPosition()
	s := dsf()
	return float64(cx) / s, float64(cy) / s
}

// canvas origin inside the actual window (DIP)
func (p *Pet) canvasOrigin() (float64, float64) {
	return p.baseX - float64(p.actX), p.baseY - float64(p.actY)
}

func (p *Pet) hitCat(dx, dy float64) bool {
	ox, oy := p.canvasOrigin()
	lx := (dx - ox) / p.scale()
	ly := (dy - oy) / p.scale()
	sx, sy, a := p.spriteRect()
	ux := int(math.Floor(lx - sx))
	uy := int(math.Floor(ly - sy))
	if p.flip {
		ux = a.W - 1 - ux
	}
	// be a little generous: accept a hit within 2 art pixels of an opaque one
	for _, d := range [][2]int{{0, 0}, {2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
		if a.Opaque(p.variant, p.frame, ux+d[0], uy+d[1]) {
			return true
		}
	}
	return false
}

func (p *Pet) handleInput() {
	mx, my := cursorDIP()

	if p.menu.open {
		p.menu.handle(mx, my)
		return
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) && p.hitCat(mx, my) {
		if p.state == "walk" || p.state == "float" || p.state == "peek" || p.state == "drag" || p.state == "stretch" {
			p.baseY = p.floorY()
			p.setState("sit")
		}
		p.menu.Open()
		return
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && p.hitCat(mx, my) && p.state != "peek" {
		p.pressed = true
		p.dragging = false
		p.grabX, p.grabY = mx, my
		p.pressSX, p.pressSY = float64(p.actX)+mx, float64(p.actY)+my
	}
	if p.pressed {
		wx, wy := ebiten.WindowPosition()
		sx, sy := float64(wx)+mx, float64(wy)+my
		if !p.dragging && math.Hypot(sx-p.pressSX, sy-p.pressSY) > 5 {
			p.dragging = true
			p.setState("drag")
		}
		if p.dragging {
			mw, mh := monitorSize()
			p.baseX = math.Max(-p.baseW()/3, math.Min(mw-p.baseW()*2/3, sx-p.grabX))
			p.baseY = math.Max(-p.baseH()/3, math.Min(mh-p.baseH(), sy-p.grabY))
		}
		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			p.pressed = false
			if p.dragging {
				p.dragging = false
				_, _, _, y1 := usable()
				up := y1 - p.baseH() - p.baseY
				if up < 16 {
					up = 0
				}
				p.cfg.FloorUp = up
				p.baseX = p.clampX(p.baseX)
				p.baseY = p.floorY()
				p.cfg.X = p.baseX
				saveConfig(p.cfg)
				p.setState("sit")
			} else {
				p.click()
			}
		}
	}
}

func (p *Pet) click() {
	if p.state == "sleep" {
		p.awake = 0
		p.setState("wave")
		return
	}
	p.setState("wave")
}

// ---------- ebiten.Game ----------

func (p *Pet) Tick() error {
	// step aside while a game or video runs fullscreen (Windows)
	p.fsTimer -= 1.0 / TPS
	if p.fsTimer <= 0 {
		p.fsTimer = 1
		if fs := otherAppFullscreen(); fs != p.hidden {
			p.hidden = fs
			ebiten.SetWindowVisible(!fs)
		}
	}
	if p.hidden {
		return nil
	}
	p.handleInput()
	if !p.menu.open {
		p.Update()
	}
	if p.state != "drag" && p.state != "float" {
		// stay on the floor (e.g. after scale change or screen change)
		p.baseY = p.floorY()
	}
	p.place()
	if p.quit {
		p.cfg.X = p.baseX
		saveConfig(p.cfg)
		return ebiten.Termination
	}
	return nil
}

func (p *Pet) Draw(screen *ebiten.Image) {
	s := dsf()
	px := p.scale() * s
	ox, oy := p.canvasOrigin()
	ox, oy = ox*s, oy*s

	sx, sy, a := p.spriteRect()
	img := a.Frame(p.variant, p.frame)
	op := &ebiten.DrawImageOptions{}
	if p.flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(a.W), 0)
	}
	op.GeoM.Translate(math.Round(sx), sy)
	op.GeoM.Scale(px, px)
	op.GeoM.Translate(math.Round(ox), math.Round(oy))
	// clip to canvas so the cat can hide behind the screen edge while peeking
	canvas := screen
	if p.state == "peek" {
		r := screenRect(ox, oy, CW*px, CH*px)
		canvas = screen.SubImage(r).(*ebiten.Image)
	}
	canvas.DrawImage(img, op)

	for _, q := range p.parts {
		o := &ebiten.DrawImageOptions{}
		o.GeoM.Translate(math.Round(q.x), math.Round(q.y))
		o.GeoM.Scale(px, px)
		o.GeoM.Translate(math.Round(ox), math.Round(oy))
		alpha := 1.0
		if q.life > q.max*0.6 {
			alpha = 1 - (q.life-q.max*0.6)/(q.max*0.4)
		}
		if q.life < 0.3 {
			alpha = q.life / 0.3
		}
		o.ColorScale.ScaleAlpha(float32(alpha))
		screen.DrawImage(q.img, o)
	}

	if p.menu.open {
		p.menu.Draw(screen)
	}
}

func (p *Pet) Layout(ow, oh int) (int, int) {
	s := dsf()
	return int(math.Ceil(float64(ow) * s)), int(math.Ceil(float64(oh) * s))
}

var _ = color.RGBA{}
