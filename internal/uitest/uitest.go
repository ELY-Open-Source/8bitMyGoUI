// Package uitest opens test windows and reads their dots.
package uitest

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Start is a window's clock unless Options.Now says otherwise.
var Start = time.Date(2026, 9, 2, 10, 30, 0, 0, time.UTC)

// Options are a window's first settings.
type Options struct {
	// Palette unset is SpringDay.
	Palette *pixel.Palette
	Locale  pixel.Locale
	// Inert puts the window, but no overlay, under a veil.
	Inert bool
	// Reduce asks for less motion, as the desktop does.
	Reduce bool
	Now    time.Time
}

// Window is a Tester at Dot 2, driven by signals.
type Window struct {
	*ui.Tester
	Palette *ui.Signal[*pixel.Palette]
	Inert   *ui.Signal[bool]
	t       testing.TB
}

// Open shows view; the test fails on any of Reports.
func Open(t testing.TB, w, h float32, o Options, view func()) *Window {
	t.Helper()
	if o.Palette == nil {
		o.Palette = pixel.SpringDay
	}
	if o.Now.IsZero() {
		o.Now = Start
	}
	win := &Window{Palette: ui.NewSignal(o.Palette), Inert: ui.NewSignal(o.Inert), t: t}
	win.Tester = ui.NewTesterWith(func() {
		pixel.Use(pixel.Settings{Palette: win.Palette.Get, Dot: 2, Locale: o.Locale, Inert: win.Inert.Get})
		ui.Current().Root().Disabled(win.Inert)
		view()
	}, w, h, ui.TesterOptions{Now: o.Now, ReduceMotion: o.Reduce})
	t.Cleanup(func() {
		for _, r := range win.Reports() {
			t.Errorf("%s", r)
		}
		win.Close()
	})
	return win
}

// Reports lists reads and writes MyGo found misplaced.
func (w *Window) Reports() []string {
	var out []string
	for _, r := range []struct {
		name string
		at   []string
	}{{"Untracked", w.Untracked()}, {"OwnedWrites", w.OwnedWrites()}, {"StaticEffects", w.StaticEffects()}, {"StoreWrites", w.StoreWrites()}} {
		for _, at := range r.at {
			out = append(out, fmt.Sprintf("%s: %s", r.name, at))
		}
	}
	return out
}

// Set changes a signal from outside and shows the frame.
func Set[T any](w *Window, s *ui.Signal[T], v T) {
	s.Set(v)
	w.Frame()
}

// Click clicks label, which must be there and reachable.
func (w *Window) Click(label string) {
	w.t.Helper()
	if err := w.Tester.Click(label); err != nil {
		w.t.Fatalf("%v in %q", err, w.Texts())
	}
}

// Find is label's box, which must be there.
func (w *Window) Find(label string) ui.Rect {
	w.t.Helper()
	r, ok := w.Tester.Find(label)
	if !ok {
		w.t.Fatalf("no %q in %q", label, w.Texts())
	}
	return r
}

// Shows reports whether label is in the window.
func (w *Window) Shows(label string) bool {
	_, ok := w.Tester.Find(label)
	return ok
}

// Box is label's box in dots.
func (w *Window) Box(label string) (x, y, wide, high int) {
	w.t.Helper()
	r := w.Find(label)
	return int(r.X / 2), int(r.Y / 2), int(r.W / 2), int(r.H / 2)
}

// Dots is the frame shown now, dot by dot.
func (w *Window) Dots() Dots { return Dots{w.t, w.Image(), w.Palette.Peek()} }

// Dots is one frame's dots as palette slots.
type Dots struct {
	t   testing.TB
	Img *image.RGBA
	pal *pixel.Palette
}

// At is the slot of a whole palette dot.
func (d Dots) At(x, y int) pixel.Slot {
	d.t.Helper()
	c := d.Img.RGBAAt(2*x, 2*y)
	for _, o := range [][2]int{{1, 0}, {0, 1}, {1, 1}} {
		if d.Img.RGBAAt(2*x+o[0], 2*y+o[1]) != c {
			d.t.Fatalf("dot %d,%d is not one color", x, y)
		}
	}
	for s, pc := range d.pal.Colors {
		if pc.R == c.R && pc.G == c.G && pc.B == c.B && c.A == 255 {
			return pixel.Slot(s)
		}
	}
	d.t.Fatalf("dot %d,%d is %v, off the palette", x, y, c)
	return 0
}

// Count is how many dots of a box hold s.
func (d Dots) Count(x, y, w, h int, s pixel.Slot) int {
	d.t.Helper()
	n := 0
	for j := range h {
		for i := range w {
			if d.At(x+i, y+j) == s {
				n++
			}
		}
	}
	return n
}

// Keep fails unless every dot is whole, on the palette.
func (d Dots) Keep() {
	d.t.Helper()
	b := d.Img.Bounds()
	d.Count(0, 0, b.Dx()/2, b.Dy()/2, pixel.Back)
}

// MustPanic fails unless fn panics with want in the message.
func MustPanic(t testing.TB, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	fn()
}
