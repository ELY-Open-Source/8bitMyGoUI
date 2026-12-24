package data_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// turnOff disables the list, or veils the window.
func (p *party) turnOff(veil, off bool) {
	if veil {
		uitest.Set(p.Window, p.Inert, off)
		return
	}
	uitest.Set(p.Window, p.off, off)
}

func TestOffListTakesNoInput(t *testing.T) {
	for _, veil := range []bool{false, true} {
		p := openParty(t, many(), 1, uitest.Options{})
		p.turnOff(veil, true)
		p.ClickAt(p.row("row 3"))
		p.ClickCount(p.row("row 3"), 2)
		p.Key(0, ui.KeyTab)
		p.Key(0, ui.KeyDown)
		p.Key(0, ui.KeyEnter)
		before := p.Find("row 3")
		p.MoveTo(p.row("row 3"))
		p.Scroll(p.row("row 3"), 0, 80)
		if p.chosen.Peek() != 1 || p.changes != 0 || len(p.sent) != 0 || p.Find("row 3") != before {
			t.Errorf("veil %v: chose %d in %d changes, sent %q, row 3 at %v from %v", veil, p.chosen.Peek(), p.changes, p.sent, p.Find("row 3"), before)
		}
		if a, ok := p.AccessNamed("Party"); !ok || !a.Disabled {
			t.Errorf("veil %v: the list reads as %+v", veil, a)
		}
		p.turnOff(veil, false)
		if p.ClickAt(p.row("row 3")); p.chosen.Peek() != 3 || p.changes != 1 {
			t.Errorf("veil %v gone: a click chose %d in %d changes", veil, p.chosen.Peek(), p.changes)
		}
	}
}

func TestDisabledDithersAndAVeilDoesNot(t *testing.T) {
	p := openParty(t, heroes(), 10, uitest.Options{})
	dither := func() int { return p.Dots().Count(100, 100, 40, 10, pixel.Face) }
	if n := dither(); n != 0 {
		t.Fatalf("%d Face dots at rest", n)
	}
	p.turnOff(true, true)
	if n := dither(); n != 0 {
		t.Fatalf("%d Face dots under a veil", n)
	}
	p.Dots().Keep()
	p.turnOff(true, false)
	p.turnOff(false, true)
	if n := dither(); n != 200 {
		t.Fatalf("%d of 400 dots dithered while disabled, want 200", n)
	}
	p.Dots().Keep()
}

func TestFocusShowsAndComesBack(t *testing.T) {
	for _, veil := range []bool{false, true} {
		p := openParty(t, heroes(), 10, uitest.Options{})
		var x, y int
		// The bottom ring lies two dots under the frame.
		ring := func() int { return p.Dots().Count(x, y, 40, 1, pixel.Accent) }
		_, _, _, high := p.Box("Party")
		x, y = 10, high+1
		if p.Key(0, ui.KeyTab); !p.Focused("Party") || ring() != 20 {
			t.Fatalf("after Tab: focused %v, %d ring dots", p.Focused("Party"), ring())
		}
		if p.turnOff(veil, true); p.Focused("Party") || ring() != 0 {
			t.Fatalf("veil %v: focused %v, %d ring dots", veil, p.Focused("Party"), ring())
		}
		p.turnOff(veil, false)
		p.Frame()
		if !p.Focused("Party") {
			t.Fatalf("veil %v gone: the focus did not come back", veil)
		}
	}
}

func TestOnlyTheFocusAsksForFrames(t *testing.T) {
	p := openParty(t, heroes(), 10, uitest.Options{})
	quiet := func(when string) {
		t.Helper()
		p.Advance(time.Second)
		if d, ok := p.NextTimer(); ok || p.FrameRequested() {
			t.Fatalf("%s: a frame is due in %v, asked now %v", when, d, p.FrameRequested())
		}
	}
	quiet("at rest")
	p.Key(0, ui.KeyTab)
	if d, ok := p.NextTimer(); !ok || d > 250*time.Millisecond {
		t.Fatalf("the hand's next step is due %v in %v", ok, d)
	}
	uitest.Set(p.Window, p.off, true)
	quiet("disabled")
	uitest.Set(p.Window, p.off, false)
	p.ClickAt(p.row("Cyra"))
	quiet("focused by a click")
}

func TestListFollowsThePalette(t *testing.T) {
	p := openParty(t, heroes(), 30, uitest.Options{})
	for _, pal := range pixel.Palettes {
		uitest.Set(p.Window, p.Palette, pal)
		d := p.Dots()
		if !p.face("Cyra") || p.face("Aria") || d.At(190, 100) != pixel.Well || d.At(0, 60) != pixel.Edge {
			t.Errorf("%s: the list is drawn wrong", pal.Name)
		}
		d.Keep()
	}
}

