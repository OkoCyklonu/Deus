//go:build linux

package main

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

// idleTime: s since the last touch of the mouse or the keyboard; false = cannot be told.
//
// X11 keeps such a counter itself (IDLETIME of the SYNC extension). On Wayland it counts only
// what happens over the programs that go through XWayland, so there it is of no use; Hyprland at
// least says where the mouse is. A variable, so that tests can change it.
var idleTime = func() (float64, bool) {
	if onHyprland() {
		return idleHyprland()
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return 0, false
	}
	if !idle.tried {
		connectIdle()
	}
	if idle.counter == 0 {
		return 0, false
	}
	var v xsyncValue
	if idle.query(idle.d, idle.counter, &v) == 0 {
		return 0, false
	}
	return float64(int64(v.Hi)<<32|int64(v.Lo)) / 1000, true
}

type xsyncValue struct {
	Hi int32
	Lo uint32
}

type xsyncCounter struct {
	name       *byte
	id         uintptr
	resolution xsyncValue
}

var idle struct {
	tried      bool
	d, counter uintptr
	query      func(d, counter uintptr, v *xsyncValue) int32
}

func connectIdle() {
	idle.tried = true
	defer func() {
		if recover() != nil {
			idle.counter = 0
		}
	}()
	x11, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	ext, err := purego.Dlopen("libXext.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	var (
		open     func(name uintptr) uintptr
		closeD   func(d uintptr) int32
		here     func(d uintptr, event, errBase *int32) int32
		start    func(d uintptr, major, minor *int32) int32
		list     func(d uintptr, n *int32) uintptr
		freeList func(l uintptr)
	)
	purego.RegisterLibFunc(&open, x11, "XOpenDisplay")
	purego.RegisterLibFunc(&closeD, x11, "XCloseDisplay")
	purego.RegisterLibFunc(&here, ext, "XSyncQueryExtension")
	purego.RegisterLibFunc(&start, ext, "XSyncInitialize")
	purego.RegisterLibFunc(&list, ext, "XSyncListSystemCounters")
	purego.RegisterLibFunc(&freeList, ext, "XSyncFreeSystemCounterList")
	purego.RegisterLibFunc(&idle.query, ext, "XSyncQueryCounter")
	d := open(0)
	if d == 0 {
		return
	}
	var a, b, n int32
	if here(d, &a, &b) != 0 && start(d, &a, &b) != 0 {
		if l := list(d, &n); l != 0 {
			for _, c := range unsafe.Slice((*xsyncCounter)(unsafe.Pointer(l)), n) {
				if cString(c.name) == "IDLETIME" {
					idle.counter = c.id
				}
			}
			freeList(l)
		}
	}
	if idle.counter == 0 {
		closeD(d)
		return
	}
	idle.d = d
}

func cString(p *byte) string {
	var s []byte
	for ; p != nil && *p != 0 && len(s) < 64; p = (*byte)(unsafe.Add(unsafe.Pointer(p), 1)) {
		s = append(s, *p)
	}
	return string(s)
}

var hypr struct {
	asking bool
	answer chan string
	last   string
	moved  time.Time
}

// idleHyprland: the mouse and the window in use are asked for in the background, so that the cat
// never waits for the answer. Typing alone, for a long time in one window, cannot be seen.
func idleHyprland() (float64, bool) {
	h := &hypr
	if h.answer == nil {
		h.answer = make(chan string, 1)
	}
	select {
	case now := <-h.answer:
		h.asking = false
		if now == "" {
			h.last = ""
		} else if now != h.last {
			h.last, h.moved = now, time.Now().Round(0) // the clock on the wall also counts the sleep of the computer
		}
	default:
	}
	if !h.asking {
		h.asking = true
		go func() { h.answer <- askHyprland("[[BATCH]]cursorpos;activewindow") }()
	}
	if h.last == "" {
		return 0, false
	}
	return time.Now().Round(0).Sub(h.moved).Seconds(), true
}

func askHyprland(what string) string {
	path := filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "hypr", os.Getenv("HYPRLAND_INSTANCE_SIGNATURE"), ".socket.sock")
	c, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return ""
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := c.Write([]byte(what)); err != nil {
		return ""
	}
	b, _ := io.ReadAll(io.LimitReader(c, 1<<16))
	return string(b)
}
