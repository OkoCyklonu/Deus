//go:build linux

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/ebitengine/purego"
)

// workArea reads _NET_WORKAREA from the X server (physical pixels).
// Many desktops (Cinnamon, XFCE, KDE…) publish it; when missing we fall back
// to the full monitor.
func workArea() (x, y, w, h int, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return 0, 0, 0, 0, false
	}
	var (
		xOpenDisplay       func(name uintptr) uintptr
		xCloseDisplay      func(d uintptr) int32
		xDefaultRoot       func(d uintptr) uintptr
		xInternAtom        func(d uintptr, name *byte, onlyIfExists int32) uintptr
		xFree              func(p uintptr) int32
		xGetWindowProperty func(d, w, prop uintptr, off, length int64, del int32, reqType uintptr,
			actType *uintptr, actFmt *int32, nitems, after *uint64, data *uintptr) int32
	)
	purego.RegisterLibFunc(&xOpenDisplay, lib, "XOpenDisplay")
	purego.RegisterLibFunc(&xCloseDisplay, lib, "XCloseDisplay")
	purego.RegisterLibFunc(&xDefaultRoot, lib, "XDefaultRootWindow")
	purego.RegisterLibFunc(&xInternAtom, lib, "XInternAtom")
	purego.RegisterLibFunc(&xFree, lib, "XFree")
	purego.RegisterLibFunc(&xGetWindowProperty, lib, "XGetWindowProperty")

	d := xOpenDisplay(0)
	if d == 0 {
		return 0, 0, 0, 0, false
	}
	defer xCloseDisplay(d)
	name := append([]byte("_NET_WORKAREA"), 0)
	atom := xInternAtom(d, &name[0], 1)
	if atom == 0 {
		return 0, 0, 0, 0, false
	}
	const xaCardinal = 6
	var actType uintptr
	var actFmt int32
	var n, after uint64
	var data uintptr
	if xGetWindowProperty(d, xDefaultRoot(d), atom, 0, 4, 0, xaCardinal, &actType, &actFmt, &n, &after, &data) != 0 || data == 0 {
		return 0, 0, 0, 0, false
	}
	defer xFree(data)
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

// otherAppFullscreen is not detected on Linux (window managers handle stacking there).
func otherAppFullscreen() bool { return false }
