//go:build windows

package main

import (
	"image"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/sys/windows/registry"
)

var (
	user32                = syscall.NewLazyDLL("user32.dll")
	procSystemParamsInfoW = user32.NewProc("SystemParametersInfoW")
)

// singleThread: on Windows it changes nothing (measured 20.12.2026: 34% with it, 35% without),
// so it stays off, as Ebitengine recommends.
const singleThread = false

// vsync: the transparent window goes through OpenGL, and there GLFW waits for the screen with
// DwmFlush, which on the AMD driver burns ~10 ms of the processor on every shown frame. The cat
// keeps its own pace (pacer in obraz.go) and the desktop composer shows the frame at the next
// refresh anyway, so nothing tears. Measured 20.12.2026: 35% -> 9% of a core.
const vsync = false

type rect32 struct{ Left, Top, Right, Bottom int32 }

// workArea returns the usable desktop area (without the taskbar) in physical pixels.
func workArea() (x, y, w, h int, ok bool) {
	const spiGetWorkArea = 0x0030
	var r rect32
	ret, _, _ := procSystemParamsInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&r)), 0)
	if ret == 0 {
		return 0, 0, 0, 0, false
	}
	return int(r.Left), int(r.Top), int(r.Right - r.Left), int(r.Bottom - r.Top), true
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func installedExe() string {
	d := os.Getenv("LOCALAPPDATA")
	if d == "" {
		d, _ = os.UserConfigDir()
	}
	return filepath.Join(d, "Deus", "Deus.exe")
}

func autostartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue("Deus")
	return err == nil
}

func setAutostart(on bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		err := k.DeleteValue("Deus")
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	dst := installedExe()
	if err := copySelf(dst); err != nil {
		// the pendrive is no longer there, but the copy from the last time will do
		if _, gone := os.Stat(dst); gone != nil {
			return err
		}
	}
	return k.SetStringValue("Deus", `"`+dst+`"`)
}

// copySelf copies the running program to dst, so autostart works without the pendrive.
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
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	out.Close()
	_ = os.Remove(dst)
	return os.Rename(tmp, dst)
}

var (
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procGetClassNameW       = user32.NewProc("GetClassNameW")
	procGetWindowThreadPID  = user32.NewProc("GetWindowThreadProcessId")
	procMonitorFromWindow   = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW     = user32.NewProc("GetMonitorInfoW")
)

type monitorInfo struct {
	CbSize  uint32
	Monitor rect32
	Work    rect32
	Flags   uint32
}

// otherAppFullscreen reports whether some other program (a game, a video…)
// covers the whole monitor, so the cat can step aside.
func otherAppFullscreen() bool {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return false
	}
	buf := make([]uint16, 64)
	procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 64)
	switch syscall.UTF16ToString(buf) {
	case "Progman", "WorkerW", "Shell_TrayWnd", "#32769": // the last one: the bare desktop
		return false
	}
	// Our own window? (Checked by process id. Do NOT use GetWindowText here:
	// it sends a message to our own UI thread, which is waiting for this
	// game thread, and the program freezes.)
	var pid uint32
	procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == uint32(os.Getpid()) {
		return false
	}
	var r rect32
	if ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return false
	}
	const monitorDefaultToNearest = 2
	mon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if mon == 0 {
		return false
	}
	mi := monitorInfo{CbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
	if ok, _, _ := procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi))); ok == 0 {
		return false
	}
	m := mi.Monitor
	return r.Left <= m.Left && r.Top <= m.Top && r.Right >= m.Right && r.Bottom >= m.Bottom
}

// busyFullscreen: the reminder to drink has to wait. A variable, so that tests can change it.
var busyFullscreen = otherAppFullscreen

var (
	procGetLastInputInfo = user32.NewProc("GetLastInputInfo")
	procGetTickCount     = syscall.NewLazyDLL("kernel32.dll").NewProc("GetTickCount")
)

// idleTime: s since the last touch of the mouse or the keyboard. A variable for the tests.
var idleTime = func() (float64, bool) {
	in := struct{ size, time uint32 }{size: 8}
	if ok, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&in))); ok == 0 {
		return 0, false
	}
	now, _, _ := procGetTickCount.Call()
	return float64(uint32(now)-in.time) / 1000, true // right also when the counter starts anew
}

// canSetInputArea: yes, so the window always has room for the menu and never changes its size
// (see "tall" in pet.go). DEUS_SMALL=1 brings back the old small window, for comparing.
func canSetInputArea() bool { return os.Getenv("DEUS_SMALL") == "" }

// blinkOnResize is for systems where the window has to stay small.
func blinkOnResize() bool { return false }

// passing: clicks go through our window to whatever is below.
var passing bool

// setInputArea is called on every tick; areas in physical pixels of the window, whole = the
// menu is open and everything takes clicks. Windows cannot let the clicks through in a part of a
// window only, so the whole window lets them through as long as the mouse is not over an area.
func setInputArea(areas []image.Rectangle, whole bool) {
	want := !whole
	at := image.Pt(ebiten.CursorPosition())
	for _, a := range areas {
		if at.In(a) {
			want = false
		}
	}
	if want == passing {
		return
	}
	if !whole && leftHeld() {
		return // something is being dragged: the cat, or a thing from the program below
	}
	passing = want
	ebiten.SetWindowMousePassthrough(want)
}

func leftHeld() bool {
	state, _, _ := procGetAsyncKeyState.Call(1)
	return state&0x8000 != 0
}

var (
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	buttonHeld           [3]bool
)

func watchClicks(on bool) {
	if on {
		clickedAnywhere() // forget the clicks from before
	}
}

// clickedAnywhere: was a mouse button pressed since the last call, in any program?
func clickedAnywhere() bool {
	hit := false
	for i, button := range []uintptr{1, 2, 4} { // left, right, middle
		state, _, _ := procGetAsyncKeyState.Call(button)
		held := state&0x8000 != 0
		// pressed in the meantime, or held now and not before
		hit = hit || state&1 != 0 || (held && !buttonHeld[i])
		buttonHeld[i] = held
	}
	return hit
}
