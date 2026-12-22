//go:build linux

package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A made-up Hyprland: the mouse stands still, then moves, then the compositor goes away.
func TestIdleOnHyprland(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "x")
	if err := os.MkdirAll(filepath.Join(dir, "hypr", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", filepath.Join(dir, "hypr", "x", ".socket.sock"))
	if err != nil {
		t.Fatal(err)
	}
	mouse := make(chan string, 1)
	mouse <- "100, 200"
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			b := make([]byte, 200)
			n, _ := c.Read(b)
			at := <-mouse
			mouse <- at
			if strings.Contains(string(b[:n]), "cursorpos") {
				_, _ = c.Write([]byte(at))
			}
			c.Close()
		}
	}()
	ask := func(for_ time.Duration) (idle float64, ok bool) {
		for end := time.Now().Add(for_); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			idle, ok = idleTime()
		}
		return
	}
	if s, ok := ask(700 * time.Millisecond); !ok || s < 0.4 {
		t.Errorf("mouse still for 0.7 s: %.2f, %v", s, ok)
	}
	<-mouse
	mouse <- "101, 200"
	if s, ok := ask(200 * time.Millisecond); !ok || s > 0.25 {
		t.Errorf("mouse just moved: %.2f, %v", s, ok)
	}
	ln.Close()
	if _, ok := ask(200 * time.Millisecond); ok {
		t.Error("no compositor, but it still claims to know")
	}
}

// The counter of a real X server grows.
func TestIdleOnX(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "")
	a, ok := idleTime()
	time.Sleep(300 * time.Millisecond)
	b, _ := idleTime()
	if !ok || b-a < 0.2 || b-a > 0.6 {
		t.Errorf("idle %.2f, then %.2f, %v", a, b, ok)
	}
}
