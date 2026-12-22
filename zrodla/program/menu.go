package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type menuItem struct {
	label  string
	action func()
	keep   bool // the menu stays open after a click
}

type Menu struct {
	p      *Pet
	open   bool
	items  []menuItem
	labels map[string]*ebiten.Image
	icons  map[string]*ebiten.Image
	top    *ebiten.Image // the frame: top, one row to repeat, bottom
	mid    *ebiten.Image
	bottom *ebiten.Image
	leaf   *ebiten.Image
	t      float64 // for the smoke
	ticks  int     // since it was opened
	hover  int
	planks [2]*plank
	lit    [plankN]float64 // how bright the runes on the planks are
	warm   [plankN]float64 // the part of it that comes from pointing at "Poczytaj"
	readT  float64         // how long it has been pointed at
	white  *ebiten.Image
}

const (
	menuPx     = 2  // the frame and the icons are pixel art, 2 DIP per pixel
	menuItemH  = 22 // all sizes below in DIP
	menuHeadH  = 62 // from the top of the frame to the first item
	menuFootH  = 36
	menuInL    = 36 // inner edges of the frame
	menuInR    = 36
	menuSmokeH = 22 // room above the frame for the smoke
)

var (
	colHover = color.RGBA{80, 88, 48, 255}
	colEdge  = color.RGBA{118, 126, 70, 255}
	colLine  = color.RGBA{93, 68, 56, 255}
)

func NewMenu(p *Pet) *Menu {
	m := &Menu{p: p, labels: map[string]*ebiten.Image{}, icons: map[string]*ebiten.Image{}, hover: -1,
		top: loadImage("menu_gora.png"), mid: loadImage("menu_srodek.png"), bottom: loadImage("menu_dol.png"),
		leaf: loadImage("listek.png")}
	for _, k := range []string{"poglaszcz", "spac", "obudz", "pobaw", "czytaj", "przeciagnij", "wiekszy", "mniejszy",
		"tempo_0", "tempo_1", "tempo_2", "tempo_3", "nadol", "woda_on", "woda_off", "start_on", "start_off", "zamknij"} {
		m.icons[k] = loadImage("ico_" + k + ".png")
		if k != "start_on" && k != "start_off" {
			m.labels[k] = loadImage("lbl_" + k + ".png")
		}
	}
	m.labels["start_on"] = loadImage("lbl_start.png")
	m.labels["start_off"] = m.labels["start_on"]
	m.labels["tytul"] = loadImage("lbl_tytul.png")
	m.planks = newPlanks()
	m.white = ebiten.NewImage(1, 1)
	m.white.Fill(color.White)
	return m
}

func (m *Menu) Open() {
	p := m.p
	m.items = nil
	m.items = append(m.items, menuItem{label: "poglaszcz", action: p.click})
	if p.state == "sleep" {
		m.items = append(m.items, menuItem{label: "obudz", action: func() { p.do("stretch", "sit") }})
	} else {
		m.items = append(m.items, menuItem{label: "spac", action: func() { p.do("sleep") }})
	}
	m.items = append(m.items, menuItem{label: "pobaw", action: p.play})
	m.items = append(m.items, menuItem{label: "czytaj", action: func() { p.do("read") }})
	m.items = append(m.items, menuItem{label: "przeciagnij", action: func() { p.do("stretch", "sit") }})
	tempo := len(m.items)
	m.items = append(m.items, menuItem{label: paceLabel(p.cfg.Pace), keep: true, action: func() {
		p.setPace((p.cfg.Pace + 1) % len(paces))
		m.items[tempo].label = paceLabel(p.cfg.Pace)
	}})
	drink := len(m.items)
	m.items = append(m.items, menuItem{label: waterLabel(p.cfg.NoWater), keep: true, action: func() {
		p.toggleWater()
		m.items[drink].label = waterLabel(p.cfg.NoWater)
	}})
	if p.cfg.Scale < 4 {
		m.items = append(m.items, menuItem{label: "wiekszy", action: func() { p.setScale(p.cfg.Scale + 1) }})
	}
	if p.cfg.Scale > 1 {
		m.items = append(m.items, menuItem{label: "mniejszy", action: func() { p.setScale(p.cfg.Scale - 1) }})
	}
	if p.cfg.FloorUp > 0 {
		m.items = append(m.items, menuItem{label: "nadol", action: func() {
			p.cfg.FloorUp = 0
			saveConfig(p.cfg)
		}})
	}
	if autostartEnabled() {
		m.items = append(m.items, menuItem{label: "start_on", action: func() { _ = setAutostart(false) }})
	} else {
		m.items = append(m.items, menuItem{label: "start_off", action: func() { _ = setAutostart(true) }})
	}
	m.items = append(m.items, menuItem{label: "zamknij", action: func() { p.quit = true }})
	m.open = true
	m.ticks = 0
	m.resetRunes()
	watchClicks(true)
	m.hover = -1
}

