package layout_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestSplitDragKeysClamp(t *testing.T) {
	at, off, changes := ui.NewSignal(100), ui.NewSignal(false), 0
	w := uitest.Open(t, 400, 100, uitest.Options{}, column(func() {
		layout.Split(at, layout.SplitOptions{Label: "Divide"}, none, none).Style(size(400, 100)).Disabled(off).OnChange(func() { changes++ })
	}))
	dragBy(w, "Divider", 20, 0)
	if at.Peek() != 110 || changes != 1 {
		t.Fatalf("drag of 10 dots left size %d, %d changes", at.Peek(), changes)
	}
	// Half a dot is no change yet.
	dragBy(w, "Divider", 1, 0)
	dragBy(w, "Divider", -1, 0)
	if at.Peek() != 110 || changes != 1 {
		t.Fatalf("drags of half a dot left size %d, %d changes", at.Peek(), changes)
	}
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyLeft)
	if at.Peek() != 114 || changes != 4 {
		t.Fatalf("keys left size %d, want 114, and %d changes", at.Peek(), changes)
	}
	uitest.Set(w, at, 1000)
	if at.Peek() != 200-6-24 {
		t.Fatalf("size clamped to %d, want %d", at.Peek(), 200-6-24)
	}
	w.Key(0, ui.KeyRight)
	uitest.Set(w, at, 3)
	if at.Peek() != 24 {
		t.Fatalf("size clamped to %d, want the minimum 24", at.Peek())
	}
	w.Key(0, ui.KeyLeft)
	if changes != 4 {
		t.Errorf("the app's sizes or keys at a limit made %d changes of 4", changes)
	}
	uitest.Set(w, off, true)
	dragBy(w, "Divider", 40, 0)
	if at.Peek() != 24 {
		t.Fatalf("a disabled grip moved to %d", at.Peek())
	}
}

func TestSplitStepsWholeDotsAtAnyScale(t *testing.T) {
	at := ui.NewSignal(40)
	w := uitest.Open(t, 800, 100, uitest.Options{}, func() {
		pixel.Scope(pixel.Settings{Dot: 4}, func() {
			layout.Split(at, layout.SplitOptions{}, none, none).Style(size(800, 100))
		})
	})
	w.Frame()
	for _, c := range []struct {
		key  ui.Key
		want int
	}{{ui.KeyRight, 44}, {ui.KeyRight, 48}, {ui.KeyLeft, 44}} {
		if w.Key(0, ui.KeyTab); !w.Focused("Divider") {
			t.Fatal("Tab did not reach the grip")
		}
		if w.Key(0, c.key); at.Peek() != c.want {
			t.Errorf("an arrow left size %d, want %d", at.Peek(), c.want)
		}
	}
	// 10 DIPs are 2.5 of these dots.
	if dragBy(w, "Divider", 10, 0); at.Peek() != 46 {
		t.Errorf("a drag of 10 DIPs left size %d, want 46", at.Peek())
	}
}

// TestSplitDragOutlivesAKey holds the grip to the pointer throughout.
func TestSplitDragOutlivesAKey(t *testing.T) {
	at := ui.NewSignal(100)
	w := uitest.Open(t, 400, 100, uitest.Options{}, column(func() {
		layout.Split(at, layout.SplitOptions{}, none, none).Style(size(400, 60))
	}))
	w.Frame()
	w.Press(ui.Point{X: 206, Y: 30}, 0)
	w.MoveTo(ui.Point{X: 226, Y: 30})
	w.Key(0, ui.KeyA)
	w.MoveTo(ui.Point{X: 266, Y: 30})
	if at.Peek() != 130 {
		t.Errorf("a key in mid-drag left size %d, want 130", at.Peek())
	}
	w.Release(ui.Point{X: 266, Y: 30})
	if w.Key(0, ui.KeyRight); at.Peek() != 134 {
		t.Errorf("after the drag, an arrow left size %d, want 134", at.Peek())
	}
}

