//go:build linux

package main

import (
	"os"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/hajimehoshi/ebiten/v2"
)

// While the menu is open we listen to mouse buttons on the whole screen (XInput2 raw
// events), because a click in another program never reaches our window.

type xiMask struct {
	device int32
	length int32
	mask   *byte
}

var clicks struct {
	tried   bool
	d, root uintptr
	focused bool

	pending   func(d uintptr) int32
	nextEvent func(d uintptr, ev *[24]int64) int32
	sel       func(d, w uintptr, masks *xiMask, n int32) int32
	flush     func(d uintptr) int32
}

func connectClicks() {
	clicks.tried = true
	defer func() {
		if recover() != nil {
			clicks.d = 0
		}
	}()
	x11, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	xi, err := purego.Dlopen("libXi.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	var (
		open     func(name uintptr) uintptr
		closeD   func(d uintptr) int32
		root     func(d uintptr) uintptr
		queryExt func(d uintptr, name *byte, opcode, event, errBase *int32) int32
		version  func(d uintptr, major, minor *int32) int32
	)
	purego.RegisterLibFunc(&open, x11, "XOpenDisplay")
	purego.RegisterLibFunc(&closeD, x11, "XCloseDisplay")
	purego.RegisterLibFunc(&root, x11, "XDefaultRootWindow")
	purego.RegisterLibFunc(&queryExt, x11, "XQueryExtension")
	purego.RegisterLibFunc(&clicks.pending, x11, "XPending")
	purego.RegisterLibFunc(&clicks.nextEvent, x11, "XNextEvent")
	purego.RegisterLibFunc(&clicks.flush, x11, "XFlush")
	purego.RegisterLibFunc(&version, xi, "XIQueryVersion")
	purego.RegisterLibFunc(&clicks.sel, xi, "XISelectEvents")

	d := open(0)
	if d == 0 {
		return
	}
	name := append([]byte("XInputExtension"), 0)
	var op, a, b int32
	major, minor := int32(2), int32(2)
	if queryExt(d, &name[0], &op, &a, &b) == 0 || version(d, &major, &minor) != 0 {
		closeD(d)
		return
	}
	clicks.d, clicks.root = d, root(d)
}

// watchClicks starts or stops listening.
func watchClicks(on bool) {
	if on && !clicks.tried {
		connectClicks()
	}
	clicks.focused = false
	if clicks.d == 0 {
		return
	}
	const rawButtonPress, allMasterDevices = 15, 1
	var bits [4]byte
	if on {
		bits[rawButtonPress/8] = 1 << (rawButtonPress % 8)
	}
	clicks.sel(clicks.d, clicks.root, &xiMask{allMasterDevices, int32(len(bits)), &bits[0]}, 1)
	clicks.flush(clicks.d)
	for clicksPending() { // forget the old ones
	}
}

func clicksPending() bool {
	const genericEvent = 35
	hit := false
	for clicks.pending(clicks.d) > 0 {
		var ev [24]int64 // XEvent
		clicks.nextEvent(clicks.d, &ev)
		hit = hit || *(*int32)(unsafe.Pointer(&ev[0])) == genericEvent // we ask for nothing else
	}
	return hit
}

// clickedAnywhere: was a mouse button pressed since the last call, in any program?
func clickedAnywhere() bool {
	hit := clicks.d != 0 && clicksPending()
	// Wayland does not tell us about clicks in other programs; losing the focus is the
	// best sign that there was one.
	if clicks.d == 0 || os.Getenv("WAYLAND_DISPLAY") != "" {
		now := ebiten.IsFocused()
		hit = hit || (clicks.focused && !now)
		clicks.focused = now
	}
	return hit
}
