package layout_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func none() {}

func self[T any](v T) T { return v }

func size(w, h float32) s.Attr { return s.Of(s.Width(w), s.Height(h)) }

func text(v string) func() { return func() { pixel.Text(v, pixel.TextOptions{}) } }

// column lays view out as v0.8.3's window root did.
func column(view func()) func() {
	return func() { ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(view) }
}

func middle(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func dragBy(w *uitest.Window, label string, dx, dy float32) {
	from := middle(w.Find(label))
	to := ui.Point{X: from.X + dx, Y: from.Y + dy}
	w.Press(from, 0)
	w.MoveTo(to)
	w.Release(to)
}

func TestTitleBarBoxes(t *testing.T) {
	var closes, minimizes int
	off, title := ui.NewSignal(false), ui.NewSignal("Notes")
	w := uitest.Open(t, 300, 60, uitest.Options{}, column(func() {
		layout.TitleBar(title, layout.TitleBarOptions{OnClose: func() { closes++ }, OnMinimize: func() { minimizes++ }}).Disabled(off)
	}))
	for _, l := range []string{"CLOSE", "MINIMIZE", "MINIMIZE"} {
		w.Click(l)
	}
	if closes != 1 || minimizes != 2 {
		t.Fatalf("closes %d minimizes %d", closes, minimizes)
	}
	ink := func() int { return w.Dots().Count(40, 0, 70, 13, pixel.Ink) }
	before := ink()
	uitest.Set(w, title, "Notes and more")
	if !w.Shows("Notes and more") || ink() <= before {
		t.Error("a new title does not show")
	}
	x, y, wide, high := w.Box("CLOSE")
	face := w.Dots().Count(x, y, wide, high, pixel.Face)
	uitest.Set(w, off, true)
	if got := w.Dots().Count(x, y, wide, high, pixel.Face); got <= face {
		t.Error("a disabled box is not dithered")
	}
	w.Click("CLOSE")
	if closes != 1 {
		t.Fatal("a disabled close box closed")
	}
}

func TestTitleBarWithoutHandlersOrMinimize(t *testing.T) {
	w := uitest.Open(t, 300, 60, uitest.Options{}, column(func() {
		layout.TitleBar("Notes", layout.TitleBarOptions{NoMinimize: true})
	}))
	if w.Shows("MINIMIZE") {
		t.Fatal("NoMinimize still shows the minimize box")
	}
	w.Click("CLOSE")
}

func TestHandheldButtons(t *testing.T) {
	names := []string{"UP", "DOWN", "LEFT", "RIGHT", "A", "B"}
	pressed := map[string]int{}
	off := ui.NewSignal(false)
	view := column(func() {
		layout.Handheld(layout.HandheldOptions{ScreenW: 80, ScreenH: 56, Label: "Console", OnPress: func(b string) { pressed[b]++ }}, none).Disabled(off)
	})
	w := uitest.Open(t, 600, 500, uitest.Options{}, view)
	for _, n := range names {
		w.Click(n)
	}
	for _, n := range []string{"up", "down", "left", "right", "a", "b"} {
		if pressed[n] != 1 {
			t.Fatalf("presses %v", pressed)
		}
	}
	// The light beside the screen goes out with the console.
	if got := w.Dots().Count(16, 46, 1, 1, pixel.Good); got != 1 {
		t.Error("the light is off")
	}
	uitest.Set(w, off, true)
	if got := w.Dots().Count(16, 46, 1, 1, pixel.Faint); got != 1 {
		t.Error("a disabled console keeps its light on")
	}
	w.Click("A")
	if pressed["a"] != 1 {
		t.Fatal("a disabled A button pressed")
	}
	off.Set(false)
	zh := uitest.Open(t, 600, 500, uitest.Options{Locale: pixel.Zh}, view)
	if zh.Click("左"); pressed["left"] != 2 {
		t.Fatalf("Chinese labels: %v", pressed)
	}
}

func TestAppFrameFolds(t *testing.T) {
	made := 0
	w := uitest.Open(t, 800, 300, uitest.Options{}, func() {
		layout.AppFrame(layout.AppFrameOptions{}, nil, text("SIDE"), func() { made++; text("MAIN")() }, nil)
	})
	w.Frame()
	side, main := w.Find("SIDE"), w.Find("MAIN")
	if side.X+side.W > main.X {
		t.Fatalf("wide frame: side %v not left of main %v", side, main)
	}
	if got := w.Dots().At(95, 100); got != pixel.Edge {
		t.Errorf("the wide sidebar ends in %v", got)
	}
	w.Resize(500, 300)
	w.Frame()
	side, main = w.Find("SIDE"), w.Find("MAIN")
	if side.Y+side.H > main.Y {
		t.Fatalf("narrow frame did not fold: side %v not above main %v", side, main)
	}
	if got := w.Dots().At(95, 100); got == pixel.Edge {
		t.Error("the folded sidebar kept its side line")
	}
	if made != 1 {
		t.Errorf("folding made main %d times", made)
	}
	uitest.MustPanic(t, "layout: AppFrame needs main", func() {
		uitest.Open(t, 100, 100, uitest.Options{}, func() { layout.AppFrame(layout.AppFrameOptions{}, nil, nil, nil, nil) })
	})
}

func TestAspectBoxAndViewport(t *testing.T) {
	w := uitest.Open(t, 500, 700, uitest.Options{}, func() {
		ui.Column().Children(func() {
			ui.Box().Style(s.Width(300)).Children(func() {
				layout.AspectBox(layout.AspectBoxOptions{W: 16, H: 9}, none).Label("aspect")
			})
			ui.Box().Style(size(400, 300)).Children(func() {
				layout.Viewport(layout.ViewportOptions{W: 64, H: 40}, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label(fmt.Sprintf("screen at %v", pixel.K().Dot()))
				})
			})
		})
	})
	w.Frame()
	aspect := w.Find("aspect")
	if aspect.W != 300 || aspect.H != 2*(150*9/16) {
		t.Fatalf("aspect box %v", aspect)
	}
	if b := w.Find("screen at 4"); b.X != 72 || b.Y != aspect.H+70 || b.W != 256 || b.H != 160 {
		t.Fatalf("viewport screen %v", b)
	}
}

