package main

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A made-up Hyprland with the cat, a program, and later another one.
func TestWindowsOnHyprland(t *testing.T) {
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
	one := func(id, pid, x, w int) string {
		return fmt.Sprintf(`{"address":"0x%x","mapped":true,"pid":%d,"at":[%d,20],"size":[%d,300],"title":"a"}`, id, pid, x, w)
	}
	cat := one(0xa1, os.Getpid(), 1000, 200)
	list := make(chan string, 1)
	list <- "[" + cat + "," + one(0xb2, 1, 0, 500) + "]"
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			b := make([]byte, 200)
			n, _ := c.Read(b)
			s := <-list
			list <- s
			if strings.Contains(string(b[:n]), "j/clients") {
				_, _ = c.Write([]byte(s))
			}
			c.Close()
		}
	}()
	ask := func() (now map[uintptr]bool, ok bool) {
		for range 10 {
			now, ok = openWindows()
			time.Sleep(20 * time.Millisecond)
		}
		return
	}
	if now, ok := ask(); !ok || len(now) != 2 || !now[0xb2] {
		t.Errorf("two windows: %v, %v", now, ok)
	}
	<-list
	list <- "[" + cat + "," + one(0xb2, 1, 0, 500) + "," + one(0xc3, 2, 1400, 400) + "]"
	if now, ok := ask(); !ok || !now[0xc3] {
		t.Errorf("a new window: %v, %v", now, ok)
	}
	if far, where, ok := windowSide(0xc3); far != 500 || !where || !ok {
		t.Errorf("on the right: %v, %v, %v", far, where, ok)
	}
	if far, _, _ := windowSide(0xb2); far != -850 {
		t.Errorf("on the left: %v", far)
	}
	if _, _, ok := windowSide(0xa1); ok {
		t.Error("the cat looks at itself")
	}
	ln.Close()
	if _, ok := ask(); ok {
		t.Error("no compositor, but it still claims to know")
	}
}
