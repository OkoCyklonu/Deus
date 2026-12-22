"""Łatka na silnik (Ebitengine, Linux/X11), wywołuje ją zbuduj.sh:  python3 latki_x11.py <folder ebiten>

Silnik w każdej klatce ok. 8 razy pyta serwer X (rozmiar, widoczność, fokus, minimalizacja, Caps Lock,
kursor) i czeka na odpowiedź; to była większość pracy siedzącego kotka. Serwer sam zawiadamia o każdej
zmianie, więc odpowiedzi pamiętamy, aż przyjdzie jakiekolwiek zdarzenie, i najwyżej 0,5 s (kursor 0,1 s).
Fokus służy w tym miejscu tylko do hamowania pętli, a to robi pacer (obraz.go); stan Caps Lock jest
niepotrzebny.
"""
import sys
from pathlib import Path

ui, glfw = Path(sys.argv[1]) / 'internal/ui', Path(sys.argv[1]) / 'internal/glfw'

(glfw / 'deus_linbsd.go').write_text('''//go:build freebsd || linux || netbsd

package glfw

import "time"

// asked keeps the last answers of the X server about a window until any event comes (Deus).
var asked struct {
	attribs, state, cursor struct {
		w  *Window
		at time.Time
	}
	attribsWas _XWindowAttributes
	stateWas   int
	x, y       float64
}

// forgetAnswers is called at every event: something may have changed.
func forgetAnswers() {
	asked.attribs.w, asked.state.w, asked.cursor.w = nil, nil, nil
}

func (w *Window) attributes() *_XWindowAttributes {
	a := &asked.attribs
	if a.w != w || time.Since(a.at) > time.Second/2 {
		asked.attribsWas = _XWindowAttributes{}
		xGetWindowAttributes(_glfw.platformWindow.display, w.platform.handle, &asked.attribsWas)
		a.w, a.at = w, time.Now()
	}
	return &asked.attribsWas
}

func (w *Window) state() int {
	a := &asked.state
	if a.w != w || time.Since(a.at) > time.Second/2 {
		asked.stateWas = getWindowState(w)
		a.w, a.at = w, time.Now()
	}
	return asked.stateWas
}

func (w *Window) cursorPos() (x, y float64) {
	a := &asked.cursor
	if a.w != w || time.Since(a.at) > time.Second/10 {
		var root, child _XID
		var rootX, rootY, childX, childY int32
		var mask uint32
		xQueryPointer(_glfw.platformWindow.display, w.platform.handle, &root, &child, &rootX, &rootY, &childX, &childY, &mask)
		asked.x, asked.y = float64(childX), float64(childY)
		a.w, a.at = w, time.Now()
	}
	return asked.x, asked.y
}
''')


def body(path, head, new):
    """Podmienia całą funkcję zaczynającą się od head."""
    s = path.read_text()
    if head + ' // Deus' in s:
        return
    assert s.count(head + '\n') == 1, f'{path}: nie znaleziono: {head}'
    a = s.index(head + '\n')
    b = s.index('\n}\n', a)
    path.write_text(s[:a] + head + ' // Deus\n' + new + s[b:])


x11 = glfw / 'x11_window_linbsd.go'
body(x11, 'func (w *Window) platformGetWindowSize() (width, height int, err error) {',
     '\ta := w.attributes()\n\treturn int(a.Width), int(a.Height), nil')
body(x11, 'func (w *Window) platformWindowVisible() bool {', '\treturn w.attributes().MapState == _IsViewable')
body(x11, 'func (w *Window) platformWindowIconified() bool {', '\treturn w.state() == _IconicState')
body(x11, 'func (w *Window) platformGetCursorPos() (xpos, ypos float64, err error) {',
     '\txpos, ypos = w.cursorPos()\n\treturn xpos, ypos, nil')
body(ui / 'ui_linbsd.go', 'func (u *glfwBackend) syncLockKeysFromOS() {', '')

for path, old, new in [
    (x11, 'func processEvent(event *_XEvent) error {\n', 'func processEvent(event *_XEvent) error {\n\tforgetAnswers() // Deus\n'),
    (ui / 'ui_glfw.go', 'if runtime.GOOS != "windows" {\n\t\t\ta, e := u.window.GetAttrib(glfw.Focused)',
     'if runtime.GOOS != "windows" && runtime.GOOS != "linux" { // Deus\n\t\t\ta, e := u.window.GetAttrib(glfw.Focused)'),
]:
    s = path.read_text()
    if new not in s:
        assert s.count(old) == 1, f'{path}: nie znaleziono: {old}'
        path.write_text(s.replace(old, new))