func (m *Menu) close() {
	m.open = false
	watchClicks(false)
}

func (p *Pet) setScale(s int) {
	if s < 1 || s > 4 {
		return
	}
	// keep the cat's feet where they are
	cx := p.baseX + p.baseW()/2
	p.cfg.Scale = s
	if p.water.up { // there may be no room for it now; it comes back in a moment
		p.water.drop()
		p.water.wait = 2
	}
	p.baseX = p.clampX(cx - p.baseW()/2)
	end := p.baseX + p.stillGoes()*p.scale() // it still needs room to finish what it is doing
	p.baseX = p.clampX(p.baseX + p.clampX(end) - end)
	p.baseY = p.floorY()
	p.center()
	p.cfg.X = p.baseX
	saveConfig(p.cfg)
}

const menuMost = 12 // the most items Open can put in the menu

func (m *Menu) frameH() int { return m.frameFor(len(m.items)) }

// maxH is the height of the fullest menu with the smoke.
func (m *Menu) maxH() int { return m.frameFor(menuMost) + menuSmokeH }

func (m *Menu) frameFor(items int) int {
	least := (m.top.Bounds().Dy() + m.bottom.Bounds().Dy()) * menuPx
	h := menuHeadH + items*menuItemH + menuFootH
	return max(least, (h+menuPx-1)/menuPx*menuPx)
}

// size of the menu together with the smoke above it
func (m *Menu) size() (int, int) {
	return m.top.Bounds().Dx() * menuPx, m.frameH() + menuSmokeH
}

// frame rectangle inside the actual window (DIP)
func (m *Menu) rect() (x, y, w, h float64) {
	mw, _ := m.size()
	ox, oy := m.p.canvasOrigin() // centred on the cat, as far as the window allows
	x = math.Floor(ox + (m.p.baseW()-float64(mw))/2)
	x = math.Max(0, math.Min(float64(m.p.winW-mw), x))
	y = 4 + menuSmokeH
	if m.p.tall { // right above the cat's head, or as high as there is room
		y = math.Max(y, math.Floor(oy+m.p.baseH()-menuAbove*m.p.scale())-4-float64(m.frameH()))
	}
	return x, y, float64(mw), float64(m.frameH())
}

func (m *Menu) handle(mx, my float64) {
	x, y, w, h := m.rect()
	m.hover = -1
	m.t += dt
	// a click in another program or on the desktop; the one that opened the menu may come late
	m.ticks++
	if clicked := clickedAnywhere(); clicked && m.ticks > 5 && !(mx >= x && mx < x+w && my >= y && my < y+h) {
		m.close()
		return
	}
	if mx >= x+menuInL && mx < x+w-menuInR && my >= y+menuHeadH && my < y+h-menuFootH {
		m.hover = int((my - y - menuHeadH) / menuItemH)
		if m.hover >= len(m.items) {
			m.hover = -1
		}
	}
	m.lightRunes()
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		m.close()
		return
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		if m.hover >= 0 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			it := m.items[m.hover]
			if !it.keep {
				m.close()
			}
			it.action()
			return
		}
		inside := mx >= x && mx < x+w && my >= y && my < y+h
		if !inside {
			m.close()
		}
	}
}

