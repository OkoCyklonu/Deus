//go:build linux

package main

import (
	"image"
	"os"
	"slices"
	"unsafe"

	"github.com/ebitengine/purego"
)

// The input shape (X11 SHAPE extension) decides which part of our window takes clicks;
// the rest lets them through to whatever is below.

type xrect struct {
	X, Y int16
	W, H uint16
}

var shape struct {
	d, win, root uintptr
	last         []xrect
	lost         int // ticks without finding the window

	flush      func(d uintptr) int32
	grab       func(d uintptr) int32
	ungrab     func(d uintptr) int32
	queryTree  func(d, w uintptr, root, parent, children *uintptr, n *uint32) int32
	free       func(p uintptr) int32
	getProp    func(d, w, prop uintptr, off, length int64, del int32, reqType uintptr, actType *uintptr, actFmt *int32, nitems, after *uint64, data *uintptr) int32
	pidAtom    uintptr
	rectangles func(d, w uintptr, kind, x, y int32, rects *xrect, n, op, ordering int32)
}

// onHyprland: there every window takes clicks in its whole rectangle, whatever the input
// shape says (CViewHitTester and mouseMoveUnified in its sources), so a big window would
// block the programs above the cat.
func onHyprland() bool { return os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" }

// blinkOnResize: hide the cat for a moment when a small window grows or shrinks.
func blinkOnResize() bool { return onHyprland() }

// canSetInputArea connects to the X server. It says no without a compositor too: the
// empty part of the window is not transparent there, so the window has to stay small.
func canSetInputArea() (ok bool) {
	if onHyprland() {
		return false
	}
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	x11, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return false
	}
	ext, err := purego.Dlopen("libXext.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return false
	}
	var (
		open      func(name uintptr) uintptr
		closeD    func(d uintptr) int32
		root      func(d uintptr) uintptr
		atom      func(d uintptr, name *byte, onlyIfExists int32) uintptr
		owner     func(d, sel uintptr) uintptr
		shapeHere func(d uintptr, event, errBase *int32) int32
	)
	purego.RegisterLibFunc(&open, x11, "XOpenDisplay")
	purego.RegisterLibFunc(&closeD, x11, "XCloseDisplay")
	purego.RegisterLibFunc(&root, x11, "XDefaultRootWindow")
	purego.RegisterLibFunc(&atom, x11, "XInternAtom")
	purego.RegisterLibFunc(&owner, x11, "XGetSelectionOwner")
	purego.RegisterLibFunc(&shape.flush, x11, "XFlush")
	purego.RegisterLibFunc(&shape.grab, x11, "XGrabServer")
	purego.RegisterLibFunc(&shape.ungrab, x11, "XUngrabServer")
	purego.RegisterLibFunc(&shape.queryTree, x11, "XQueryTree")
	purego.RegisterLibFunc(&shape.free, x11, "XFree")
	purego.RegisterLibFunc(&shape.getProp, x11, "XGetWindowProperty")
	purego.RegisterLibFunc(&shapeHere, ext, "XShapeQueryExtension")
	purego.RegisterLibFunc(&shape.rectangles, ext, "XShapeCombineRectangles")

	d := open(0)
	if d == 0 {
		return false
	}
	var a, b int32
	cm := append([]byte("_NET_WM_CM_S0"), 0)
	pid := append([]byte("_NET_WM_PID"), 0)
	// Wayland always has a compositor, but right after logging in it may not have said so yet
	composited := os.Getenv("WAYLAND_DISPLAY") != "" || owner(d, atom(d, &cm[0], 0)) != 0
	if shapeHere(d, &a, &b) == 0 || !composited {
		closeD(d)
		return false
	}
	shape.d, shape.root, shape.pidAtom = d, root(d), atom(d, &pid[0], 0)
	return true
}

// setInputArea is called on every tick; areas in physical pixels of the window, whole = the
// menu is open and everything takes clicks.
func setInputArea(areas []image.Rectangle, whole bool) {
	rs := make([]xrect, 0, len(areas)+1)
	for _, a := range areas {
		rs = append(rs, xrect{int16(a.Min.X), int16(a.Min.Y), uint16(a.Dx()), uint16(a.Dy())})
	}
	if len(rs) == 0 {
		rs = append(rs, xrect{}) // the cat is off the screen: nothing takes clicks
	}
	if shape.d == 0 || (shape.win != 0 && slices.Equal(rs, shape.last)) {
		return
	}
	if shape.win == 0 {
		// right after the start the window may not be there yet
		if shape.lost++; shape.lost > 300 && shape.lost%300 != 0 {
			return
		}
		// nobody may close a window while we look: asking about a closed one ends the program
		shape.grab(shape.d)
		shape.win = findOwn(shape.root, 2)
		shape.ungrab(shape.d)
		shape.flush(shape.d)
		if shape.win == 0 {
			return
		}
	}
	const shapeInput, shapeSet = 2, 0
	shape.rectangles(shape.d, shape.win, shapeInput, 0, 0, &rs[0], int32(len(rs)), shapeSet, 0)
	shape.flush(shape.d)
	shape.last = rs
}

// findOwn looks for the window that belongs to this process, at most depth levels below w.
func findOwn(w uintptr, depth int) uintptr {
	var root, parent, children uintptr
	var n uint32
	if shape.queryTree(shape.d, w, &root, &parent, &children, &n) == 0 || children == 0 {
		return 0
	}
	list := append([]uintptr(nil), unsafe.Slice((*uintptr)(unsafe.Pointer(children)), n)...)
	shape.free(children)
	for _, c := range list {
		if windowPID(c) == os.Getpid() {
			return c
		}
	}
	if depth > 1 {
		for _, c := range list {
			if f := findOwn(c, depth-1); f != 0 {
				return f
			}
		}
	}
	return 0
}

func windowPID(w uintptr) int {
	const xaCardinal = 6
	var typ, data uintptr
	var format int32
	var n, after uint64
	if shape.getProp(shape.d, w, shape.pidAtom, 0, 1, 0, xaCardinal, &typ, &format, &n, &after, &data) != 0 || data == 0 {
		return 0
	}
	defer shape.free(data)
	if n < 1 || format != 32 {
		return 0
	}
	return int(*(*int64)(unsafe.Pointer(data)))
}
