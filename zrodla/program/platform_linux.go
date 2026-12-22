//go:build linux

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"unsafe"

	"github.com/ebitengine/purego"
)

// singleThread: passing every frame between threads took half of the cat's processor time.
const singleThread = true

// vsync: on Linux waiting for the screen costs nothing (see platform_windows.go for Windows).
const vsync = true

// area is our own connection to the X server, opened once.
var area struct {
	tried         bool
	d, root, atom uintptr

	active, clients, state, full, hidden, pid uintptr // atoms, see busyFullscreen

	grab, ungrab, flush func(d uintptr) int32

	free    func(p uintptr) int32
	getProp func(d, w, prop uintptr, off, length int64, del int32, reqType uintptr,
		actType *uintptr, actFmt *int32, nitems, after *uint64, data *uintptr) int32
}

func connectArea() {
	area.tried = true
	defer func() {
		if recover() != nil {
			area.d = 0
		}
	}()
	lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	var (
		open func(name uintptr) uintptr
		root func(d uintptr) uintptr
		atom func(d uintptr, name *byte, onlyIfExists int32) uintptr
	)
	purego.RegisterLibFunc(&open, lib, "XOpenDisplay")
	purego.RegisterLibFunc(&root, lib, "XDefaultRootWindow")
	purego.RegisterLibFunc(&atom, lib, "XInternAtom")
	purego.RegisterLibFunc(&area.free, lib, "XFree")
	purego.RegisterLibFunc(&area.getProp, lib, "XGetWindowProperty")
	purego.RegisterLibFunc(&area.grab, lib, "XGrabServer")
	purego.RegisterLibFunc(&area.ungrab, lib, "XUngrabServer")
	purego.RegisterLibFunc(&area.flush, lib, "XFlush")
	d := open(0)
	if d == 0 {
		return
	}
	named := func(s string) uintptr {
		b := append([]byte(s), 0)
		return atom(d, &b[0], 0)
	}
	area.root, area.atom = root(d), named("_NET_WORKAREA")
	area.active, area.clients = named("_NET_ACTIVE_WINDOW"), named("_NET_CLIENT_LIST")
	area.state, area.full = named("_NET_WM_STATE"), named("_NET_WM_STATE_FULLSCREEN")
	area.hidden, area.pid = named("_NET_WM_STATE_HIDDEN"), named("_NET_WM_PID")
	area.d = d
}

// workArea reads _NET_WORKAREA from the X server (physical pixels).
// Many desktops (Cinnamon, XFCE, KDE…) publish it; when missing we fall back
// to the full monitor.
func workArea() (x, y, w, h int, ok bool) {
	if !area.tried {
		connectArea()
	}
	if area.d == 0 {
		return 0, 0, 0, 0, false
	}
	const xaCardinal = 6
	var actType uintptr
	var actFmt int32
	var n, after uint64
	var data uintptr
	if area.getProp(area.d, area.root, area.atom, 0, 4, 0, xaCardinal, &actType, &actFmt, &n, &after, &data) != 0 || data == 0 {
		return 0, 0, 0, 0, false
	}
	defer area.free(data)
	if n < 4 || actFmt != 32 {
		return 0, 0, 0, 0, false
	}
	// format-32 properties are returned as C longs (8 bytes on 64-bit)
	v := unsafe.Slice((*int64)(unsafe.Pointer(data)), 4)
	if v[2] <= 0 || v[3] <= 0 {
		return 0, 0, 0, 0, false
	}
	return int(v[0]), int(v[1]), int(v[2]), int(v[3]), true
}

func installedExe() string {
	d, err := os.UserHomeDir()
	if err != nil {
		d = "/tmp"
	}
	return filepath.Join(d, ".local", "share", "deus", "deus")
}

func desktopFile() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(d, "autostart", "deus.desktop")
}

func autostartEnabled() bool {
	_, err := os.Stat(desktopFile())
	return err == nil
}

func setAutostart(on bool) error {
	if !on {
		err := os.Remove(desktopFile())
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	dst := installedExe()
	if err := copySelf(dst); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(desktopFile()), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=Deus\nComment=Kotek na pulpicie\nExec=\"%s\"\nX-GNOME-Autostart-enabled=true\nTerminal=false\n", dst)
	return os.WriteFile(desktopFile(), []byte(content), 0o644)
}

func copySelf(dst string) error {
	src, err := os.Executable()
	if err != nil {
		return err
	}
	if s, err := filepath.EvalSymlinks(src); err == nil {
		src = s
	}
	if filepath.Clean(src) == filepath.Clean(dst) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".new"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	out.Close()
	return os.Rename(tmp, dst)
}

// otherAppFullscreen: on Linux the cat does not hide (window managers handle stacking there).
func otherAppFullscreen() bool { return false }

// busyFullscreen: the program in use covers the whole screen, so the reminder to drink has to
// wait. On Wayland only the programs that go through XWayland can be seen. A variable, so that
// tests can change it.
var busyFullscreen = func() bool {
	if !area.tried {
		connectArea()
	}
	if area.d == 0 {
		return false
	}
	// nobody may close a window while we look: asking about a closed one ends the program
	area.grab(area.d)
	defer func() {
		area.ungrab(area.d)
		area.flush(area.d)
	}()
	const xaAtom, xaCardinal, xaWindow = 4, 6, 33
	win := property(area.root, area.active, xaWindow, 1)
	if len(win) == 0 || win[0] == 0 {
		return false
	}
	// it may name a window that is already gone
	all := property(area.root, area.clients, xaWindow, 4096)
	if !slices.Contains(all, win[0]) {
		return false
	}
	covers := func(w int64) bool {
		s := property(uintptr(w), area.state, xaAtom, 64)
		return slices.Contains(s, int64(area.full)) && !slices.Contains(s, int64(area.hidden))
	}
	// after a click on the cat its own window is the active one: is there a film behind it?
	if pid := property(uintptr(win[0]), area.pid, xaCardinal, 1); len(pid) == 1 && pid[0] == int64(os.Getpid()) {
		return slices.ContainsFunc(all, covers)
	}
	return covers(win[0])
}

// property reads at most most values of a format-32 property.
func property(w, name, typ uintptr, most int64) []int64 {
	var actType, data uintptr
	var actFmt int32
	var n, after uint64
	if area.getProp(area.d, w, name, 0, most, 0, typ, &actType, &actFmt, &n, &after, &data) != 0 || data == 0 {
		return nil
	}
	defer area.free(data)
	if n == 0 || actFmt != 32 {
		return nil
	}
	return append([]int64(nil), unsafe.Slice((*int64)(unsafe.Pointer(data)), n)...)
}