func TestLayersSizes(t *testing.T) {
	fill := func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("fill") }
	w := uitest.Open(t, 400, 300, uitest.Options{}, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			layout.Layers(layout.LayersOptions{}, func() { ui.Box().Style(size(50, 30)) }, func() { ui.Box() }).Label("auto")
			layout.Layers(layout.LayersOptions{}, fill).Style(size(120, 64)).Label("sized")
		})
	})
	w.Frame()
	if b := w.Find("auto"); b.W != 50 || b.H != 30 {
		t.Fatalf("first layer did not size the box: %v", b)
	}
	if b := w.Find("fill"); b.W != 120 || b.H != 64 {
		t.Fatalf("first layer did not fill a sized box: %v", b)
	}
	if b := w.Find("sized"); b.H != 64 {
		t.Fatalf("sized box %v", b)
	}
}

func TestTitledContainersAndOrder(t *testing.T) {
	w := uitest.Open(t, 400, 400, uitest.Options{}, column(func() {
		layout.Window(layout.WindowOptions{Title: pixel.Fixed("ITEMS")}, none)
		layout.Section("Sound", layout.SectionOptions{}, none)
		layout.Card(layout.CardOptions{Title: pixel.Fixed("QUEST"), Footer: text("FOOT")}, text("BODY"))
		layout.StatusBar([]layout.Segment{{ID: "state", Text: "Ready"}, {ID: "line", Text: "Ln 1"}}, layout.StatusBarOptions{})
	}))
	got := w.Texts()
	for _, l := range []string{"ITEMS", "Sound", "QUEST", "Ready", "Ln 1"} {
		if !slices.Contains(got, l) {
			t.Fatalf("no %q in %q", l, got)
		}
	}
	if slices.Index(got, "BODY") > slices.Index(got, "FOOT") || w.Find("BODY").Y >= w.Find("FOOT").Y {
		t.Fatalf("card footer came before its body: %q", got)
	}
}

