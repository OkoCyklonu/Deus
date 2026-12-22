package main

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	procEnumWindows     = user32.NewProc("EnumWindows")
	procIsWindowVisible = user32.NewProc("IsWindowVisible")
	procGetWindow       = user32.NewProc("GetWindow")
	procGetWindowLongW  = user32.NewProc("GetWindowLongW")
	procIsIconic        = user32.NewProc("IsIconic")
	procDwmGetAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
)

// found is filled by eachWindow: the system calls it for every window. (A callback can never be
// freed, so there is only one.)
var (
	found      []uintptr
	eachWindow = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		found = append(found, hwnd)
		return 1
	})
)

// openWindows: the windows of programs, as on the taskbar, without the minimized ones; false = it exists, but on another
// virtual desktop or asleep. Nothing here sends messages to a window (see otherAppFullscreen).
// A variable for the tests.
var openWindows = func() (map[uintptr]bool, bool) {
	const gwOwner, dwmwaCloaked = 4, 14
	const toolWindow, noActivate = 0x80, 0x08000000
	gwlExStyle := -20
	found = found[:0]
	if ok, _, _ := procEnumWindows.Call(eachWindow, 0); ok == 0 {
		return nil, false
	}
	now := map[uintptr]bool{}
	for _, w := range found {
		if ok, _, _ := procIsWindowVisible.Call(w); ok == 0 {
			continue
		}
		if iconic, _, _ := procIsIconic.Call(w); iconic != 0 {
			continue
		}
		if owner, _, _ := procGetWindow.Call(w, gwOwner); owner != 0 {
			continue
		}
		if style, _, _ := procGetWindowLongW.Call(w, uintptr(gwlExStyle)); style&(toolWindow|noActivate) != 0 {
			continue
		}
		var cloaked uint32
		if procDwmGetAttribute.Find() == nil {
			procDwmGetAttribute.Call(w, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), 4)
		}
		now[w] = cloaked == 0
	}
	return now, true
}

// windowSide: how far (px) to the right of the cat's window the middle of this one is; where =
// this is known, ok = it is still there and worth looking at.
var windowSide = func(id uintptr) (far float64, where, ok bool) {
	var r rect32
	if ok, _, _ := procGetWindowRect.Call(id, uintptr(unsafe.Pointer(&r))); ok == 0 || r.Right-r.Left < 100 || r.Bottom-r.Top < 60 {
		return 0, false, false
	}
	if iconic, _, _ := procIsIconic.Call(id); iconic != 0 {
		return 0, false, false
	}
	pidOf := func(w uintptr) (pid uint32) {
		procGetWindowThreadPID.Call(w, uintptr(unsafe.Pointer(&pid)))
		return
	}
	us := uint32(os.Getpid())
	if pidOf(id) == us {
		return 0, false, false
	}
	for _, w := range found {
		var o rect32
		if visible, _, _ := procIsWindowVisible.Call(w); visible == 0 || pidOf(w) != us {
			continue
		}
		if got, _, _ := procGetWindowRect.Call(w, uintptr(unsafe.Pointer(&o))); got != 0 && o.Right > o.Left {
			return float64(r.Left+r.Right-o.Left-o.Right) / 2, true, true
		}
	}
	return 0, false, true
}