func TestSplitTooShortForBothMinimums(t *testing.T) {
	for _, c := range []struct {
		vertical   bool
		dot        int
		wide, high float32
		from, to   float32
	}{
		{true, 4, 500, 200, 120, 200},
		{false, 2, 102, 60, 60, 102},
		// The odd DIP is the second pane's here too.
		{false, 2, 101, 60, 60, 101},
	} {
		at := ui.NewSignal(40)
		w := uitest.Open(t, 600, 300, uitest.Options{}, column(func() {
			pixel.Scope(pixel.Settings{Dot: c.dot}, func() {
				layout.Split(at, layout.SplitOptions{Vertical: c.vertical}, none, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("SECOND")
				}).Style(size(c.wide, c.high))
			})
		}))
		w.Frame()
		r := w.Find("SECOND")
		from, to := r.X, r.X+r.W
		if c.vertical {
			from, to = r.Y, r.Y+r.H
		}
		if at.Peek() != 24 || from != c.from || to != c.to {
			t.Errorf("in %v DIPs, size %d and the second pane from %v to %v, want 24, %v and %v", c.to, at.Peek(), from, to, c.from, c.to)
		}
	}
}

func TestVerticalSplit(t *testing.T) {
	at, changes := ui.NewSignal(40), 0
	w := uitest.Open(t, 200, 300, uitest.Options{}, column(func() {
		layout.Split(at, layout.SplitOptions{Vertical: true, Min: 30}, text("TOP"), text("BOTTOM")).Style(size(200, 300)).OnChange(func() { changes++ })
	}))
	if !w.Shows("RESIZE") {
		t.Errorf("a split without a label has no name: %q", w.Texts())
	}
	dragBy(w, "Divider", 0, 16)
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyUp)
	w.Key(0, ui.KeyUp)
	if at.Peek() != 44 || changes != 4 {
		t.Fatalf("size %d after %d changes, want 44 after 4", at.Peek(), changes)
	}
	if _, y, _, _ := w.Box("BOTTOM"); y != 44+6 {
		t.Errorf("the second pane starts at %d", y)
	}
	dragBy(w, "Divider", 0, -80)
	if at.Peek() != 30 {
		t.Errorf("dragged under Min to %d", at.Peek())
	}
}