// sameAsNew fails unless w shows what view, opened now, does.
func sameAsNew(t *testing.T, w *uitest.Window, wide, high float32, o uitest.Options, view func()) {
	t.Helper()
	fresh := uitest.Open(t, wide, high, o, view)
	fresh.Frame()
	if !slices.Equal(w.Dots().Img.Pix, fresh.Dots().Img.Pix) {
		t.Error("the window differs from a new one")
	}
}

func TestTitlesFollow(t *testing.T) {
	title := ui.NewSignal("")
	view := column(func() {
		layout.Window(layout.WindowOptions{Title: title.Get}, text("IN WINDOW"))
		layout.Card(layout.CardOptions{Title: title.Get}, text("IN CARD"))
		layout.Section(title, layout.SectionOptions{}, text("IN SECTION"))
	})
	w := uitest.Open(t, 400, 400, uitest.Options{}, view)
	window, card := w.Find("IN WINDOW").Y, w.Find("IN CARD").Y
	uitest.Set(w, title, "BAG")
	if got := w.Find("IN WINDOW").Y; got != window+34 {
		t.Errorf("the tab moved the window's body from %v to %v", window, got)
	}
	// The window's tab and the card's header lie above.
	if got := w.Find("IN CARD").Y; got != card+34+40 {
		t.Errorf("the header moved the card's body from %v to %v", card, got)
	}
	n := 0
	for _, l := range w.Texts() {
		if l == "BAG" {
			n++
		}
	}
	if n != 3 {
		t.Errorf("%d of 3 titles in %q", n, w.Texts())
	}
	w.Dots().Keep()
	// A title as wide moves nothing; a repaint shows it.
	uitest.Set(w, title, "GAB")
	sameAsNew(t, w, 400, 400, uitest.Options{}, view)
}

func TestStatusBarFollows(t *testing.T) {
	segments := ui.NewSignalFunc([]layout.Segment{{ID: "a", Text: "Ready"}, {ID: "b", Text: "Ln 1"}}, nil)
	w := uitest.Open(t, 400, 60, uitest.Options{}, column(func() { layout.StatusBar(segments, layout.StatusBarOptions{}) }))
	// The first grows, so the second ends at the right.
	if r := w.Find("Ln 1"); r.X+r.W != 400-12 {
		t.Errorf("the last segment is at %v", r)
	}
	uitest.Set(w, segments, []layout.Segment{{ID: "b", Text: "Ln 23"}})
	if w.Shows("Ready") || w.Shows("Ln 1") || w.Find("Ln 23").X != 12 {
		t.Errorf("after a change the bar shows %q", w.Texts())
	}
	uitest.Set(w, segments, nil)
	if w.Shows("Ln 23") {
		t.Error("an emptied bar kept its text")
	}
	twins := []layout.Segment{{ID: "a"}, {ID: "a"}}
	uitest.MustPanic(t, "pixel: For duplicate key a (keys must be unique)", func() { segments.Set(twins) })
	segments.Set(nil)
}

func TestScreenVignetteFollows(t *testing.T) {
	on := ui.NewSignal(false)
	w := uitest.Open(t, 200, 200, uitest.Options{}, func() { layout.Screen(layout.ScreenOptions{Vignette: on.Get}, none) })
	shade := func() int { return w.Dots().Count(0, 0, 100, 100, pixel.Shade) }
	if shade() != 0 {
		t.Fatal("a plain screen has a vignette")
	}
	if uitest.Set(w, on, true); shade() == 0 {
		t.Error("the vignette did not come")
	}
	if uitest.Set(w, on, false); shade() != 0 {
		t.Error("the vignette did not go")
	}
}

