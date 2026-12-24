package layout_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func rows(n int) func() {
	return func() {
		for range n {
			ui.Box().Style(s.Height(32), s.NoShrink(true))
		}
	}
}

func TestScrollAreaArrowsTrackThumb(t *testing.T) {
	st, off := ui.NewScrollState(), ui.NewSignal(false)
	w := uitest.Open(t, 300, 200, uitest.Options{}, column(func() {
		layout.ScrollArea(st, layout.ScrollAreaOptions{Label: "List"}, rows(40)).Style(size(200, 100)).Disabled(off)
	}))
	w.Frame()
	if st.MaxY() != 40*32-100 {
		t.Fatalf("MaxY %v", st.MaxY())
	}
	w.Click("SCROLL DOWN")
	if st.Y() != 32 {
		t.Fatalf("down arrow scrolled to %v, want 16 dots", st.Y())
	}
	w.Click("SCROLL UP")
	w.Click("SCROLL UP")
	if st.Y() != 0 {
		t.Fatalf("up arrow scrolled to %v, want 0", st.Y())
	}
	up := w.Find("SCROLL UP")
	x := up.X + up.W/2
	w.ClickAt(ui.Point{X: x, Y: 100 - up.H - 4})
	if st.Y() != 100 {
		t.Fatalf("track below the thumb paged to %v, want 100", st.Y())
	}
	// Track 60 DIPs, thumb 16: one thumb DIP scrolls MaxY/44.
	at := up.Y + up.H + 2
	w.Press(ui.Point{X: x, Y: at + 4}, 0)
	w.MoveTo(ui.Point{X: x, Y: at + 4 + 11})
	w.Release(ui.Point{X: x, Y: at + 4 + 11})
	if want := float32(100) + 11*st.MaxY()/44; st.Y() != want {
		t.Fatalf("thumb drag scrolled to %v, want %v", st.Y(), want)
	}
	w.ClickAt(ui.Point{X: x, Y: at})
	if want := 11 * st.MaxY() / 44; st.Y() != want {
		t.Fatalf("track above the thumb paged to %v, want %v", st.Y(), want)
	}
	w.Key(0, ui.KeyTab)
	if !w.Focused("List") {
		t.Fatal("Tab did not reach the scroll view")
	}
	w.Dots().Keep()
	// Keys scroll the view, not the bar.
	from := st.Y()
	if w.Key(0, ui.KeyDown); st.Y() <= from {
		t.Error("the Down key did not scroll")
	}
	uitest.Set(w, off, true)
	if w.Focused("List") {
		t.Fatal("a disabled scroll area kept the focus")
	}
	frozen := st.Y()
	w.Click("SCROLL DOWN")
	w.Scroll(ui.Point{X: 50, Y: 50}, 0, 80)
	w.Key(0, ui.KeyDown)
	w.MoveTo(ui.Point{X: 50, Y: 50})
	w.Key(0, ui.KeyPageDown)
	if st.Y() != frozen {
		t.Fatalf("a disabled scroll area moved from %v to %v", frozen, st.Y())
	}
	uitest.Set(w, off, false)
	w.Frame()
	if w.Key(0, ui.KeyPageDown); st.Y() <= frozen {
		t.Error("enabled again, the keys do not scroll")
	}
	from = st.Y()
	if w.Click("SCROLL DOWN"); st.Y() != from+32 {
		t.Errorf("enabled again, the arrow scrolled from %v to %v", from, st.Y())
	}
}

func TestScrollAreaShowsTheAppsScroll(t *testing.T) {
	st := ui.NewScrollState()
	w := uitest.Open(t, 300, 200, uitest.Options{}, column(func() {
		layout.ScrollArea(st, layout.ScrollAreaOptions{Label: "List"}, rows(40)).Style(size(200, 100))
	}))
	w.Frame()
	// Track 30 dots from 10, thumb 8, else Well.
	well := func(y int) bool { return w.Dots().At(95, y) == pixel.Well }
	if well(13) || !well(36) {
		t.Fatal("the thumb does not start at the top")
	}
	st.ScrollTo(0, st.MaxY())
	w.Frame()
	w.Frame()
	if !well(13) || well(36) {
		t.Error("the thumb did not follow the app to the end")
	}
}