func TestSplitRelaysOutWhenItsRoomChanges(t *testing.T) {
	at := ui.NewSignal(1000)
	w := uitest.Open(t, 400, 100, uitest.Options{}, func() {
		layout.Split(at, layout.SplitOptions{}, none, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("SECOND")
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
	w.Frame()
	if second := w.Find("SECOND"); at.Peek() != 200-6-24 || second.W != 48 {
		t.Fatalf("first frames left size %d and the second pane %v", at.Peek(), second)
	}
	w.Resize(240, 100)
	w.Frame()
	if second := w.Find("SECOND"); at.Peek() != 120-6-24 || second.W != 48 {
		t.Fatalf("after shrinking, size %d and the second pane %v", at.Peek(), second)
	}
	// An odd DIP leaves the grip on whole dots.
	w.Resize(241, 100)
	w.Frame()
	if second := w.Find("SECOND"); second.X != 2*(90+6) {
		t.Fatalf("in 241 DIPs the second pane is %v", second)
	}
}

// TestSplitOpensOnWholeDots reads the frame before any size is known.
func TestSplitOpensOnWholeDots(t *testing.T) {
	w := uitest.Open(t, 241, 100, uitest.Options{}, func() {
		layout.Split(ui.NewSignal(1000), layout.SplitOptions{}, none, text("SECOND")).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
	if second := w.Find("SECOND"); second.X != 2*(90+6) {
		t.Errorf("the first frame has the second pane at %v", second)
	}
}

func TestSplitGripLooks(t *testing.T) {
	at, off := ui.NewSignal(60), ui.NewSignal(false)
	w := uitest.Open(t, 400, 100, uitest.Options{}, column(func() {
		layout.Split(at, layout.SplitOptions{}, none, func() {
			ui.Box().Focusable().FocusRing(false).Style(size(60, 20)).Label("Inside")
		}).Style(size(400, 100)).Disabled(off)
	}))
	w.Frame()
	bar := func(x int, slot pixel.Slot) int { return w.Dots().Count(x, 0, 6, 50, slot) }
	if bar(60, pixel.Face) < 250 {
		t.Fatal("no grip at 60 dots")
	}
	w.MoveTo(ui.Point{X: 126, Y: 80})
	if bar(60, pixel.Lit) < 250 {
		t.Error("the grip does not light up under the pointer")
	}
	w.MoveTo(ui.Point{X: 300, Y: 80})
	if bar(60, pixel.Lit) > 3 {
		t.Error("the grip stays lit without the pointer")
	}
	w.Press(ui.Point{X: 126, Y: 80}, 0)
	w.MoveTo(ui.Point{X: 146, Y: 80})
	if bar(70, pixel.Lit) < 250 {
		t.Error("the grip does not stay lit as it is dragged")
	}
	w.Release(ui.Point{X: 146, Y: 80})
	w.MoveTo(ui.Point{X: 300, Y: 80})
	uitest.Set(w, at, 100)
	if bar(100, pixel.Face) < 250 || bar(60, pixel.Face) != 0 {
		t.Error("the grip did not follow the app's size")
	}
	if bar(100, pixel.Lit) != 3 || bar(100, pixel.Shade) != 3 {
		t.Fatal("the grip has no bumps")
	}
	uitest.Set(w, off, true)
	if bar(100, pixel.Lit) != 0 || bar(100, pixel.Shade) != 0 {
		t.Error("a disabled grip is not dithered")
	}
}

func TestSplitMarksItsOwnFocusAlone(t *testing.T) {
	// A filled pane hides a hand painted under it.
	filled := func() {
		k := pixel.K()
		el := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			g := k.Canvas(p, r)
			g.Rect(0, 0, g.W, g.H, pixel.Info)
		})
		k.Follow(el, nil)
	}
	w := uitest.Open(t, 400, 100, uitest.Options{}, column(func() {
		layout.Split(ui.NewSignal(60), layout.SplitOptions{}, filled, func() {
			ui.Box().Focusable().FocusRing(false).Style(size(60, 20)).Label("Inside")
		}).Style(size(400, 100))
	}))
	// The hand lies over the first pane.
	hand := func() bool { return w.Dots().Count(46, 20, 10, 10, pixel.Edge) > 0 }
	if hand() {
		t.Fatal("a resting grip is marked")
	}
	w.Key(0, ui.KeyTab)
	if !w.Focused("Divider") || !hand() {
		t.Error("the keyboard focus on the grip is not marked")
	}
	// A dotted ring, two dots around the grip.
	if n := w.Dots().Count(50, 0, 26, 50, pixel.Accent); n != 50 {
		t.Errorf("%d Accent dots mark the grip, want the 50 of the dotted ring", n)
	}
	w.Key(0, ui.KeyTab)
	if !w.Focused("Inside") || hand() {
		t.Error("the focus in a pane marks the grip")
	}
	w.ClickAt(ui.Point{X: 126, Y: 80})
	if !w.Focused("Divider") || hand() {
		t.Error("a press marks the grip as the keyboard does")
	}
	w.Key(0, ui.KeyTab)
	if w.Key(ui.Shift, ui.KeyTab); !w.Focused("Divider") || !hand() {
		t.Error("after a press, the keyboard focus is not marked")
	}
}

func TestResizableGripKeysClamp(t *testing.T) {
	wide, high, off, changes := ui.NewSignal(100), ui.NewSignal(60), ui.NewSignal(false), 0
	w := uitest.Open(t, 600, 400, uitest.Options{}, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			layout.Resizable(wide, high, layout.ResizableOptions{MaxW: 150}, none).Label("box").Disabled(off).OnChange(func() { changes++ })
		})
	})
	shown := func(ww, hh int) {
		t.Helper()
		if _, _, x, y := w.Box("box"); wide.Peek() != ww || high.Peek() != hh || x != ww || y != hh {
			t.Fatalf("%d×%d shows as %d×%d, want %d×%d", wide.Peek(), high.Peek(), x, y, ww, hh)
		}
	}
	dragBy(w, "RESIZE", 20, 10)
	if shown(110, 65); changes != 1 {
		t.Fatalf("one drag made %d changes", changes)
	}
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyDown)
	if shown(114, 69); changes != 3 {
		t.Fatalf("a drag and two keys made %d changes", changes)
	}
	// An arrow with a modifier is not the grip's.
	w.Key(ui.Shift, ui.KeyRight)
	w.Key(ui.Ctrl, ui.KeyDown)
	if shown(114, 69); changes != 3 {
		t.Fatalf("arrows with modifiers made %d changes", changes-3)
	}
	wide.Set(1000)
	uitest.Set(w, high, 1)
	shown(150, 24)
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyUp)
	if shown(150, 24); changes != 3 {
		t.Fatalf("the app's sizes or keys at a limit made %d changes of 3", changes)
	}
	w.Dots().Keep()
	uitest.Set(w, off, true)
	dragBy(w, "RESIZE", -40, 0)
	shown(150, 24)
}

