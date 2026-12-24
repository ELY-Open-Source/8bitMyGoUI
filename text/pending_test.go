package text_test

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// waits lands v late; build then looks as made there.
func waits[T any](t *testing.T, name string, reduce bool, v T, build func(a *ui.Async[T])) {
	t.Helper()
	open := func(now time.Time, landed bool) (*uitest.Window, *ui.AsyncSource[T]) {
		var source *ui.AsyncSource[T]
		w := uitest.Open(t, 300, 200, uitest.Options{Now: now, Reduce: reduce}, func() {
			var a *ui.Async[T]
			if a, source = ui.NewAsyncSource[T](); landed {
				source.Resolve(v)
			}
			build(a)
		})
		return w, source
	}
	blank := uitest.Open(t, 300, 200, uitest.Options{}, func() {}).Image().Pix
	live, source := open(start, false)
	first := bytes.Equal(live.Image().Pix, blank)
	// Away from a step's edge, both windows count alike.
	at(t, live, 30*step+5*time.Millisecond)
	if !first || !bytes.Equal(live.Image().Pix, blank) {
		t.Errorf("%s, reduce %v: pending, it draws", name, reduce)
	}
	source.Resolve(v)
	// Opening a window shows its first frame, too.
	want, _ := open(live.Now(), true)
	live.Frame()
	if !live.Now().Equal(want.Now()) {
		t.Fatalf("the clocks show %v and %v", live.Now(), want.Now())
	}
	drew := false
	for i := range 40 {
		drew = drew || !bytes.Equal(want.Image().Pix, blank)
		if !bytes.Equal(live.Image().Pix, want.Image().Pix) {
			t.Errorf("%s, reduce %v: %d steps after landing it looks unlike one made then", name, reduce, i)
			break
		}
		live.Advance(step)
		want.Advance(step)
	}
	if !drew {
		t.Errorf("%s, reduce %v: with its value it draws nothing", name, reduce)
	}
	if got, want := live.Texts(), want.Texts(); !slices.Equal(got, want) {
		t.Errorf("%s, reduce %v: landed, it is %q, want %q", name, reduce, got, want)
	}
	live.Dots().Keep()
}

func TestAPendingValueDrawsNothing(t *testing.T) {
	for _, reduce := range []bool{true, false} {
		for name, view := range shown {
			waits(t, name, reduce, "12", func(a *ui.Async[string]) { view(a.Get) })
		}
		long := "one two three four five six seven eight nine ten eleven twelve"
		waits(t, "long Paragraph", reduce, long, func(a *ui.Async[string]) { text.Paragraph(a, text.ParagraphOptions{}) })
		waits(t, "long Typewriter", reduce, long, func(a *ui.Async[string]) { text.Typewriter(a, text.TypewriterOptions{}) })
		waits(t, "Kbd pressed", reduce, true, func(a *ui.Async[bool]) { text.Kbd("A", text.KbdOptions{Pressed: a.Get}) })
		waits(t, "Odometer", reduce, 907, func(a *ui.Async[int]) { text.Odometer(a.Get, text.OdometerOptions{}) })
		waits(t, "Odometer digits", reduce, 7, func(a *ui.Async[int]) { text.Odometer(a.Get, text.OdometerOptions{Digits: 3}) })
	}
}

func TestAPendingPaletteDrawsNothing(t *testing.T) {
	scoped := func(name string, view func()) {
		waits(t, name+" palette", true, pixel.SpringDay, func(a *ui.Async[*pixel.Palette]) {
			pixel.Scope(pixel.Settings{Palette: a.Get}, view)
		})
	}
	for name, view := range shown {
		scoped(name, func() { view(pixel.Fixed("12")) })
	}
	scoped("Odometer", func() { text.Odometer(pixel.Fixed(7), text.OdometerOptions{}) })
}

func TestAPendingControlShowsNoFocus(t *testing.T) {
	for _, name := range []string{"Link", "Typewriter"} {
		w := open(t, 200, 100, func() {
			a, _ := ui.NewAsyncSource[string]()
			shown[name](a.Get)
		})
		before := bytes.Clone(w.Image().Pix)
		w.Key(0, ui.KeyTab)
		if w.Frame(); !bytes.Equal(before, w.Image().Pix) {
			t.Errorf("%s: pending, it shows the focus", name)
		}
	}
}

func TestAPendingTypewriterIsNotDone(t *testing.T) {
	var source *ui.AsyncSource[string]
	done := 0
	w := open(t, 200, 100, func() {
		var a *ui.Async[string]
		a, source = ui.NewAsyncSource[string]()
		text.Typewriter(a, text.TypewriterOptions{OnDone: func() { done++ }})
	})
	w.ClickAt(ui.Point{X: 10, Y: 10})
	w.Key(0, ui.KeyEnter)
	if done != 0 || w.Timers() != 0 {
		t.Fatalf("pending, done fired %d times beside %d timers", done, w.Timers())
	}
	source.Resolve("ABCDE")
	w.Frame()
	if done != 0 {
		t.Fatal("landed, the text was done at once")
	}
	if w.Advance(time.Second); done != 1 {
		t.Fatalf("done fired %d times, want 1", done)
	}
}
