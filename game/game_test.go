package game_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newClock() *clock { return &clock{time.Date(2026, 10, 12, 9, 0, 0, 0, time.UTC)} }

// world is the settings a test view runs under.
type world struct {
	clk               *clock
	reduce, zh, inert bool
}

// gen moves each Frame, so test variables are reread.
var gen = ui.NewSignal(0)

// val follows a plain variable a test changes.
func val[T any](p *T) func() T {
	return func() T {
		gen.Get()
		return *p
	}
}

func fix[T any](v T) func() T { return pixel.Fixed(v) }

// window is a uitest window driven by a world's clock.
type window struct {
	*uitest.Window
	wd   *world
	seen time.Time
}

// view builds on a world's clock, two pixels a dot.
func view(t testing.TB, w, h int, wd *world, build func()) *window {
	t.Helper()
	o := uitest.Options{Reduce: wd.reduce, Inert: wd.inert, Now: wd.clk.t}
	if wd.zh {
		o.Locale = pixel.Zh
	}
	return &window{uitest.Open(t, float32(w), float32(h), o, build), wd, wd.clk.t}
}

func (w *window) Frame() {
	w.Inert.Set(w.wd.inert)
	gen.Set(gen.Peek() + 1)
	if d := w.wd.clk.t.Sub(w.seen); d > 0 {
		w.seen = w.wd.clk.t
		// Advance ends in a 16 ms frame.
		w.Advance(max(0, d-16*time.Millisecond))
		return
	}
	w.Window.Frame()
}

func (w *window) Click(label string) error { return w.Tester.Click(label) }

func (w *window) ClickAt(x, y float32) { w.Tester.ClickAt(ui.Point{X: x, Y: y}) }

// Scroll turns the wheel before a falling veil shows.
func (w *window) Scroll(x, y, dx, dy float32) {
	w.Inert.Set(w.wd.inert)
	w.Tester.Scroll(ui.Point{X: x, Y: y}, dx, dy)
}

// at is the slot of dot x, y.
func at(t *testing.T, img *image.RGBA, x, y int) pixel.Slot {
	t.Helper()
	c := img.RGBAAt(2*x, 2*y)
	for s, pc := range pixel.SpringDay.Colors {
		if pc.R == c.R && pc.G == c.G && pc.B == c.B {
			return pixel.Slot(s)
		}
	}
	t.Fatalf("dot %d,%d is %v, off the palette", x, y, c)
	return 0
}

// count tallies dots of s in a dot box.
func count(t *testing.T, img *image.RGBA, x, y, w, h int, s pixel.Slot) int {
	t.Helper()
	n := 0
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if at(t, img, i, j) == s {
				n++
			}
		}
	}
	return n
}

// keeps fails on off-palette colors or split dots.
func keeps(t *testing.T, img *image.RGBA) {
	t.Helper()
	b := img.Bounds()
	for y := 0; y+1 < b.Dy(); y += 2 {
		for x := 0; x+1 < b.Dx(); x += 2 {
			at(t, img, x/2, y/2)
			c := img.RGBAAt(x, y)
			if img.RGBAAt(x+1, y) != c || img.RGBAAt(x, y+1) != c || img.RGBAAt(x+1, y+1) != c {
				t.Fatalf("dot at %d,%d is split", x/2, y/2)
			}
		}
	}
}

// panics fails unless fn panics.
func panics(t *testing.T, what string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("%s did not panic", what)
		}
	}()
	fn()
}

// dots is r's top-left in dots.
func dots(r ui.Rect) (int, int) { return int(r.X) / 2, int(r.Y) / 2 }

func find(t *testing.T, tt *window, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Tester.Find(label)
	if !ok {
		t.Fatalf("no %q in %q", label, tt.Texts())
	}
	return r
}

func (w *window) Move(x, y float32) { w.Tester.MoveTo(ui.Point{X: x, Y: y}) }

// repaint samples now, between ticks of the frame grid.
func (w *window) repaint() {
	was := w.Palette.Peek()
	w.Palette.Set(pixel.Find(pixel.Summer, true))
	w.Palette.Set(was)
	w.Window.Frame()
}