// TestTightRowsHoldV083Sizes has too little room for the texts.
func TestTightRowsHoldV083Sizes(t *testing.T) {
	at := func(w *uitest.Window, room float32, want map[string]ui.Rect) {
		t.Helper()
		for label, r := range want {
			if got := w.Find(label); got != r {
				t.Errorf("in %v DIPs, %q is %v, want %v", room, label, got, r)
			}
		}
	}
	for _, c := range []struct{ room, line, code float32 }{{100, 40, 194}, {200, 40, 194}, {300, 66, 220}, {600, 366, 520}} {
		w := uitest.Open(t, 700, 200, uitest.Options{}, column(func() {
			ui.Box().Style(s.Width(c.room)).Children(func() {
				layout.StatusBar([]layout.Segment{{ID: "state", Text: "Ready to go"}, {ID: "place", Text: "Ln 1, Col 1"}, {ID: "code", Text: "UTF-8"}}, layout.StatusBarOptions{}).Label("bar")
			})
		}))
		at(w, c.room, map[string]ui.Rect{
			"bar": {W: c.room, H: 38}, "Ready to go": {X: 12, Y: 4, W: 132, H: 32},
			"Ln 1, Col 1": {X: c.line, Y: 4, W: 126, H: 32}, "UTF-8": {X: c.code, Y: 4, W: 68, H: 32},
		})
		// Whole dividers: the clipped first text ends before them.
		for _, x := range []float32{c.line, c.code} {
			n := int(x)/2 - 8
			if d := w.Dots(); d.At(n, 7) != pixel.Shade || d.At(n+1, 7) != pixel.Lit {
				t.Errorf("in %v DIPs, no divider at dot %d", c.room, n)
			}
		}
	}
	w := uitest.Open(t, 700, 200, uitest.Options{}, column(func() {
		ui.Row().Style(size(200, 120)).Children(func() {
			layout.Panel(layout.PanelOptions{}, text("PANEL ONE")).Label("panel")
			layout.Window(layout.WindowOptions{}, text("HP 32/40")).Label("window")
			layout.Window(layout.WindowOptions{Title: pixel.Fixed("ITEMS")}, text("Potion x3"))
			ui.Box().Style(size(30, 20), s.NoShrink(true)).Label("rest")
		})
	}))
	at(w, 200, map[string]ui.Rect{
		"panel": {X: 0, Y: 32, W: 150, H: 56}, "PANEL ONE": {X: 12, Y: 44, W: 126, H: 32},
		"window": {X: 150, Y: 26, W: 136, H: 68}, "HP 32/40": {X: 168, Y: 44, W: 100, H: 32},
		"ITEMS": {X: 286, Y: 9, W: 140, H: 102}, "Potion x3": {X: 304, Y: 61, W: 104, H: 32},
		"rest": {X: 426, Y: 50, W: 30, H: 20},
	})
}
