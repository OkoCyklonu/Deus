package main

import (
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
	animDone bool     // a "once" animation has finished
	bag      []string // what is left to show, see nextShown
	queue    []string // states to play next, see do()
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

	hat  hat       // see czapka.go
	fire fireworks // see fajerwerki.go

	quit bool

	pic  picture // see obraz.go
	loop pacer

	ticks int // since the start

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
	p.menu = NewMenu(p)
	p.tall = canSetInputArea()
	p.blink = blinkOnResize()
	p.gift.load()
	p.hat.load()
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

// setInput tells the system which part of the window takes clicks: everything while the
// menu is open, otherwise only the strip with the cat.
func (p *Pet) setInput() {
	y0, y1 := 0, p.winH
	if !p.menu.open {
		_, oy := p.canvasOrigin()
		y0 = max(0, min(p.winH, int(oy)))
		y1 = max(y0, min(p.winH, int(math.Ceil(oy+p.baseH()))))
	}
	s := dsf()
	setInputArea(0, int(float64(y0)*s), int(math.Ceil(float64(p.winW)*s)), int(math.Ceil(float64(y1-y0)*s)))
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
}

// ---- postures and transitions
//
// Sitting is the hub: every other posture has a way in from it and a way out
// back to it. To get from one state to another the cat plays these transitions,
// so any state can be requested at any time with p.do("state", ...).

const (
	sitting = iota
	standing
	asleep
	lying
	reading
	backwards
	floating
)

var (
	wayIn = map[int]string{standing: "standup", asleep: "doze", lying: "liedown",
		reading: "takebook", backwards: "turnaway", floating: "liftoff"}
	wayOut = map[int]string{standing: "sitdown", asleep: "wake", lying: "getup",
		reading: "putbook", backwards: "turnback", floating: "land"}
)

// posture in which the state ends
func posture(state string) int {
	switch state {
	case "walk", "peek", "stretch", "pounce", "stop", "drop":
		return standing
	case "sleep":
		return asleep
	case "lie":
		return lying
	case "read":
		return reading
	case "back", "watch":
		return backwards
	case "float", "drag":
		return floating
	}
	for k, v := range wayIn {
		if v == state {
			return k
		}
	}
	return sitting // sit, wave, yawn, wash, sneeze, ear, butterfly and every way out
}

func transition(state string) bool {
	if state == "stop" {
		return true
	}
	for k := range wayIn {
		if state == wayIn[k] || state == wayOut[k] {
			return true
		}
	}
	return false
}

func path(from, to int) (q []string) {
	if from == to {
		return nil
	}
	if from != sitting {
		q = append(q, wayOut[from])
	}
	if to != sitting {
		q = append(q, wayIn[to])
	}
	return q
}

// sleepLift is how long (s) the sleeping cat takes to float up or to come back down.
const sleepLift = 1.2

// do makes the cat perform the given states one after another, with all the
// transitions in between. A transition that is already playing is finished first.
func (p *Pet) do(states ...string) {
	var q []string
	at := posture(p.state)
	if p.state == "walk" {
		q = append(q, "stop")
	}
	for _, s := range states {
		if s == "sleep" && at != asleep && !p.show() && p.state != "yawn" && rand.Float64() < 0.75 {
			q = append(q, path(at, sitting)...)
			at = sitting
			q = append(q, "yawn")
		}
		q = append(q, path(at, posture(s))...)
		q = append(q, s)
		at = posture(s)
	}
	p.queue = q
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
		p.pickNext()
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
	p.queue = nil
	p.heartDue = false
	if s == "drop" { // stands on in the last pose of "stop" and watches the leaf
		p.state, p.t, p.dur = s, 0, 15
		return
	}
	if old := p.anims[p.anim]; old != nil {
		p.shiftArt(old.Out)
	}
	defer func() { p.shiftArt(-p.anims[p.anim].In) }()
	p.state, p.t, p.phase = s, 0, 0
	p.offX, p.offY, p.vx = 0, 0, 0
	p.dur = 60
	switch s {
	case "sit":
		p.setAnim("siedzi")
		p.dur = p.rest(7, 15)
		if p.show() {
			p.dur = rnd(1.5, 3) // a breath between two numbers
		}
	case "present":
		p.startGift()
	case "lie":
		p.setAnim("lezy")
		p.dur = p.rest(12, 24)
	case "read":
		p.setAnim("czyta")
		p.dur = p.rest(14, 28)
		p.halo.step = -1
		p.bookT, p.bookMoth = 0, p.show() || rand.Float64() < bookMothChance
		if p.bookMoth { // one loop of the animation (1.6 s) may pass before it starts
			p.dur = math.Max(p.dur, bookMothFrom+1.6+bookMothTime+haloOut+0.5)
		}
	case "watch":
		p.setAnim("tylem") // looks at the fireworks
		p.dur = rnd(9, 18)
	case "back":
		p.setAnim("tylem")
		p.dur = p.rest(6, 12)
	case "sleep":
		p.setAnim("spi")
		p.dur = p.rest(45, 100)
		p.zTimer = 0.5
	case "wave":
		p.setAnim("macha")
	case "walk":
		p.setAnim("idzie")
		p.frame = 7 // legs close together: the nearest to standing
		p.pickTarget()
	case "stretch":
		p.setAnim("przeciaga")
	case "yawn":
		p.setAnim("ziewa")
	case "wash":
		p.setAnim("myje")
	case "sneeze":
		p.setAnim("kicha")
	case "ear":
		p.setAnim("ucho")
	case "butterfly":
		p.newMoth()
		p.setAnim("motyl")
	case "pounce":
		p.setAnim("skacze")
	case "standup":
		p.setAnim("wstaje")
	case "sitdown":
		p.setAnim("siada")
	case "doze":
		p.setAnim("zasypia")
	case "wake":
		p.setAnim("budzi")
	case "stop":
		p.setAnim("staje")
	case "liedown":
		p.setAnim("kladzie")
	case "getup":
		p.setAnim("podnosi")
	case "takebook":
		p.setAnim("ksiazka")
	case "putbook":
		p.setAnim("odklada")
	case "turnaway":
		p.setAnim("odwraca")
	case "turnback":
		p.setAnim("wraca")
	case "liftoff":
		p.setAnim("wzlatuje")
	case "land":
		p.setAnim("laduje")
	case "float":
		p.setAnim("lewituje")
		p.dur = p.rest(7, 12)
		p.vx = rnd(-6, 6) * p.scale()
	case "peek":
		p.setAnim("idzie")
		_, _, x1, _ := usable()
		p.targetX = x1 - p.baseW()
		p.flip = true
		p.dur = 120
	case "drag":
		p.setAnim("lewituje")
	}
}

// pace says how lively the cat is. Only resting (sitting, lying, reading, sleeping...)
// takes more or less time; a sneeze always lasts the same, but comes more or less often.
type pace struct {
	rest   float64 // multiplies the time spent in one resting state
	active float64 // multiplies the chance of picking something lively
}

const paceNormal = 1

var paces = []pace{{2.5, 0.6}, {1, 1}, {0.45, 1.4}, {0.25, 1}} // calm, normal, lively, show

func (p *Pet) pace() pace { return paces[p.cfg.Pace] }

// show: the cat goes through everything it can do, with short breaks in between.
func (p *Pet) show() bool { return p.cfg.Pace == 3 }

// rest draws the length of a resting state.
func (p *Pet) rest(a, b float64) float64 {
	if p.show() {
		return rnd(4, 6)
	}
	return rnd(a, b) * p.pace().rest
}

// nextShown takes the next activity out of a shuffled bag, so that nothing
// comes again before everything else has been shown.
func (p *Pet) nextShown() string {
	for {
		if len(p.bag) == 0 {
			p.bag = []string{"lie", "read", "back", "sleep", "walk", "float", "peek", "stretch", "yawn", "wash",
				"ear", "sneeze", "butterfly", "pounce", "wave"}
			rand.Shuffle(len(p.bag), func(i, j int) { p.bag[i], p.bag[j] = p.bag[j], p.bag[i] })
			if p.bag[0] == p.lastPick {
				p.bag = append(p.bag[1:], p.bag[0])
			}
		}
		s := p.bag[0]
		p.bag = p.bag[1:]
		if s == "pounce" && !p.roomAhead(pounceArt) {
			continue
		}
		p.lastPick = s
		return s
	}
}

func paceLabel(i int) string { return "tempo_" + strconv.Itoa(i) }

// setPace also stretches or shortens what is left of the current rest.
func (p *Pet) setPace(i int) {
	k := paces[i].rest / p.pace().rest
	p.cfg.Pace = i
	saveConfig(p.cfg)
	switch p.state {
	case "sit", "lie", "read", "back", "sleep", "float":
		// the last moments are for landing softly, leave them alone
		if left := p.dur - p.t; left > sleepLift {
			left = math.Max(sleepLift, left*k)
			if p.show() {
				left = math.Min(left, 4)
			}
			p.dur = p.t + left
		}
	}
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
	left := !p.flip
	if rand.Float64() < 0.3 {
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
		n += rand.Intn(k)
	}
	p.targetX = p.baseX + p.dir()*(first+float64(n)*stride)*p.scale()
}

func (p *Pet) pickNext() {
	if p.giftDue() { // midnight has just passed
		p.do("present")
		return
	}
	if p.fire.on {
		p.watchNext()
		return
	}
	if p.show() {
		if p.state != "sit" {
			p.do("sit")
		} else {
			p.do(p.nextShown())
		}
		return
	}
	type opt struct {
		s string
		w float64
	}
	sleepW := 6.0
	if p.awake > 240*p.pace().rest {
		sleepW = 40
	}
	pounceW := 5.0
	if !p.roomAhead(pounceArt) {
		pounceW = 0
	}
	opts := []opt{{"sit", 26}, {"lie", 14}, {"read", 12}, {"back", 6}, {"walk", 20},
		{"float", 7}, {"peek", 5}, {"stretch", 6}, {"yawn", 5}, {"wash", 12}, {"sleep", sleepW},
		{"ear", 14}, {"sneeze", 5}, {"butterfly", 7}, {"pounce", pounceW}}
	for i, o := range opts {
		switch o.s {
		case "sit", "lie", "read", "back", "sleep", "float":
		default:
			opts[i].w *= p.pace().active
		}
	}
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
			p.do(o.s)
			return
		}
	}
	p.do("sit")
}