// Bare rows and no rows: nothing inside repaints the list.
func TestListFollowsAScopesPalette(t *testing.T) {
	bare := func(hero) { ui.Box().Style(s.Size(10, 10)) }
	for _, c := range []struct {
		name  string
		items []hero
		x, y  int
		slot  pixel.Slot
	}{{"the chosen row", heroes(), 380, 8, pixel.Face}, {"the empty well", nil, 380, 8, pixel.Well}, {"the empty frame", nil, 200, 0, pixel.Edge}} {
		pal := ui.NewSignal(pixel.SpringDay)
		w := uitest.Open(t, 400, 300, uitest.Options{Palette: pixel.WinterNight}, func() {
			pixel.Scope(pixel.Settings{Palette: pal.Get}, func() {
				data.List("Party", c.items, heroID, ui.NewSignal(10), data.ListOptions[hero]{}, heroName, bare)
			})
		})
		uitest.Set(w, pal, pixel.SummerNight)
		got, want := w.Image().RGBAAt(c.x, c.y), pixel.SummerNight.C(c.slot)
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("%s is %v, want %v", c.name, got, want)
		}
	}
}

func TestTheFrameCoversScrolledRows(t *testing.T) {
	p := openParty(t, many(), 1, uitest.Options{})
	at := p.row("row 3")
	p.MoveTo(at)
	// The chosen row's Face now crosses the frame's top.
	p.Scroll(at, 0, 40)
	d := p.Dots()
	if n := d.Count(4, 0, 190, 1, pixel.Edge); n != 190 {
		t.Errorf("%d of 190 dots of the outline show", n)
	}
	if n := d.Count(4, 1, 190, 1, pixel.Shade); n != 190 {
		t.Errorf("%d of 190 dots of the bevel show", n)
	}
	if got := d.At(100, 4); got != pixel.Face {
		t.Errorf("the chosen row is %v under the frame", got)
	}
}

func TestListKeepsWholeDotsScrolledByHalfADot(t *testing.T) {
	p := openParty(t, many(), 1, uitest.Options{})
	at := p.row("row 3")
	p.MoveTo(at)
	p.Scroll(at, 0, 1)
	// The pointer stays on a row, hovering it.
	p.Dots().Keep()
}

func TestAShortColumnLeavesTheListItsHeight(t *testing.T) {
	w := uitest.Open(t, 400, 300, uitest.Options{}, func() {
		ui.Column().Style(s.Width(200), s.Height(61)).Children(func() {
			data.List("Party", many(), heroID, ui.NewSignal(1), data.ListOptions[hero]{}, heroName, heroRow)
		})
	})
	if _, _, _, high := w.Box("Party"); high != 124 {
		t.Errorf("the list is %d dots high, want 124", high)
	}
	w.Dots().Keep()
}

func TestTheFrameChoosesNoRowBehindIt(t *testing.T) {
	chosen, changes, sent := ui.NewSignal(-1), 0, 0
	w := uitest.Open(t, 400, 300, uitest.Options{}, func() {
		ui.Column().Style(s.Padding(24)).Children(func() {
			data.List("Party", many(), heroID, chosen, data.ListOptions[hero]{OnSubmit: func(hero) { sent++ }}, heroName, heroRow).
				OnChange(func() { changes++ })
		})
	})
	at := w.Find("row 3").Center()
	w.MoveTo(at)
	w.Scroll(at, 0, 40)
	box := w.Find("Party")
	top, bottom := box.Y+4, box.Y+box.H-4
	for _, y := range []float32{top - 0.5, bottom + 0.5} {
		w.ClickCount(ui.Point{X: 100, Y: y}, 2)
		if chosen.Peek() != -1 || changes != 0 || sent != 0 {
			t.Errorf("a double click on the frame at %v chose %d, sent %d", y, chosen.Peek(), sent)
		}
	}
	for i, y := range []float32{top + 0.5, bottom - 0.5} {
		if w.ClickAt(ui.Point{X: 100, Y: y}); changes != i+1 {
			t.Errorf("a click inside the frame at %v chose %d in %d changes", y, chosen.Peek(), changes)
		}
	}
}

