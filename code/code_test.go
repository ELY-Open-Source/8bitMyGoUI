package code_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/code"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func view(t *testing.T, w, h float32, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{}, build)
}

func click(t *testing.T, tt *uitest.Window, label string) {
	t.Helper()
	tt.Click(label)
}

func find(t *testing.T, tt *uitest.Window, label string) ui.Rect {
	t.Helper()
	return tt.Find(label)
}

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

// none is a color outside the palette.
const none pixel.Slot = 255

// at is the slot at dot x, y, or none.
func at(img *image.RGBA, x, y int) pixel.Slot {
	c := img.RGBAAt(2*x, 2*y)
	for s, want := range pixel.SpringDay.Colors {
		if c.R == want.R && c.G == want.G && c.B == want.B {
			return pixel.Slot(s)
		}
	}
	return none
}

// count is how many dots in a box hold s.
func count(img *image.RGBA, x, y, w, h int, s pixel.Slot) int {
	n := 0
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if at(img, i, j) == s {
				n++
			}
		}
	}
	return n
}

// dots is a found box in dots.
func dots(r ui.Rect) (x, y, w, h int) {
	return int(r.X / 2), int(r.Y / 2), int(r.W / 2), int(r.H / 2)
}

func mustPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", name)
		}
	}()
	fn()
}

// panics builds a view that must refuse.
func panics(t *testing.T, name string, build func()) {
	t.Helper()
	mustPanic(t, name, func() { view(t, 600, 300, build) })
}

func TestCodeBlockNumbersColorsAndCopies(t *testing.T) {
	copied := false
	src := ui.NewSignal("package main\n\nfunc main() {\n\tprintln(1)\n}\n")
	tt := view(t, 500, 300, func() {
		code.CodeBlock("main.go", src, code.CodeBlockOptions{OnCopy: func() { copied = true }})
	})
	// Tabs become four spaces; each line is read alone.
	for _, l := range []string{"package main", "func main() {", "    println(1)", "}"} {
		find(t, tt, l)
	}
	x, y, w, h := dots(find(t, tt, "package main"))
	img := tt.Image()
	if count(img, x, y, w, h, pixel.Accent) == 0 || count(img, x, y, 10, h, pixel.Faint) == 0 {
		t.Fatal("no Accent keyword or Faint line number on line 1")
	}
	click(t, tt, "COPY")
	if !copied || tt.Clipboard() != "package main\n\nfunc main() {\n    println(1)\n}" {
		t.Fatalf("copied %v: %q", copied, tt.Clipboard())
	}
	find(t, tt, "COPIED!")
	tt.Advance(2 * time.Second)
	find(t, tt, "COPY")
	uitest.Set(tt, src, "var x = 1")
	find(t, tt, "var x = 1")
}

func TestTerminalRunsAndRecalls(t *testing.T) {
	lines, input := ui.NewSignalFunc([]string{"READY."}, nil), ui.NewSignal("")
	var ran []string
	changes := 0
	tt := view(t, 500, 300, func() {
		code.Terminal("Shell", lines, input, code.TerminalOptions{OnRun: func(cmd string) {
			ran = append(ran, cmd)
			lines.Set(append(lines.Peek(), "$ "+cmd))
		}}).OnChange(func() { changes++ })
	})
	find(t, tt, "READY.")
	click(t, tt, "COMMAND")
	for _, cmd := range []string{"ls", "pwd", "pwd"} {
		tt.Type(cmd)
		tt.Key(0, ui.KeyEnter)
	}
	if len(ran) != 3 || ran[0] != "ls" || input.Peek() != "" || changes == 0 {
		t.Fatalf("ran %q, input %q, %d changes", ran, input.Peek(), changes)
	}
	find(t, tt, "$ pwd")
	// A draft waits below the history; repeats are kept once.
	tt.Type("ec")
	steps := []struct {
		key  ui.Key
		want string
	}{{ui.KeyUp, "pwd"}, {ui.KeyUp, "ls"}, {ui.KeyUp, "ls"}, {ui.KeyDown, "pwd"}, {ui.KeyDown, "ec"}, {ui.KeyDown, "ec"}}
	for i, s := range steps {
		before, want := changes, 0
		if input.Peek() != s.want {
			want = 1
		}
		tt.Key(0, s.key)
		if input.Peek() != s.want || changes-before != want {
			t.Fatalf("step %d: input %q, want %q, %d changes", i, input.Peek(), s.want, changes-before)
		}
	}
	// A value set from outside shows, and is no edit.
	x, y, w, h := dots(find(t, tt, "COMMAND"))
	uitest.Set(tt, input, "")
	empty, before := count(tt.Image(), x, y, w, h, pixel.Ink), changes
	uitest.Set(tt, input, "outside")
	if count(tt.Image(), x, y, w, h, pixel.Ink) == empty || changes != before {
		t.Fatal("an outside value is not drawn, or counted as an edit")
	}
}

func TestTerminalHoldsUnderInert(t *testing.T) {
	input := ui.NewSignal("")
	tt := view(t, 500, 300, func() {
		code.Terminal("Shell", []string(nil), input, code.TerminalOptions{})
	})
	click(t, tt, "COMMAND")
	tt.Type("ls")
	tt.Key(0, ui.KeyEnter)
	uitest.Set(tt, tt.Inert, true)
	tt.Key(0, ui.KeyUp)
	if input.Peek() != "" {
		t.Fatalf("an inert terminal recalled %q", input.Peek())
	}
}