// pounceArt is the room (art px) needed to stand up, jump and sit down again.
const pounceArt = 90

func (p *Pet) roomAhead(art float64) bool {
	x := p.baseX + p.dir()*art*p.scale()
	return p.clampX(x) == x
}

// play: chase a butterfly, or stalk and pounce when there is room for it.
func (p *Pet) play() {
	if p.roomAhead(pounceArt) && rand.Float64() < 0.5 {
		p.do("pounce", "sit")
	} else {
		p.do("butterfly", "sit")
	}
}

// walkArt is the walking speed in art px/s. It must match the "idzie" strip:
// a planted paw slides back 6.7 px per frame, and 6.7 * 6 fps = 40.
const walkArt = 40

func (p *Pet) walkSpeed() float64 { return walkArt * p.scale() } // DIP per second

// loopStart: the resting animation is at the pose that the transitions start with.
func (p *Pet) loopStart() bool { return p.frame == 0 }

func (p *Pet) Update() {
	p.t += dt
	if p.state != "sleep" {
		p.awake += dt
	}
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
				p.awake = 0
				p.do("stretch", "sit")
			}
		}
	case "stretch", "yawn", "wash", "wave", "sneeze", "ear", "butterfly", "pounce", "stop", "standup", "sitdown", "doze", "wake",
		"liedown", "getup", "takebook", "putbook", "turnaway", "turnback", "liftoff", "land":
		if p.frame < len(cur.Move) && !p.animDone {
			p.baseX = p.clampX(p.baseX + p.dir()*cur.Move[p.frame]/cur.Hold(p.frame)*dt*p.scale())
		}
		if p.animDone || p.t > p.dur {
			if p.state == "wake" {
				p.awake = 0
			}
			p.next()
		}
	case "walk":
		dir := p.dir()
		p.baseX += dir * p.walkSpeed() * dt
		arrived := (dir > 0 && p.baseX >= p.targetX) || (dir < 0 && p.baseX <= p.targetX)
		// finish the stride: the "stop" strip starts from frame 0 of the walk
		if atEdge := p.clampX(p.baseX) != p.baseX; ((arrived || len(p.queue) > 0) && p.frame == 0) || atEdge || p.t > p.dur {
			p.baseX = p.clampX(p.baseX)
			if len(p.queue) > 0 {
				p.next()
			} else if p.leaf.on && p.leaf.held {
				p.do("drop", "sit")
			} else {
				p.pickNext()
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
	}

	p.animate()
	p.moveParts()
	p.updateLeaf()
	p.updateHat()
	p.updateBookMoth()
	p.updateFire()
}

// idle keeps the cat breathing while the menu is open, without changing what it does.
func (p *Pet) idle() {
	if !p.anims[p.anim].Once && p.state != "walk" && p.state != "peek" {
		p.animate()
	}
	p.moveParts()
	p.updateLeaf()
	p.updateHat()
	p.moveFire()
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
			p.dur = rnd(1.5, 3.5)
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
			p.dur = rnd(4, 8)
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
			p.dur = rnd(0.8, 1.8)
		}
	case 6:
		if p.t > p.dur {
			p.setAnim("idzie")
			p.flip = false
			p.offX = CW/2 + float64(p.anims["idzie"].W)/2 + 2
			p.phase, p.t = 7, 0
			if p.show() || rand.Float64() < leafChance {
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
			p.targetX = rnd(math.Min(x0+90*p.scale(), edge-120), edge-120)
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
				p.do("sit")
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
		canvas.DrawImage(img, op)
	}
	p.drawHat(canvas, ox, oy, px)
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
		p.loop.wait()
	} else if !vsync {
		p.loop.waitStep(time.Second / 60)
	}
	s := dsf()
	return int(math.Ceil(float64(ow) * s)), int(math.Ceil(float64(oh) * s))
}

var _ = color.RGBA{}
