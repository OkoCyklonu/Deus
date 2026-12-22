package main

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"os"
	"runtime/debug"
	"slices"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Logical canvas (art pixels). The window is the canvas with a margin of MX on both
// sides, times scale, in device-independent pixels.
const (
	CW  = 100
	CH  = 110
	MX  = 28 // room for shiftArt, see slack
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
	strip        []*ebiten.Image // played once over the life of the particle
	x, y, vx, vy float64
	life, max    float64
	drag         float64 // how fast it slows down, 1/s
}

type Pet struct {
	brain // what it does and what comes next, see mozg.go

	anims    map[string]*Anim
	zImg     *ebiten.Image
	heart    *ebiten.Image
	heartDue bool            // a click asked for a wave: the heart appears when it starts
	smoke    []*ebiten.Image // a puff growing and falling apart
	puff     []*ebiten.Image // one round ball of the sneeze cloud
	moth     []*ebiten.Image // butterfly: wings open, half, closed
	hue      float64         // colour of its wings, 0-360, see newMoth
	halo     halo            // runes around the head while reading

	bookImg  []*ebiten.Image // the butterfly from the book, see motyl.go
	bookMoth bool            // it comes out during this reading
	bookT    float64         // since it left the book, 0 = not yet

	leaf    leaf // see lisc.go
	leafImg []*ebiten.Image
	spark   [][]*ebiten.Image

	gift gift // see prezent.go

	menu *Menu
	cfg  Config

	phase    int // sub-step for multi-part states (peek)
	anim     string
	frame    int
	frameT   float64
	variant  byte
	flip     bool    // mirror sprite horizontally
	offX     float64 // sprite offset inside canvas (art px)
	offY     float64
	targetX  float64
	vx       float64
	animDone bool // a "once" animation has finished
	parts    []particle
	zTimer   float64

	// window placement (DIP). base = canvas area; actual may be bigger while menu is open.
	baseX, baseY float64
	winW, winH   int
	actX, actY   int
	placed       bool
	// slack is how far (DIP) the canvas stands from the middle of the window. A moved
	// window shows its old picture for one more frame, so a new pose must never move it:
	// the canvas is shifted inside the window instead, and walking evens it out.
	slack int
	winX  int // left edge of the window when the menu is closed
	// tall: the window always has room for the menu, so opening it changes neither the
	// size nor the position (the old picture would be seen in the wrong place for a few
	// frames). Clicks above the cat go through, see setInputArea.
	tall    bool
	blink   bool // see blinkOnResize
	blankIn int  // ticks left until a window of another size may be shown, see resize
	blank   bool

	// mouse
	pressed      bool
	dragging     bool
	pressSX      float64
	pressSY      float64
	grabX, grabY float64

	hat   hat       // see czapka.go
	fire  fireworks // see fajerwerki.go
	water water     // see woda.go

	pet     petting   // see glaskanie.go
	company company   // see powitanie.go
	window  newWindow // see okno.go
	turnTo  float64   // the side to turn to when it turns its back next: -1, 1, 0 = any

	quit bool

	pic  picture // see obraz.go
	loop pacer

	ticks int // since the start
	// the last Draw that was not left out, see dozes
	painted    int
	drawnState string

	fsTimer float64
	hidden  bool
}