func TestListPanicsNameItAndItsLabel(t *testing.T) {
	name, row, chosen := func(int) string { return "" }, func(int) {}, ui.NewSignal(0)
	key, items, o := func(i int) int { return i }, []int{1}, data.ListOptions[int]{}
	for want, view := range map[string]func(){
		`data: List "" requires non-nil label`:       func() { data.List((func() string)(nil), items, key, chosen, o, name, row) },
		`data: List "Party" requires non-nil items`:  func() { data.List("Party", (*ui.Signal[[]int])(nil), key, chosen, o, name, row) },
		`data: List "Party" requires non-nil key`:    func() { data.List("Party", items, (func(int) int)(nil), chosen, o, name, row) },
		`data: List "Party" requires non-nil name`:   func() { data.List("Party", items, key, chosen, o, nil, row) },
		`data: List "Party" requires non-nil chosen`: func() { data.List("Party", items, key, nil, o, name, row) },
		`data: List "Party" requires non-nil row`:    func() { data.List("Party", items, key, chosen, o, name, nil) },
		`pixel: List Height -1 is negative`:          func() { data.List("Party", items, key, chosen, data.ListOptions[int]{Height: -1}, name, row) },
	} {
		uitest.MustPanic(t, want, func() { uitest.Open(t, 100, 100, uitest.Options{}, view) })
	}
}

func TestTwinKeysPanic(t *testing.T) {
	twins := append(heroes(), hero{20, "Bram"})
	const want = "pixel: List duplicate key 20 (keys must be unique)"
	uitest.MustPanic(t, want, func() { openParty(t, twins, 10, uitest.Options{}) })
	p := openParty(t, heroes(), 10, uitest.Options{})
	uitest.MustPanic(t, want, func() { uitest.Set(p.Window, p.items, twins) })
}

// openKeys shows a list whose items are their own keys.
func openKeys[K comparable](t *testing.T, items *ui.Signal[[]K], chosen *ui.Signal[K]) *uitest.Window {
	name := func(k K) string { return fmt.Sprint(k) }
	return uitest.Open(t, 200, 200, uitest.Options{}, func() {
		data.List("Party", items, func(k K) K { return k }, chosen, data.ListOptions[K]{}, name, func(k K) { pixel.Text(name(k), pixel.TextOptions{}) })
	})
}

func TestKeysGoCannotComparePanic(t *testing.T) {
	type spot struct{ at any }
	refuses[any](t, 1, []int{1})
	refuses(t, spot{1}, spot{[]int{1}})
}

// refuses gives bad at first, later and during an Enter.
func refuses[K comparable](t *testing.T, good, bad K) {
	t.Helper()
	want := fmt.Sprintf("pixel: List invalid key %v (key must equal itself)", bad)
	one := func(k K) *ui.Signal[[]K] { return ui.NewSignalFunc([]K{k}, nil) }
	uitest.MustPanic(t, want, func() { openKeys(t, one(bad), ui.NewSignal(good)) })
	items := one(good)
	w := openKeys(t, items, ui.NewSignal(good))
	uitest.MustPanic(t, want, func() { uitest.Set(w, items, []K{bad}) })
	items = one(good)
	w = uitest.Open(t, 200, 200, uitest.Options{}, func() {
		data.List("Party", items, func(k K) K { return k }, ui.NewSignal(good), data.ListOptions[K]{}, func(K) string { return "row" }, func(K) {}).
			OnKey(func(ui.KeyEvent) bool { items.Set([]K{bad}); return false })
	})
	w.Key(0, ui.KeyTab)
	uitest.MustPanic(t, want, func() { w.Key(0, ui.KeyEnter) })
}

func TestAChoiceGoCannotCompareIsGosPanic(t *testing.T) {
	goPanics := func(when string, fn func()) {
		t.Helper()
		defer func() {
			t.Helper()
			if r, ok := recover().(runtime.Error); !ok {
				t.Errorf("%s: panic %v, want Go's own", when, r)
			}
		}()
		fn()
	}
	items := func() *ui.Signal[[]any] { return ui.NewSignalFunc([]any{1}, nil) }
	goPanics("at the start", func() { openKeys(t, items(), ui.NewSignal[any]([]int{1})) })
	chosen := ui.NewSignal[any](1)
	w := openKeys(t, items(), chosen)
	goPanics("set later", func() { uitest.Set(w, chosen, any([]int{1})) })
}

func TestListLogsItsLabelNotTheKey(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	p := openParty(t, heroes(), 10, uitest.Options{})
	buf.Reset()
	p.ClickAt(p.row("Cyra"))
	out := buf.String()
	if strings.Count(out, `msg="8bit: list chose" label=Party`) != 1 || strings.Contains(out, fmt.Sprint(p.chosen.Peek())+"\n") {
		t.Fatalf("logged %q", out)
	}
}