// TestFramesFollowThePalette finds slots or pictures frozen in a body.
func TestFramesFollowThePalette(t *testing.T) {
	night := pixel.Palettes[slices.IndexFunc(pixel.Palettes, func(p *pixel.Palette) bool { return p.Night })]
	view := column(func() {
		layout.Panel(layout.PanelOptions{Fill: pixel.Well}, text("PANEL"))
		layout.Card(layout.CardOptions{Title: pixel.Fixed("CARD"), Footer: text("FOOT")}, text("BODY"))
		layout.CRTFrame(layout.CRTFrameOptions{Brand: "CRT"}, text("READY."))
		layout.TitleBar("Bar", layout.TitleBarOptions{})
		layout.Divider(layout.DividerOptions{Style: layout.Ornament})
		layout.Split(ui.NewSignal(40), layout.SplitOptions{}, none, none).Style(size(200, 40))
		layout.ScrollArea(ui.NewScrollState(), layout.ScrollAreaOptions{Label: "List"}, text("ROW")).Style(size(200, 80))
		layout.Resizable(ui.NewSignal(40), ui.NewSignal(24), layout.ResizableOptions{}, none)
	})
	w := uitest.Open(t, 400, 600, uitest.Options{}, view)
	uitest.Set(w, w.Palette, night)
	sameAsNew(t, w, 400, 600, uitest.Options{Palette: night}, view)
	w.Dots().Keep()
}

// TestFramesFollowAScopesPalette switches it without the window's repaint.
func TestFramesFollowAScopesPalette(t *testing.T) {
	pal := ui.NewSignal(pixel.SpringDay)
	view := func() {
		pixel.Scope(pixel.Settings{Palette: pal.Get}, func() {
			layout.Screen(layout.ScreenOptions{}, func() {
				layout.Window(layout.WindowOptions{Title: pixel.Fixed("ITEMS")}, none)
				layout.Panel(layout.PanelOptions{}, none)
				layout.Card(layout.CardOptions{Title: pixel.Fixed("CARD"), Footer: none}, none)
				layout.CRTFrame(layout.CRTFrameOptions{}, none)
				layout.Section("Sound", layout.SectionOptions{}, none)
				layout.TitleBar("Bar", layout.TitleBarOptions{})
				layout.Divider(layout.DividerOptions{})
				layout.StatusBar([]layout.Segment{{ID: "a", Text: "A"}, {ID: "b", Text: "B"}}, layout.StatusBarOptions{})
				layout.Grid([]string{"a", "b"}, self, layout.GridOptions{Lines: layout.SolidLines}, named)
				layout.Split(ui.NewSignal(40), layout.SplitOptions{}, none, none).Style(size(200, 40))
				layout.Resizable(ui.NewSignal(40), ui.NewSignal(24), layout.ResizableOptions{}, none)
				layout.ScrollArea(ui.NewScrollState(), layout.ScrollAreaOptions{Label: "List"}, rows(9)).Style(size(200, 100))
				layout.Handheld(layout.HandheldOptions{ScreenW: 40, ScreenH: 20}, none)
				ui.Box().Style(size(400, 160)).Children(func() {
					layout.AppFrame(layout.AppFrameOptions{}, none, none, none, none)
				})
				// Bare, no child repaints them.
				ui.Box().Style(size(400, 40)).Children(func() { layout.AppFrame(layout.AppFrameOptions{}, nil, nil, none, nil) })
				layout.StatusBar([]layout.Segment{}, layout.StatusBarOptions{})
				ui.Box().Style(size(400, 100)).Children(func() { layout.Viewport(layout.ViewportOptions{W: 40, H: 20}, none) })
			})
		})
	}
	w := uitest.Open(t, 400, 1300, uitest.Options{}, view)
	w.Frame()
	uitest.Set(w, pal, pixel.WinterNight)
	sameAsNew(t, w, 400, 1300, uitest.Options{}, view)
}