func NewPet() *Pet {
	p := &Pet{
		anims:   loadAnims(),
		zImg:    loadImage("z.png"),
		heart:   loadImage("heart.png"),
		smoke:   loadStrip("dym.png", 6),
		puff:    loadStrip("klebek.png", 7),
		bookImg: loadStrip("motylek_lisc.png", 3),
		leafImg: loadStrip("lisc.png", 9),
		spark:   loadSparks(),
		cfg:     loadConfig(),
		variant: 'a',
	}
	p.brain = *newBrain(p.cfg.Pace)
	p.menu = NewMenu(p)
	p.tall = canSetInputArea()
	p.blink = blinkOnResize()
	p.gift.load()
	p.hat.load()
	p.water.load()
	p.pet.load()
	p.setState("sit")
	if p.giftDue() {
		p.setState("present")
	}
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

// screen remembers the usable area: the system is asked for it once a second, or when the
// monitor has changed.
var screen struct {
	mw, mh, scale  float64
	x0, y0, x1, y1 float64
	at             time.Time
}

// usable area in DIP, relative to the current monitor
func usable() (x0, y0, x1, y1 float64) {
	c := &screen
	mw, mh := monitorSize()
	if s := dsf(); mw != c.mw || mh != c.mh || s != c.scale || time.Since(c.at) > time.Second {
		c.mw, c.mh, c.scale, c.at = mw, mh, s, time.Now()
		c.x0, c.y0, c.x1, c.y1 = askUsable(mw, mh, s)
	}
	return c.x0, c.y0, c.x1, c.y1
}

func askUsable(mw, mh, s float64) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = 0, 0, mw, mh
	if x, y, w, h, ok := workArea(); ok {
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

func (p *Pet) margin() int { return MX * p.cfg.Scale }

// center puts the canvas back in the middle of the window.
func (p *Pet) center() {
	p.slack = 0
	p.winX = int(math.Round(p.baseX)) - p.margin()
}

// follow moves the window after the cat and uses the movement to bring slack back to 0.
func (p *Pet) follow() {
	x, m := int(math.Round(p.baseX)), p.margin()
	want := x - m - p.slack
	if d := want - p.winX; d != 0 {
		dir := 1
		if d < 0 {
			dir = -1
		}
		if behind := -dir * p.slack; behind > 0 {
			// the cat catches up with the middle while the window stands still
			p.slack += dir * min(behind, dir*d)
		} else if -behind > 4*p.cfg.Scale {
			// the window goes a little faster than the cat; too little to be seen
			p.slack -= dir * max(1, p.cfg.Scale/2)
		}
	}
	p.slack = max(-m, min(m, p.slack))
	p.winX = x - m - p.slack
	if p.state != "drag" { // keep the whole window on the screen
		x0, _, x1, _ := usable()
		w := int(p.baseW()) + 2*m
		p.winX = max(int(math.Ceil(x0)), min(int(x1)-w, p.winX))
		p.slack = x - m - p.winX
	}
}

// menuAbove is how much of the cat (art px) stays visible below the menu.
const menuAbove = 88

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
		p.center()
	}
	p.follow()
	if p.blankIn > 0 {
		p.blankIn--
		if p.blankIn == blankAfter {
			p.resize()
		} else if p.blankIn == 0 {
			p.blank = false
		}
		return // the window must not move either while it is changing
	}
	if w, h := p.windowSize(); (p.tall || p.blink) && p.winW != 0 && (w != p.winW || h != p.winH) {
		p.blank, p.blankIn = true, blankBefore+blankAfter
		return
	}
	p.resize()
}

// A new size of the window reaches the screen before the new picture does. When the cat
// grows or shrinks nothing is drawn for these few ticks, so it does not jump around.
const (
	blankBefore = 2
	blankAfter  = 3
)

// windowSize in DIP
func (p *Pet) windowSize() (w, h int) {
	w, h = int(p.baseW())+2*p.margin(), int(p.baseH())
	if (p.state == "present" || p.fire.visible()) && !p.tall {
		h += giftRoom * p.cfg.Scale
	}
	if !p.menu.open && !p.tall {
		return
	}
	mw, mh := p.menu.size()
	if p.tall {
		mh = p.menu.maxH() // whatever is in the menu, the size stays the same
	}
	w = max(w, mw+8)
	_, top, _, bottom := usable()
	need := mh + 8
	if above := need + int(menuAbove*p.scale()); p.tall {
		need = max(need, min(above, int(bottom-top)))
	} else if above >= h && p.baseY+p.baseH()-float64(above) >= top && p.baseY+p.baseH() <= bottom {
		need = above // the menu hangs over the cat's head
	}
	return w, max(h, need)
}

