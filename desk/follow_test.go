package desk_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestStartMenuFollowsAShrinkingSubmenu(t *testing.T) {
	menu := func(names ...string) []desk.Program {
		var sub []desk.Program
		for _, n := range names {
			sub = append(sub, desk.Program{ID: n, Name: n, Icon: icon.File})
		}
		return []desk.Program{{ID: "g", Name: "GAMES", Icon: icon.File, Programs: sub}}
	}
	programs := ui.NewSignalFunc(menu("A", "B", "C"), nil)
	ran := ""
	tt := view(t, 500, 400, newWorld(), func() { desk.StartMenu("Start", programs, func(p string) { ran = p }) })
	tt.Key(0, ui.KeyTab)
	for _, key := range []ui.Key{ui.KeyUp, ui.KeyRight, ui.KeyUp} {
		tt.Key(0, key)
	}
	set(tt, programs, menu("A"))
	tt.Key(0, ui.KeyEnter)
	if ran != "GAMES/A" {
		t.Fatalf("Enter ran %q", ran)
	}
}

func TestTaskbarCursorFollowsClosedWindows(t *testing.T) {
	all := []desk.TaskWindow{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}, {ID: "c", Title: "C"}}
	windows, active := ui.NewSignalFunc(all, nil), ui.NewSignal("")
	tt := view(t, 700, 300, newWorld(), func() { desk.Taskbar("Bar", windows, active, desk.TaskbarOptions{}) })
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	set(tt, windows, all[:2])
	tt.Key(0, ui.KeyEnter)
	if active.Peek() != "b" {
		t.Fatalf("Enter after a close chose %q", active.Peek())
	}
}

func TestDockNamesTheFocusedAppAsThePointerLeaves(t *testing.T) {
	apps := []desk.DockApp{{ID: "a", Name: "ALPHA", Icon: icon.File}, {ID: "b", Name: "BETA", Icon: icon.File}}
	wd := newWorld()
	wd.reduce = true
	tt := view(t, 400, 300, wd, func() { desk.Dock("Dock", apps, func(string) {}) })
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	names := func() []byte {
		b := find(t, tt, "Dock")
		img := tt.Image()
		var out []byte
		for y := int(b.Y) - 2*pixel.LineHeight; y < int(b.Y)-4; y++ {
			out = append(out, img.Pix[y*img.Stride:(y+1)*img.Stride]...)
		}
		return out
	}
	focused := append([]byte(nil), names()...)
	tt.MoveTo(find(t, tt, "BETA").Center())
	tt.Frame()
	if bytes.Equal(focused, names()) {
		t.Fatal("the pointed app's name did not show")
	}
	tt.MoveTo(ui.Point{X: 390, Y: 290})
	tt.Frame()
	if !bytes.Equal(focused, names()) {
		t.Fatal("the focused app lost its name")
	}
}

func TestAppWindowOffRestsItsContent(t *testing.T) {
	off := ui.NewSignal(false)
	var inert ui.Reader[bool]
	tt := view(t, 700, 500, newWorld(), func() {
		desk.AppWindow("WIN", ui.NewSignal(0), ui.NewSignal(0), desk.AppWindowOptions{}, func() {
			k := pixel.K()
			inert = k.Inert()
			dark := ui.Box().Style(style.Width(k.D(20)), style.Height(k.D(20))).Role(ui.RoleGroup).Label("DARK")
			pixel.Paint(k, dark, func(g pixel.Canvas) { g.Rect(0, 0, g.W, g.H, pixel.Ink) }, nil)
		}).Disabled(off)
	})
	for _, want := range []bool{true, false} {
		set(tt, off, want)
		tt.Frame()
		if inert.Peek() != want {
			t.Fatalf("disabled %v, its content inert %v", want, inert.Peek())
		}
		x, y, w, h := dots(find(t, tt, "DARK"))
		if veiled := count(tt.Image(), x, y, w, h, pixel.Face) > 0; veiled != want {
			t.Fatalf("disabled %v, veiled %v", want, veiled)
		}
	}
}