func TestScrollAreaFollowsItsEndWhileThere(t *testing.T) {
	log, plain := ui.NewScrollState(), ui.NewScrollState()
	n := ui.NewSignal(10)
	grown := func() {
		pixel.For(func() []int {
			var out []int
			for i := range n.Get() {
				out = append(out, i)
			}
			return out
		}, self, func(int) { rows(1)() })
	}
	w := uitest.Open(t, 300, 300, uitest.Options{}, column(func() {
		layout.ScrollArea(log, layout.ScrollAreaOptions{Label: "Log", Follow: true}, grown).Style(size(200, 100))
		layout.ScrollArea(plain, layout.ScrollAreaOptions{Label: "Plain"}, grown).Style(size(200, 100))
	}))
	add := func() { uitest.Set(w, n, n.Peek()+1) }
	w.Frame()
	if log.MaxY() == 0 || log.Y() != log.MaxY() {
		t.Fatalf("a following view opened at %v of %v", log.Y(), log.MaxY())
	}
	add()
	if log.MaxY() != 11*32-100 || log.Y() != log.MaxY() {
		t.Fatalf("at the end, a new row left the view at %v of %v", log.Y(), log.MaxY())
	}
	// Scrolled up it stays; back at the end, it follows.
	log.ScrollTo(0, 0)
	w.Frame()
	add()
	if log.Y() != 0 {
		t.Fatalf("scrolled up, the view jumped to %v", log.Y())
	}
	log.ScrollTo(0, log.MaxY())
	w.Frame()
	add()
	if log.Y() != log.MaxY() {
		t.Fatalf("back at the end, the view stopped following at %v of %v", log.Y(), log.MaxY())
	}
	if plain.MaxY() == 0 || plain.Y() != 0 {
		t.Fatalf("a plain view followed to %v", plain.Y())
	}
}

// logged is a following view of n rows, scrolled down.
func logged(t *testing.T, st *ui.ScrollState, n *ui.Signal[int], off *ui.Signal[bool]) *uitest.Window {
	w := uitest.Open(t, 300, 200, uitest.Options{}, column(func() {
		layout.ScrollArea(st, layout.ScrollAreaOptions{Label: "Log", Follow: true}, func() {
			pixel.For(func() []int {
				var out []int
				for i := range n.Get() {
					out = append(out, i)
				}
				return out
			}, self, func(int) { rows(1)() })
		}).Style(size(200, 100)).Disabled(off)
	}))
	w.Frame()
	w.Frame()
	if st.Y() != 220 || st.MaxY() != 220 {
		t.Fatalf("the view opened at %v of %v", st.Y(), st.MaxY())
	}
	return w
}

