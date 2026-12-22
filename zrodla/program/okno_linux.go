package main

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"

	"github.com/ebitengine/purego"
)

// openWindows: the windows that the window manager looks after, without the minimized ones. true =
// on the screen (here always). On Wayland only the programs that go through XWayland can be seen, except on
// Hyprland, which tells about all of them. A variable for the tests.
var openWindows = func() (map[uintptr]bool, bool) {
	if onHyprland() {
		return windowsHyprland()
	}
	if !area.tried {
		connectArea()
	}
	if area.d == 0 {
		return nil, false
	}
	// see busyFullscreen
	area.grab(area.d)
	defer func() {
		area.ungrab(area.d)
		area.flush(area.d)
	}()
	const xaAtom, xaWindow = 4, 33
	all := property(area.root, area.clients, xaWindow, 4096)
	if len(all) == 0 {
		return nil, false
	}
	now := make(map[uintptr]bool, len(all))
	for _, w := range all {
		if !slices.Contains(property(uintptr(w), area.state, xaAtom, 64), int64(area.hidden)) {
			now[uintptr(w)] = true
		}
	}
	return now, true
}

// windowSide: how far (px) to the right of the cat's window the middle of this one is; where =
// this is known, ok = it is still there and worth looking at.
var windowSide = func(id uintptr) (far float64, where, ok bool) {
	if onHyprland() {
		return sideHyprland(id)
	}
	if area.d == 0 || !connectGeometry() {
		return 0, false, false
	}
	// see busyFullscreen
	area.grab(area.d)
	defer func() {
		area.ungrab(area.d)
		area.flush(area.d)
	}()
	const xaAtom, xaCardinal, xaWindow = 4, 6, 33
	all := property(area.root, area.clients, xaWindow, 4096)
	if !slices.Contains(all, int64(id)) {
		return 0, false, false
	}
	ours := func(w int64) bool {
		pid := property(uintptr(w), area.pid, xaCardinal, 1)
		return len(pid) == 1 && pid[0] == int64(os.Getpid())
	}
	if ours(int64(id)) {
		return 0, false, false
	}
	// not for questions, panels and pictures shown while a program starts
	if kind := property(id, geometry.kind, xaAtom, 16); len(kind) > 0 && !slices.Contains(kind, int64(geometry.normal)) {
		return 0, false, false
	}
	state := property(id, area.state, xaAtom, 64)
	if slices.Contains(state, int64(area.hidden)) || slices.Contains(state, int64(geometry.skip)) {
		return 0, false, false
	}
	middle, ok := middleOf(id)
	if !ok {
		return 0, false, false
	}
	for _, w := range all {
		if ours(w) {
			if own, ok := middleOf(uintptr(w)); ok {
				return middle - own, true, true
			}
		}
	}
	return 0, false, true
}

var geometry struct {
	tried, ok          bool
	kind, normal, skip uintptr // atoms

	size func(d, w uintptr, root *uintptr, x, y *int32, width, height, border, depth *uint32) int32
	move func(d, from, to uintptr, x, y int32, toX, toY *int32, child *uintptr) int32
}

func connectGeometry() bool {
	g := &geometry
	if g.tried {
		return g.ok
	}
	g.tried = true
	defer func() { _ = recover() }()
	lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return false
	}
	var atom func(d uintptr, name *byte, onlyIfExists int32) uintptr
	purego.RegisterLibFunc(&atom, lib, "XInternAtom")
	purego.RegisterLibFunc(&g.size, lib, "XGetGeometry")
	purego.RegisterLibFunc(&g.move, lib, "XTranslateCoordinates")
	named := func(s string) uintptr {
		b := append([]byte(s), 0)
		return atom(area.d, &b[0], 0)
	}
	g.kind, g.normal = named("_NET_WM_WINDOW_TYPE"), named("_NET_WM_WINDOW_TYPE_NORMAL")
	g.skip = named("_NET_WM_STATE_SKIP_TASKBAR")
	g.ok = true
	return true
}

// middleOf: x of the middle of the window on the whole desktop
func middleOf(w uintptr) (float64, bool) {
	var root, child uintptr
	var x, y, left, top int32
	var width, height, border, depth uint32
	if geometry.size(area.d, w, &root, &x, &y, &width, &height, &border, &depth) == 0 ||
		geometry.move(area.d, w, area.root, 0, 0, &left, &top, &child) == 0 {
		return 0, false
	}
	return float64(left) + float64(width)/2, true
}

// hyprWindow is what Hyprland tells about a window.
type hyprWindow struct {
	Address string     `json:"address"`
	Mapped  bool       `json:"mapped"`
	Pid     int        `json:"pid"`
	At      [2]float64 `json:"at"`
	Size    [2]float64 `json:"size"`
}

var hyprList struct {
	asking bool
	answer chan string
	last   map[uintptr]hyprWindow // nil = not known
}

// windowsHyprland asks in the background, like idleHyprland; the answer comes one look later.
func windowsHyprland() (map[uintptr]bool, bool) {
	h := &hyprList
	if h.answer == nil {
		h.answer = make(chan string, 1)
	}
	select {
	case s := <-h.answer:
		h.asking, h.last = false, nil
		var list []hyprWindow
		if json.Unmarshal([]byte(s), &list) == nil {
			h.last = map[uintptr]hyprWindow{}
			for _, w := range list {
				if id, err := strconv.ParseUint(w.Address, 0, 64); err == nil && w.Mapped {
					h.last[uintptr(id)] = w
				}
			}
		}
	default:
	}
	if !h.asking {
		h.asking = true
		go func() { h.answer <- askHyprland("j/clients") }()
	}
	if h.last == nil {
		return nil, false
	}
	now := make(map[uintptr]bool, len(h.last))
	for id := range h.last {
		now[id] = true
	}
	return now, true
}

func sideHyprland(id uintptr) (far float64, where, ok bool) {
	w, ok := hyprList.last[id]
	if !ok || w.Pid == os.Getpid() {
		return 0, false, false
	}
	for _, own := range hyprList.last {
		if own.Pid == os.Getpid() {
			return w.At[0] + w.Size[0]/2 - own.At[0] - own.Size[0]/2, true, true
		}
	}
	return 0, false, true
}
