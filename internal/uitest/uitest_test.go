package uitest_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// probe is a test that records its failures instead.
type probe struct {
	testing.TB
	failed []string
	after  []func()
}

type stopped struct{}

func (p *probe) Helper()                   {}
func (p *probe) Cleanup(fn func())         { p.after = append(p.after, fn) }
func (p *probe) Errorf(f string, a ...any) { p.failed = append(p.failed, fmt.Sprintf(f, a...)) }
func (p *probe) Fatalf(f string, a ...any) { p.Errorf(f, a...); panic(stopped{}) }

// run is what fn's test failed with, its cleanups done.
func run(t *testing.T, fn func(t testing.TB)) []string {
	p := &probe{TB: t}
	func() {
		defer func() {
			if r := recover(); r != nil && r != any(stopped{}) {
				panic(r)
			}
		}()
		fn(p)
	}()
	for _, fn := range p.after {
		fn()
	}
	return p.failed
}

func box(slot pixel.Slot) {
	k := pixel.K()
	el := ui.Box().Label("box").Style(style.Size(k.D(4), style.Length(k.D(4))))
	el.Draw(func(p *ui.Painter, r ui.Rect) { k.Canvas(p, r).Rect(0, 0, 4, 4, slot) })
	k.Follow(el, nil)
}

type model struct{ Name, Note string }

func TestEachReportFailsItsTest(t *testing.T) {
	n := ui.NewSignal(0)
	st := ui.NewStore(&model{Name: "a"})
	cases := map[string]func(t testing.TB){
		"Untracked":     func(t testing.TB) { uitest.Open(t, 20, 20, uitest.Options{}, func() { n.Get() }) },
		"OwnedWrites":   func(t testing.TB) { uitest.Open(t, 20, 20, uitest.Options{}, func() { n.Set(n.Peek() + 1) }) },
		"StaticEffects": func(t testing.TB) { uitest.Open(t, 20, 20, uitest.Options{}, func() { ui.Effect(func() {}) }) },
		"StoreWrites": func(t testing.TB) {
			uitest.Open(t, 20, 20, uitest.Options{}, func() {
				ui.Box().Label(st.Select(func(m **model) string { return (*m).Name }))
			})
			st.Peek().Name = "stray"
			st.Update(func(m **model) { (*m).Note = "x" })
		},
	}
	for name, fn := range cases {
		got := run(t, fn)
		if len(got) == 0 || !strings.HasPrefix(got[0], name+": ") || !strings.Contains(got[0], "uitest_test.go") {
			t.Errorf("%s: failures %q", name, got)
		}
	}
	if got := run(t, func(t testing.TB) { uitest.Open(t, 20, 20, uitest.Options{}, func() { box(pixel.Ink) }) }); got != nil {
		t.Errorf("a clean view failed with %q", got)
	}
}

func TestDotsAndLabelsFailWhenWrong(t *testing.T) {
	open := func(t testing.TB) *uitest.Window {
		return uitest.Open(t, 20, 20, uitest.Options{}, func() {
			box(pixel.Accent)
			ui.Box().Label("off").Style(style.Size(4, 4)).Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(r, style.Hex("#123456"), 0) })
			ui.Box().Label("split").Style(style.Size(3, 4)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, pixel.SpringDay.C(pixel.Ink), 0)
			})
		})
	}
	w := open(t)
	if x, y, wide, high := w.Box("box"); x != 0 || y != 0 || wide != 4 || high != 4 {
		t.Fatalf("box at %d,%d of %d×%d", x, y, wide, high)
	}
	if d := w.Dots(); d.At(1, 1) != pixel.Accent || d.Count(0, 0, 6, 4, pixel.Accent) != 16 {
		t.Fatal("dots read wrong")
	}
	if !w.Shows("box") || w.Shows("none") {
		t.Fatal("Shows is wrong")
	}
	for want, fn := range map[string]func(w *uitest.Window){
		"off the palette": func(w *uitest.Window) { w.Dots().At(0, 4) },
		"not one color":   func(w *uitest.Window) { w.Dots().At(1, 6) },
		"dot 0,4 is":      func(w *uitest.Window) { w.Dots().Keep() },
		`no "none"`:       func(w *uitest.Window) { w.Find("none") },
		`"gone"`:          func(w *uitest.Window) { w.Click("gone") },
	} {
		if got := run(t, func(t testing.TB) { fn(open(t)) }); len(got) != 1 || !strings.Contains(got[0], want) {
			t.Errorf("want %q, failures %q", want, got)
		}
	}
	for name, fn := range map[string]func(){"no panic": func() {}, "another panic": func() { panic("other") }, "a part": func() { panic("that is why") }} {
		if got := run(t, func(t testing.TB) { uitest.MustPanic(t, "why", fn) }); len(got) != 1 {
			t.Errorf("MustPanic on %s: %q", name, got)
		}
	}
	uitest.MustPanic(t, "that is why", func() { panic("that is why") })
	uitest.MustPanic(t, "an error", func() { panic(errors.New("an error")) })
}

func TestWindowSettingsChange(t *testing.T) {
	var k pixel.Kit
	w := uitest.Open(t, 20, 20, uitest.Options{Palette: pixel.WinterNight, Locale: pixel.Zh, Inert: true}, func() {
		k = pixel.K()
		box(pixel.Ink)
	})
	if k.Palette().Peek() != pixel.WinterNight || k.Locale() != pixel.Zh || !k.Inert().Peek() {
		t.Fatal("options did not reach the view")
	}
	if d := w.Now().Sub(uitest.Start); d <= 0 || d > time.Second {
		t.Fatalf("the clock is %v past Start", d)
	}
	uitest.Set(w, w.Inert, false)
	uitest.Set(w, w.Palette, pixel.SummerDay)
	if k.Inert().Peek() || w.Dots().At(0, 0) != pixel.Ink {
		t.Fatal("changed signals did not reach the view")
	}
}

func TestInertWindowTakesNoInput(t *testing.T) {
	value, clicks := ui.NewSignal(""), 0
	w := uitest.Open(t, 200, 200, uitest.Options{Inert: true}, func() {
		pixel.Editor(value, pixel.EditorOptions{Label: "field"})
		ui.ButtonBase().Label("button").Style(style.Size(40, 20)).OnClick(func() { clicks++ })
	})
	use := func() {
		for _, label := range []string{"button", "field"} {
			r := w.Find(label)
			w.ClickAt(ui.Point{X: r.X + 5, Y: r.Y + 5})
		}
		w.Type("x")
	}
	use()
	if value.Peek() != "" || clicks != 0 {
		t.Fatalf("under the veil: %q, %d clicks", value.Peek(), clicks)
	}
	uitest.Set(w, w.Inert, false)
	use()
	if value.Peek() != "x" || clicks != 1 {
		t.Fatalf("without the veil: %q, %d clicks", value.Peek(), clicks)
	}
}