func (p *Pet) resize() {
	w, h := p.windowSize()
	ax, ay := float64(p.winX), p.baseY
	if base := int(p.baseW()) + 2*p.margin(); w > base {
		ax -= float64(w-base) / 2
	}
	ay -= float64(h) - p.baseH()
	if (p.menu.open || p.tall) && p.state != "drag" {
		mwid, mhei := monitorSize()
		ax = math.Max(0, math.Min(mwid-float64(w), ax))
		ay = math.Max(0, math.Min(mhei-float64(h), ay))
	} else if p.tall {
		ay = math.Max(0, ay) // window managers do not like windows that stick out at the top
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
	if p.tall {
		p.setInput()
	}
}

// setInput tells the system which parts of the window take clicks: everything while the menu
// is open, otherwise only the cat and the parchment.
func (p *Pet) setInput() {
	s := dsf()
	if p.menu.open {
		w, h := int(math.Ceil(float64(p.winW)*s)), int(math.Ceil(float64(p.winH)*s))
		setInputArea([]image.Rectangle{image.Rect(0, 0, w, h)}, true)
		return
	}
	areas := p.clickable()
	for i, r := range areas {
		f := func(v int) float64 { return float64(v) * s }
		areas[i] = image.Rect(int(f(r.Min.X)), int(f(r.Min.Y)), int(math.Ceil(f(r.Max.X))), int(math.Ceil(f(r.Max.Y))))
	}
	setInputArea(areas, false)
}

// clickable: where the clicks are for us and not for the program below, DIP of the window.
func (p *Pet) clickable() (areas []image.Rectangle) {
	ox, oy := p.canvasOrigin()
	k := p.scale()
	add := func(x0, y0, x1, y1 float64) {
		r := image.Rect(int(ox+x0*k), int(oy+y0*k), int(math.Ceil(ox+x1*k)), int(math.Ceil(oy+y1*k)))
		if r = r.Intersect(image.Rect(0, 0, p.winW, p.winH)); !r.Empty() {
			areas = append(areas, r)
		}
	}
	const near = 3 // a little earlier than hitCat, so that a quick click is not lost
	if p.inBox() {
		add(CW/2-36-near, CH-60-near, CW/2+36+near, CH)
	} else {
		x, y, a := p.spriteRect()
		top := y
		if q, ok := p.hatHead(); ok && p.hatWorn() {
			top = math.Min(y, y+float64(q[1])-20)
		}
		add(x-near, top-near, x+float64(a.W)+near, y+float64(a.H)+near)
	}
	if w := &p.water; w.visible() && !w.closing {
		x, y := w.corner()
		add(x, y, x+paperW, y+float64(w.height()))
	}
	return
}

// ---------- behaviour ----------

func rnd(a, b float64) float64 { return a + rand.Float64()*(b-a) }

func (p *Pet) setAnim(name string) {
	if p.anim != name || p.anims[name].Once {
		p.anim = name
		p.frame = 0 // frame 0 is the rest pose that the transitions start and end with
		p.frameT = 0
		p.variant = 'a'
		p.animDone = false
	}
}

// dir is the side the body points to when drawn: -1 = left (as in the art), 1 = flipped.
func (p *Pet) dir() float64 {
	if p.flip {
		return 1
	}
	return -1
}

// shiftArt moves the canvas so that a pose standing n art px off the strip
// centre appears exactly where the previous pose was. The window stays put.
func (p *Pet) shiftArt(n int) {
	d := -p.dir() * float64(n) // mirrored when flipped
	p.baseX += d * p.scale()
	p.slack += int(d) * p.cfg.Scale
	for i := range p.parts {
		p.parts[i].x -= d // hearts and smoke stay where they are, too
	}
	p.hat.shift(d)
	p.fire.shift(d)
	p.water.shift(d)
}

// sleepLift is how long (s) the sleeping cat takes to float up or to come back down.
const sleepLift = 1.2

// do makes the cat perform the given states one after another, with all the
// transitions in between. A transition that is already playing is finished first.
func (p *Pet) do(states ...string) {
	p.plan(states...)
	if p.state == "present" {
		p.openGift() // the cat is in the box; the queue comes after the wishes
		return
	}
	if transition(p.state) || (p.state == "walk" && p.frame != 0) {
		return // Update finishes the transition or the stride first
	}
	if p.state == "float" && p.offY < -1 {
		p.dur = math.Min(p.dur, p.t+0.9) // come down gently first
		return
	}
	if p.state == "sleep" && p.offY < -0.5 {
		p.dur = math.Min(p.dur, p.t+sleepLift)
		return
	}
	if p.state == "pet" && p.pet.joy > 0 {
		p.pet.leave = true // opens its eyes first
		return
	}
	if p.haloLit() > 0 {
		p.dur = math.Min(p.dur, p.t+haloOut) // the runes go out before the book is closed
		return
	}
	p.next()
}

// next starts the next queued state, or picks a new activity.
func (p *Pet) next() {
	if len(p.queue) == 0 {
		if p.hat.state == hatOff && !p.hat.leave {
			p.setState("sit") // watches the hat that was blown off
			p.dur = math.Max(p.dur, hatLie+1)
			return
		}
		p.do(p.choose(p.around())...)
		return
	}
	s, rest := p.queue[0], p.queue[1:]
	if p.hatWaits(s) {
		return
	}
	due := p.heartDue
	p.setState(s)
	p.queue = rest
	if due && s == "wave" {
		p.spawnHeart()
	} else if due && slices.Contains(rest, "wave") {
		p.heartDue = true
	}
}

// setState switches at once, without transitions, and forgets the queue.
func (p *Pet) setState(s string) {
	p.heartDue = false
	if s == "drop" { // stands on in the last pose of "stop" and watches the leaf
		p.begin(s)
		return
	}
	if s == "pet" {
		p.pet.tailF, p.pet.tailT = 0, 0
		if p.anim == "siedzi" {
			p.pet.tailF, p.pet.tailT = p.frame, p.frameT
		}
	}
	if old := p.anims[p.anim]; old != nil {
		p.shiftArt(old.Out)
	}
	defer func() { p.shiftArt(-p.anims[p.anim].In) }()
	p.begin(s)
	p.phase = 0
	p.offX, p.offY, p.vx = 0, 0, 0
	if s == "butterfly" {
		p.newMoth()
	}
	if strip, ok := stripOf[s]; ok {
		p.setAnim(strip)
	}
	if s != "turnaway" {
		p.turnTo = 0
	}
	switch s {
	case "turnaway":
		p.turnRound()
	case "present":
		p.startGift()
	case "pet":
		p.startPet()
	case "read":
		p.halo.step = -1
		p.bookT, p.bookMoth = 0, p.show() || p.dice.Float64() < bookMothChance
		if p.bookMoth { // one loop of the animation (1.6 s) may pass before it starts
			p.dur = math.Max(p.dur, bookMothFrom+1.6+bookMothTime+haloOut+0.5)
		}
	case "sleep":
		p.zTimer = 0.5
	case "walk":
		p.frame = 7 // legs close together: the nearest to standing
		p.pickTarget()
	case "float":
		p.vx = p.rnd(-6, 6) * p.scale()
	case "peek":
		_, _, x1, _ := usable()
		p.targetX = x1 - p.baseW()
		p.flip = true
	}
}

func paceLabel(i int) string { return "tempo_" + strconv.Itoa(i) }

func (p *Pet) setPace(i int) {
	p.changeTempo(i)
	p.cfg.Pace = i
	saveConfig(p.cfg)
}

// pickTarget chooses where to walk; the cat usually keeps going the way it faces.
// The distance is a whole number of strides, so the walk ends right on frame 0,
// where the "stop" strip begins.
func (p *Pet) pickTarget() {
	const stride = 8 * walkArt / 6.0 // art px per walk cycle (8 frames, 6 fps)
	const first = 10                 // from frame 7 to the middle of frame 0
	const margin = 30                // room for stopping and sitting down at the edge
	x0, _, x1, _ := usable()
	strides := func(left bool) int {
		room := x1 - p.baseW() - p.baseX
		if left {
			room = p.baseX - x0
		}
		return int((room/p.scale() - margin - first) / stride)
	}
	if p.homing {
		p.homing = false
		if far := p.homeAway(); far != 0 {
			p.flip = far > 0
			n := int(math.Round((math.Abs(far) - first - stopArt) / stride))
			n = max(1, min(n, max(1, strides(!p.flip))))
			p.targetX = p.baseX + p.dir()*(first+float64(n)*stride)*p.scale()
			return
		}
	}
	left := !p.flip
	if p.dice.Float64() < 0.3 {
		left = !left
	}
	if strides(left) < 1 {
		left = !left
	}
	p.flip = !left
	n := 1
	if k := strides(left); k > 1 {
		if p.show() {
			k = min(k, 3)
		}
		n += p.dice.Intn(k)
	}
	p.targetX = p.baseX + p.dir()*(first+float64(n)*stride)*p.scale()
}

// around tells the brain what it has to know about the world.
func (p *Pet) around() around {
	return around{present: p.giftDue(), fire: p.fire.on, pounce: p.roomAhead(pounceArt), away: p.homeAway() != 0}
}

// pounceArt is the room (art px) needed to stand up, jump and sit down again.
const pounceArt = 90

func (p *Pet) roomAhead(art float64) bool {
	x := p.baseX + p.dir()*art*p.scale()
	return p.clampX(x) == x
}

// play is asked for in the menu.
func (p *Pet) play() {
	p.do(p.chooseGame(p.roomAhead(pounceArt)), "sit")
}

// walkArt is the walking speed in art px/s. It must match the "idzie" strip:
// a planted paw slides back 6.7 px per frame, and 6.7 * 6 fps = 40.
const walkArt = 40

// stopArt is how far (art px) the canvas still goes when the cat stops and sits down.
const stopArt = 27

// edgeAhead is the distance (DIP) to the edge of the screen that the cat is facing.
func (p *Pet) edgeAhead() float64 {
	x0, _, x1, _ := usable()
	if p.flip {
		return x1 - p.baseW() - p.baseX
	}
	return p.baseX - x0
}

// stillGoes is how far (art px, to the right) the canvas will go before the present move ends.
func (p *Pet) stillGoes() float64 {
	if p.state == "walk" || p.state == "stop" {
		return p.dir() * stopArt
	}
	a := p.anims[p.anim]
	d := -float64(a.Out) // see setState
	if !p.animDone {
		for f := p.frame; f < len(a.Move); f++ {
			d += a.Move[f]
		}
	}
	return p.dir() * d
}

func (p *Pet) walkSpeed() float64 { return walkArt * p.scale() } // DIP per second

// loopStart: the resting animation is at the pose that the transitions start with.
func (p *Pet) loopStart() bool { return p.frame == 0 }

func (p *Pet) Update() {
	p.night = math.Max(nightAt(clock()), p.company.alone())
	p.tick(dt)
	cur := p.anims[p.anim]

	switch p.state {
	case "sit", "lie", "read", "back", "watch":
		if p.t > p.dur && (p.loopStart() || p.hat.leaving()) {
			p.next()
		}
	case "sleep":
		p.zTimer -= dt
		if p.zTimer <= 0 {
			p.zTimer = rnd(1.1, 1.8)
			p.spawnZ()
		}
		// hovers a little above the floor, rising and sinking slowly
		lift := math.Max(0, math.Min(1, math.Min(p.t, p.dur-p.t)/sleepLift))
		lift *= lift * (3 - 2*lift)
		p.offY = -lift * (7 + math.Sin(p.t*1.6)*2)
		if p.t > p.dur {
			p.offY = 0
			if len(p.queue) > 0 { // woken up, see do()
				p.next()
			} else if p.loopStart() {
				p.do("stretch", "sit")
			}
		}
	case "stretch", "yawn", "wash", "wave", "sneeze", "ear", "butterfly", "pounce", "stop", "standup", "sitdown", "doze", "wake",
		"liedown", "getup", "takebook", "putbook", "turnaway", "turnback", "liftoff", "land":
		if p.frame < len(cur.Move) && !p.animDone {
			p.baseX = p.clampX(p.baseX + p.dir()*cur.Move[p.frame]/cur.Hold(p.frame)*dt*p.scale())
		}
		if p.animDone || p.t > p.dur {
			p.next()
		}
	case "walk":
		dir := p.dir()
		p.baseX += dir * p.walkSpeed() * dt
		arrived := (dir > 0 && p.baseX >= p.targetX) || (dir < 0 && p.baseX <= p.targetX)
		// (the edge comes too early only when the size was changed on the way)
		// finish the stride: the "stop" strip starts from frame 0 of the walk
		if atEdge := p.edgeAhead() < stopArt*p.scale(); ((arrived || len(p.queue) > 0) && p.frame == 0) || atEdge || p.t > p.dur {
			p.baseX = p.clampX(p.baseX)
			if len(p.queue) > 0 {
				p.next()
			} else if p.leaf.on && p.leaf.held {
				p.do("drop", "sit")
			} else {
				p.do(p.choose(p.around())...)
			}
		}
	case "float":
		lift := math.Min(1, math.Min(p.t, p.dur-p.t)/0.9)
		lift = math.Max(0, lift)
		p.offY = -lift * (6 + math.Sin(p.t*2.3)*2.5)
		p.baseX = p.clampX(p.baseX + p.vx*dt)
		if p.t > p.dur && p.loopStart() {
			p.offY = 0
			p.next()
		}
	case "pet":
		if p.updatePet(true); p.pet.over() {
			p.next()
			p.afterPet()
		}
	case "present":
		p.updateGift()
	case "drop":
		if l := &p.leaf; !l.on && l.t > l.land+leafLie+leafAfter || p.t > p.dur {
			p.next()
		}
		if !p.leaf.on {
			p.leaf.t += dt
		}
	case "peek":
		p.updatePeek(cur)
	case "drag":
		p.offY = math.Sin(p.t*3) * 1.5
		if !p.dragging && len(p.queue) > 0 {
			p.next() // let go of, but the hat had to go first, see hatWaits
		}
	}

	if p.state != "pet" {
		p.animate()
	}
	p.moveParts()
	p.updateLeaf()
	p.updateHat()
	p.updateBookMoth()
	p.updateFire()
	p.updateWater()
}

// idle keeps the cat breathing while the menu is open, without changing what it does.
func (p *Pet) idle() {
	if !p.anims[p.anim].Once && p.state != "walk" && p.state != "peek" {
		p.animate()
	}
	if p.state == "pet" {
		p.updatePet(false)
	}
	p.moveParts()
	p.updateLeaf()
	p.updateHat()
	p.moveFire()
	p.updateWater()
}

func (p *Pet) animate() {
	p.frameT += dt
	p.halo.t += dt
	if cur := p.anims[p.anim]; p.frameT >= cur.Hold(p.frame) {
		p.frameT -= cur.Hold(p.frame)
		p.frame++
		if p.state == "sneeze" && p.frame == 4 {
			p.spawnSneeze(cur)
			p.blowHat()
		}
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

}

func (p *Pet) moveParts() {
	alive := p.parts[:0]
	for _, q := range p.parts {
		q.life += dt
		if q.life < 0 {
			alive = append(alive, q)
			continue
		}
		if q.drag > 0 {
			k := math.Exp(-q.drag * dt)
			q.vx *= k
			q.vy = (q.vy+5)*k - 5 // a quick burst that turns into slowly rising smoke
		}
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
			p.dur = p.rnd(1.5, 3.5)
		}
	case 2: // hidden
		if p.t > p.dur {
			p.setAnim("wychyla")
			p.flip = false
			p.offX, p.offY = 0, 0
			p.phase, p.t = 3, 0
		}
	case 3: // peek in
		if p.animDone {
			p.setAnim("zagladanie")
			p.phase, p.t = 4, 0
			p.dur = p.rnd(4, 8)
		}
	case 4: // look around
		if p.t > p.dur && p.loopStart() {
			p.setAnim("chowa")
			p.phase, p.t = 5, 0
		}
	case 5: // hide again
		if p.animDone {
			p.offX = CW // nothing to see
			p.phase, p.t = 6, 0
			p.dur = p.rnd(0.8, 1.8)
		}
	case 6:
		if p.t > p.dur {
			p.setAnim("idzie")
			p.flip = false
			p.offX = CW/2 + float64(p.anims["idzie"].W)/2 + 2
			p.phase, p.t = 7, 0
			if p.show() || p.dice.Float64() < leafChance {
				p.takeLeaf()
			}
		}
	case 7: // walk back in from the edge
		p.offX -= walkArt * dt
		if p.offX <= 0 {
			p.offX = 0
			f := p.frame
			p.setState("walk")
			p.frame = f
			x0, _, _, _ := usable()
			p.targetX = p.rnd(math.Min(x0+90*p.scale(), edge-120), edge-120)
			p.flip = false
		}
	}
}

func (p *Pet) spriteRect() (sx, sy float64, a *Anim) {
	a = p.anims[p.anim]
	if p.anim == "zagladanie" || p.anim == "wychyla" || p.anim == "chowa" {
		sx = CW - float64(a.W) + p.offX // the strip ends exactly at the screen edge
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
	hx := sx + float64(a.W)*0.72
	if p.flip {
		hx = sx + float64(a.W)*0.28 - float64(p.heart.Bounds().Dx())
	}
	p.parts = append(p.parts, particle{img: p.heart, x: hx, y: math.Max(sy+4, 10), vy: -9, max: 1.8})
}

// spot converts a point of the strip (x from its centre, height above the floor) to canvas art px.
func (p *Pet) spot(q [2]float64) (x, y float64) {
	sx, _, a := p.spriteRect()
	x = float64(a.W / 2)
	if p.flip {
		x -= q[0]
	} else {
		x += q[0]
	}
	return sx + x, CH - 1 - q[1]
}

func (p *Pet) spawnSneeze(a *Anim) {
	x, y := p.spot(a.Puff)
	for i := range 12 {
		// 3/s of drag: a ball travels a third of its speed, so the cloud stays inside the window
		p.parts = append(p.parts, particle{strip: p.puff, x: x - 5, y: y - 5, vx: -p.dir() * rnd(6, 44), vy: rnd(-26, 12),
			drag: 3, life: -0.025 * float64(i), max: rnd(0.9, 1.7)})
	}
}

// butterfly position and wing phase, ok = false when there is none
func (p *Pet) butterfly() (x, y, alpha float64, img *ebiten.Image, ok bool) {
	a := p.anims[p.anim]
	if hx, hy, al, wing, out := p.bookMothAt(p.bookT); out {
		x, y = p.spot([2]float64{hx, hy})
		return x, y, al, p.bookImg[[]int{0, 1, 2, 1}[wing%4]], true
	}
	if p.state != "butterfly" || len(a.Fly) == 0 || p.animDone {
		return
	}
	i := p.frame
	q, r := a.Fly[i], a.Fly[min(i+1, len(a.Fly)-1)]
	k := math.Min(1, p.frameT/a.Hold(i))
	x, y = p.spot([2]float64{q[0] + (r[0]-q[0])*k, q[1] + (r[1]-q[1])*k + math.Sin(p.t*9)*1.2})
	// comes out of thin air at the edge of the window and melts back into it
	total := 0.0
	for f := range a.Frames {
		total += a.Hold(f)
	}
	alpha = math.Max(0, math.Min(1, math.Min(p.t, total-p.t)/0.4))
	return x, y, alpha, p.moth[[]int{0, 1, 2, 1}[int(p.t*13)%4]], true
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
	if p.inBox() {
		return math.Abs(lx-CW/2) < 36 && ly > CH-60 && ly < CH
	}
	sx, sy, a := p.spriteRect()
	ux := int(math.Floor(lx - sx))
	uy := int(math.Floor(ly - sy))
	if p.flip {
		ux = a.W - 1 - ux
	}
	if q, ok := p.hatHead(); ok && p.hatWorn() && ux > q[0]-11 && ux < q[0]+11 && uy > q[1]-20 && uy < q[1] {
		return true // the hat
	}
	// be a little generous: accept a hit within 2 art pixels of an opaque one
	for _, d := range [][2]int{{0, 0}, {2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
		if a.Opaque(p.variant, p.frame, ux+d[0], uy+d[1]) {
			return true
		}
	}
	return false
}

// putDown: the mouse lets go of the cat after carrying it.
func (p *Pet) putDown() {
	_, _, _, y1 := usable()
	up := y1 - p.baseH() - p.baseY
	if up < 16 {
		up = 0
	}
	p.cfg.FloorUp = up
	p.baseX = p.clampX(p.baseX)
	p.baseY = p.floorY()
	p.cfg.X = p.baseX
	p.likePlace()
	saveConfig(p.cfg)
	p.do("sit")
}

func (p *Pet) handleInput() {
	if p.blank {
		return
	}
	mx, my := cursorDIP()

	if p.menu.open {
		p.menu.handle(mx, my)
		return
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) && p.hitCat(mx, my) {
		if p.state == "peek" || p.state == "drag" {
			p.baseY = p.floorY()
			p.setState("sit")
		}
		p.menu.Open()
		return
	}

	if p.state == "present" {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && p.hitCat(mx, my) {
			p.openGift()
		}
		return
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && p.hitWater(mx, my) {
		p.clickWater()
		return
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && p.hitCat(mx, my) && p.state != "peek" {
		p.pressed = true
		p.dragging = false
		ox, oy := p.canvasOrigin()
		p.grabX, p.grabY = mx-ox, my-oy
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
				p.putDown()
			} else {
				p.click()
			}
		}
	}
}

func (p *Pet) click() {
	if p.state == "present" {
		p.openGift()
		return
	}
	for _, s := range append([]string{p.state}, p.queue...) {
		if s == "wave" {
			return // already on its way
		}
	}
	p.heartDue = true // the heart comes with the wave itself, after any way back to sitting
	if p.fire.on {
		p.do("wave", "watch")
	} else {
		p.do("wave", "sit")
	}
}

// ---------- ebiten.Game ----------

func (p *Pet) Tick() error {
	p.updateCompany()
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
	if p.menu.open || p.blank {
		p.pet.handOff()
	} else {
		p.lookForHand(cursorDIP())
	}
	p.updateWindows()
	if !p.menu.open {
		p.Update()
	} else {
		p.idle()
	}
	if p.ticks++; p.ticks == 3*TPS {
		debug.FreeOSMemory() // the pictures are in the graphics memory now, their files can go
	}
	if p.state != "drag" {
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

func (p *Pet) Draw(dst *ebiten.Image) {
	if p.dozes() && p.drawnState == "sleep" && p.ticks-p.painted < slowTicks && dst.Bounds().Size() == p.pic.size {
		return
	}
	p.painted, p.drawnState = p.ticks, p.state
	if !p.blank {
		p.draw(layer{pic: &p.pic})
	}
	p.pic.paint(dst)
}

func (p *Pet) draw(screen layer) {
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
		canvas.clip = screenRect(ox, oy, CW*px, CH*px)
	}
	p.drawFire(canvas, ox, oy, px)
	if p.inBox() {
		p.drawBox(canvas, ox, oy, px)
	} else if p.haloLit() > 0 {
		p.updateHalo()
		ho := &ebiten.DrawImageOptions{}
		ho.GeoM.Translate(0, -haloUp)
		ho.GeoM.Concat(op.GeoM)
		canvas.DrawImage(p.halo.back, ho)
		canvas.DrawImage(img, op)
		canvas.DrawImage(p.halo.front, ho)
	} else if p.hatWorn() {
		p.drawWorn(canvas, img, op)
	} else {
		if p.state == "pet" {
			p.drawTail(canvas, op)
		}
		canvas.DrawImage(img, op)
	}
	p.drawHat(canvas, ox, oy, px)
	p.drawWater(canvas, ox, oy, px)
	p.drawLeaf(canvas, ox, oy, px)

	for _, q := range p.parts {
		if q.life < 0 {
			continue // not yet
		}
		img := q.img
		if n := len(q.strip); n > 0 {
			img = q.strip[min(n-1, int(q.life/q.max*float64(n)))]
		}
		o := &ebiten.DrawImageOptions{}
		o.GeoM.Translate(math.Round(q.x), math.Round(q.y))
		o.GeoM.Scale(px, px)
		o.GeoM.Translate(math.Round(ox), math.Round(oy))
		alpha := 1.0
		if q.life > q.max*0.6 {
			alpha = 1 - (q.life-q.max*0.6)/(q.max*0.4)
		}
		if q.life < 0.3 && q.strip == nil {
			alpha = q.life / 0.3
		}
		// in steps, so that a slow fade does not mean a new picture on every tick
		o.ColorScale.ScaleAlpha(float32(math.Round(alpha*12) / 12))
		screen.DrawImage(img, o)
	}

	if p.state == "present" {
		p.drawWishes(canvas, ox, oy, px)
	}

	if x, y, alpha, img, ok := p.butterfly(); ok {
		o := &ebiten.DrawImageOptions{}
		o.GeoM.Translate(math.Round(x-5.5), math.Round(y-4))
		o.GeoM.Scale(px, px)
		o.GeoM.Translate(math.Round(ox), math.Round(oy))
		o.ColorScale.ScaleAlpha(float32(alpha))
		screen.DrawImage(img, o)
	}

	if p.menu.open {
		p.menu.Draw(screen)
	}
}

func (p *Pet) Layout(ow, oh int) (int, int) {
	if !p.pressed && !p.menu.open { // the mouse gets an answer as soon as possible
		p.loop.waitStep(p.loopStep())
	} else if !vsync {
		p.loop.waitStep(time.Second / 60)
	}
	s := dsf()
	return int(math.Ceil(float64(ow) * s)), int(math.Ceil(float64(oh) * s))
}

var _ = color.RGBA{}
