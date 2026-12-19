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
}

type Menu struct {
	p      *Pet
	open   bool
	items  []menuItem
	labels map[string]*ebiten.Image
	hover  int
	white  *ebiten.Image
}

const (
	menuItemH = 22
	menuPadX  = 12
	menuHeadH = 26
)

var (
	colPanel  = color.RGBA{36, 26, 23, 245}
	colBorder = color.RGBA{213, 175, 146, 255}
	colHover  = color.RGBA{93, 68, 56, 255}
	colLine   = color.RGBA{93, 68, 56, 255}
)

func NewMenu(p *Pet) *Menu {
	m := &Menu{p: p, labels: map[string]*ebiten.Image{}, hover: -1}
	for _, k := range []string{"poglaszcz", "spac", "obudz", "czytaj", "przeciagnij", "wiekszy", "mniejszy",
		"nadol", "start_on", "start_off", "zamknij", "tytul"} {
		m.labels[k] = loadImage("lbl_" + k + ".png")
	}
	m.white = ebiten.NewImage(1, 1)
	m.white.Fill(color.White)
	return m
}

func (m *Menu) Open() {
	p := m.p
	m.items = nil
	m.items = append(m.items, menuItem{"poglaszcz", func() { p.setState("wave") }})
	if p.state == "sleep" {
		m.items = append(m.items, menuItem{"obudz", func() { p.awake = 0; p.stretch("sit") }})
	} else {
		m.items = append(m.items, menuItem{"spac", func() { p.setState("sleep") }})
	}
	m.items = append(m.items, menuItem{"czytaj", func() { p.setState("read") }})
	m.items = append(m.items, menuItem{"przeciagnij", func() { p.stretch("") }})
	if p.cfg.Scale < 4 {
		m.items = append(m.items, menuItem{"wiekszy", func() { p.setScale(p.cfg.Scale + 1) }})
	}
	if p.cfg.Scale > 1 {
		m.items = append(m.items, menuItem{"mniejszy", func() { p.setScale(p.cfg.Scale - 1) }})
	}
	if p.cfg.FloorUp > 0 {
		m.items = append(m.items, menuItem{"nadol", func() {
			p.cfg.FloorUp = 0
			saveConfig(p.cfg)
		}})
	}
	if autostartEnabled() {
		m.items = append(m.items, menuItem{"start_on", func() { _ = setAutostart(false) }})
	} else {
		m.items = append(m.items, menuItem{"start_off", func() { _ = setAutostart(true) }})
	}
	m.items = append(m.items, menuItem{"zamknij", func() { p.quit = true }})
	m.open = true
	m.hover = -1
}

func (p *Pet) setScale(s int) {
	if s < 1 || s > 4 {
		return
	}
	// keep the cat's feet where they are
	cx := p.baseX + p.baseW()/2
	p.cfg.Scale = s
	p.baseX = p.clampX(cx - p.baseW()/2)
	p.baseY = p.floorY()
	p.cfg.X = p.baseX
	saveConfig(p.cfg)
}

func (m *Menu) size() (int, int) {
	w := 0
	for _, it := range m.items {
		if b := m.labels[it.label].Bounds().Dx(); b > w {
			w = b
		}
	}
	w += 2 * menuPadX
	if w < 150 {
		w = 150
	}
	return w, menuHeadH + len(m.items)*menuItemH + 6
}

// menu rectangle inside the actual window (DIP)
func (m *Menu) rect() (x, y, w, h float64) {
	mw, mh := m.size()
	ww, _ := float64(m.p.winW), float64(m.p.winH)
	return math.Floor((ww - float64(mw)) / 2), 4, float64(mw), float64(mh)
}

func (m *Menu) handle(mx, my float64) {
	x, y, w, h := m.rect()
	m.hover = -1
	if mx >= x && mx < x+w && my >= y+menuHeadH && my < y+h-6 {
		m.hover = int((my - y - menuHeadH) / menuItemH)
		if m.hover >= len(m.items) {
			m.hover = -1
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		m.open = false
		return
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		if m.hover >= 0 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			act := m.items[m.hover].action
			m.open = false
			act()
			return
		}
		inside := mx >= x && mx < x+w && my >= y && my < y+h
		if !inside {
			m.open = false
		}
	}
}

func screenRect(x, y, w, h float64) image.Rectangle {
	return image.Rect(int(math.Round(x)), int(math.Round(y)), int(math.Round(x+w)), int(math.Round(y+h)))
}

func (m *Menu) fill(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	s := dsf()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w*s, h*s)
	op.GeoM.Translate(x*s, y*s)
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(m.white, op)
}

func (m *Menu) Draw(dst *ebiten.Image) {
	s := dsf()
	x, y, w, h := m.rect()
	m.fill(dst, x, y, w, h, colPanel)
	// border
	m.fill(dst, x, y, w, 1, colBorder)
	m.fill(dst, x, y+h-1, w, 1, colBorder)
	m.fill(dst, x, y, 1, h, colBorder)
	m.fill(dst, x+w-1, y, 1, h, colBorder)
	// title
	t := m.labels["tytul"]
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(s, s)
	op.GeoM.Translate((x+(w-float64(t.Bounds().Dx()))/2)*s, (y+5)*s)
	dst.DrawImage(t, op)
	m.fill(dst, x+6, y+menuHeadH-3, w-12, 1, colLine)

	for i, it := range m.items {
		iy := y + menuHeadH + float64(i*menuItemH)
		if i == m.hover {
			m.fill(dst, x+3, iy, w-6, menuItemH, colHover)
		}
		l := m.labels[it.label]
		o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		o.GeoM.Scale(s, s)
		o.GeoM.Translate((x+menuPadX)*s, (iy+(menuItemH-float64(l.Bounds().Dy()))/2)*s)
		dst.DrawImage(l, o)
	}
}