func TestScrollAreaOffFreezesTheView(t *testing.T) {
	ran := 0
	for _, how := range []string{"disabled", "inert", "disabled with the rows"} {
		t.Run(how, func(t *testing.T) {
			ran++
			st, n, off := ui.NewScrollState(), ui.NewSignal(10), ui.NewSignal(false)
			w := logged(t, st, n, off)
			turn := func(v bool) {
				if how == "inert" {
					w.Inert.Set(v)
				} else {
					off.Set(v)
				}
			}
			settle := func() {
				for range 3 {
					w.Frame()
				}
			}
			turn(true)
			if how != "disabled with the rows" {
				settle()
			}
			n.Set(15)
			settle()
			if st.Y() != 220 || st.MaxY() != 380 {
				t.Errorf("rows moved the view that is off to %v of %v", st.Y(), st.MaxY())
			}
			// Undone before a frame shows it.
			for _, to := range []float32{0, 380} {
				st.ScrollTo(0, to)
				for range 3 {
					if w.Frame(); st.Y() != 220 {
						t.Errorf("the app scrolled the view that is off to %v", st.Y())
					}
				}
			}
			turn(false)
			settle()
			if st.Y() != 380 {
				t.Errorf("awake, the view is at %v, want its end 380", st.Y())
			}
			n.Set(16)
			settle()
			if st.Y() != st.MaxY() || st.MaxY() != 412 {
				t.Errorf("awake, the view stopped following at %v of %v", st.Y(), st.MaxY())
			}
			// Off away from its end, it wakes where it was.
			st.ScrollTo(0, 100)
			settle()
			turn(true)
			settle()
			n.Set(17)
			settle()
			turn(false)
			settle()
			if st.Y() != 100 {
				t.Errorf("scrolled up, the view woke at %v, want 100", st.Y())
			}
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

// TestScrollAreaOpensOff keeps the place, and its end for later.
func TestScrollAreaOpensOff(t *testing.T) {
	for _, inert := range []bool{true, false} {
		plain, log, off := ui.NewScrollState(), ui.NewScrollState(), ui.NewSignal(!inert)
		plain.ScrollTo(0, 100)
		w := uitest.Open(t, 300, 200, uitest.Options{Inert: inert}, column(func() {
			layout.ScrollArea(plain, layout.ScrollAreaOptions{Label: "List"}, rows(40)).Style(size(200, 100)).Disabled(off)
			layout.ScrollArea(log, layout.ScrollAreaOptions{Label: "Log", Follow: true}, rows(10)).Style(size(200, 100)).Disabled(off)
		}))
		settle := func() {
			for range 3 {
				w.Frame()
			}
		}
		if settle(); plain.Y() != 100 || log.Y() != 0 {
			t.Errorf("inert %v: opened off, the views are at %v and %v, want 100 and 0", inert, plain.Y(), log.Y())
		}
		off.Set(false)
		w.Inert.Set(false)
		if settle(); plain.Y() != 100 || log.Y() != 220 {
			t.Errorf("inert %v: awake, the views are at %v and %v, want 100 and 220", inert, plain.Y(), log.Y())
		}
	}
}

// TestScrollAreaFollowsFromAnyPlaceItOpensAt goes to the end at once.
func TestScrollAreaFollowsFromAnyPlaceItOpensAt(t *testing.T) {
	st := ui.NewScrollState()
	st.ScrollTo(0, 100)
	w := uitest.Open(t, 300, 200, uitest.Options{}, column(func() {
		layout.ScrollArea(st, layout.ScrollAreaOptions{Label: "Log", Follow: true}, rows(10)).Style(size(200, 100))
	}))
	w.Frame()
	if w.Frame(); st.Y() != 220 {
		t.Errorf("a following view opened at %v, want its end 220", st.Y())
	}
}

func TestScrollAreaThumbDragsFromWhereTheViewIs(t *testing.T) {
	st := ui.NewScrollState()
	w := uitest.Open(t, 300, 200, uitest.Options{}, column(func() {
		layout.ScrollArea(st, layout.ScrollAreaOptions{Label: "List"}, rows(40)).Style(size(200, 100))
	}))
	w.Frame()
	// The thumb runs 44 DIPs; the app scrolls in mid-drag.
	w.Press(ui.Point{X: 190, Y: 24}, 0)
	w.MoveTo(ui.Point{X: 190, Y: 28})
	st.ScrollTo(0, 590)
	w.MoveTo(ui.Point{X: 190, Y: 39})
	w.Release(ui.Point{X: 190, Y: 39})
	w.Frame()
	if want := 590 + 11*st.MaxY()/44; st.Y() != want {
		t.Errorf("the drag went on to %v, want %v", st.Y(), want)
	}
}

func TestScrollAreaHoldsStillWhenInert(t *testing.T) {
	st := ui.NewScrollState()
	w := uitest.Open(t, 300, 200, uitest.Options{}, column(func() {
		layout.ScrollArea(st, layout.ScrollAreaOptions{Label: "List"}, rows(40)).Style(size(200, 100))
	}))
	w.Frame()
	r := w.Find("List")
	w.Click("List")
	bar := func() []pixel.Slot {
		var out []pixel.Slot
		d := w.Dots()
		for y := range 50 {
			for x := range 10 {
				out = append(out, d.At(90+x, y))
			}
		}
		return out
	}
	looks := bar()
	uitest.Set(w, w.Inert, true)
	// Inert keeps the look; only Disabled dims the bar.
	if !slices.Equal(bar(), looks) {
		t.Fatal("an inert scroll area changed its look")
	}
	// Keys, the wheel and the arrows all leave it be.
	w.Key(0, ui.KeyDown)
	w.MoveTo(ui.Point{X: r.X + 20, Y: r.Y + 30})
	w.Scroll(ui.Point{X: r.X + 20, Y: r.Y + 30}, 0, 80)
	w.Click("SCROLL DOWN")
	if st.Y() != 0 {
		t.Fatalf("an inert scroll area moved to %v", st.Y())
	}
	uitest.Set(w, w.Inert, false)
	w.Frame()
	if !w.Focused("List") {
		t.Error("the focus did not come back after the veil")
	}
}

func TestInertScrollAreaLetsTabPass(t *testing.T) {
	st, inert, clicks := ui.NewScrollState(), ui.NewSignal(false), 0
	w := uitest.Open(t, 300, 200, uitest.Options{}, column(func() {
		ui.Box().Disabled(inert).Children(func() {
			pixel.Scope(pixel.Settings{Inert: inert.Get}, func() {
				layout.ScrollArea(st, layout.ScrollAreaOptions{Label: "List"}, rows(40)).Style(size(200, 100))
			})
		})
		ui.ButtonBase().Label("Next").Style(size(60, 20)).OnClick(func() { clicks++ })
	}))
	w.Click("List")
	uitest.Set(w, inert, true)
	// The focus parked, Tab passes the inert view.
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyEnter)
	if clicks != 1 {
		t.Fatal("Tab stuck on an inert scroll area")
	}
}

func TestScrollAreaMarksTheKeyboardFocus(t *testing.T) {
	w := uitest.Open(t, 300, 200, uitest.Options{}, column(func() {
		layout.ScrollArea(ui.NewScrollState(), layout.ScrollAreaOptions{Label: "List"}, rows(40)).Style(size(200, 100))
		ui.ButtonBase().Label("Next").Style(size(60, 20)).FocusRing(false)
	}))
	edge := func() int { return w.Dots().Count(0, 0, 90, 1, pixel.Accent) }
	if edge() != 0 {
		t.Fatal("the resting view is marked")
	}
	if w.Key(0, ui.KeyTab); edge() != 45 {
		t.Errorf("%d of 45 dots mark the focus", edge())
	}
	if w.Key(0, ui.KeyTab); !w.Focused("Next") || edge() != 0 {
		t.Errorf("the focus gone, %d dots still mark it", edge())
	}
}