func screenRect(x, y, w, h float64) image.Rectangle {
	return image.Rect(int(math.Round(x)), int(math.Round(y)), int(math.Round(x+w)), int(math.Round(y+h)))
}

func (m *Menu) fill(dst layer, x, y, w, h float64, c color.Color) {
	s := dsf()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w*s, h*s)
	op.GeoM.Translate(x*s, y*s)
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(m.white, op)
}

// img draws a picture with its corner at (x, y) DIP; px = DIP per pixel of the picture
func (m *Menu) img(dst layer, im *ebiten.Image, x, y, px, py, alpha float64) {
	s := dsf()
	op := &ebiten.DrawImageOptions{}
	if px == 1 {
		op.Filter = ebiten.FilterLinear // text
	}
	op.GeoM.Scale(px*s, py*s)
	op.GeoM.Translate(math.Round(x*s), math.Round(y*s))
	op.ColorScale.ScaleAlpha(float32(alpha))
	dst.DrawImage(im, op)
}

// smoke rises from the curls in the upper corners of the frame
func (m *Menu) drawSmoke(dst layer, x, y, w float64) {
	const n, life = 3, 3.6
	for side := range 2 {
		for i := range n {
			a := math.Mod(m.t+life*(float64(i)+0.5*float64(side))/n, life) / life
			k := a * a * (3 - 2*a)
			px := 52 + math.Sin(a*5+float64(i*2))*5
			if side == 1 {
				px = w - px
			}
			im := m.p.smoke[min(5, int(a*6))]
			alpha := math.Min(1, math.Min(a, 1-a)*4) * 0.65
			m.img(dst, im, x+math.Round((px-16)/2)*2, y+math.Round((-2-k*20)/2)*2, 2, 2, alpha)
		}
	}
}

func (m *Menu) Draw(dst layer) {
	x, y, w, h := m.rect()
	m.drawSmoke(dst, x, y, w)
	topH, botH := float64(m.top.Bounds().Dy()*menuPx), float64(m.bottom.Bounds().Dy()*menuPx)
	m.img(dst, m.top, x, y, menuPx, menuPx, 1)
	if rest := h - topH - botH; rest > 0 {
		m.img(dst, m.mid, x, y+topH, menuPx, rest, 1)
	}
	m.img(dst, m.bottom, x, y+h-botH, menuPx, menuPx, 1)

	t := m.labels["tytul"]
	m.img(dst, t, x+math.Floor((w-float64(t.Bounds().Dx()))/2), y+33, 1, 1, 1)
	m.fill(dst, x+w/2-40, y+menuHeadH-8, 80, 2, colLine)

	if i := m.hover; i >= 0 {
		iy := y + menuHeadH + float64(i*menuItemH)
		m.fill(dst, x+menuInL+2, iy, w-menuInL-menuInR-4, menuItemH, colEdge)
		m.fill(dst, x+menuInL, iy+2, w-menuInL-menuInR, menuItemH-4, colEdge)
		m.fill(dst, x+menuInL+2, iy+2, w-menuInL-menuInR-4, menuItemH-4, colHover)
	}
	m.drawPlanks(dst, x, y)
	for i, it := range m.items {
		iy := y + menuHeadH + float64(i*menuItemH)
		ic := m.icons[it.label]
		m.img(dst, ic, x+menuInL+6, iy+math.Floor((menuItemH/menuPx-float64(ic.Bounds().Dy()))/2)*menuPx, menuPx, menuPx, 1)
		l := m.labels[it.label]
		m.img(dst, l, x+menuInL+27, iy+math.Floor((menuItemH-float64(l.Bounds().Dy()))/2), 1, 1, 1)
		if i == m.hover && l.Bounds().Dx() < 90 {
			m.img(dst, m.leaf, x+w-menuInR-18, iy+5, menuPx, menuPx, 1)
		}
	}
}
