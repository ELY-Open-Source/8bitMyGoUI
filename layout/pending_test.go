package layout_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// late opens build on a pending or a landed value.
func late[T any](t *testing.T, v T, landed bool, build func(a *ui.Async[T])) (*uitest.Window, *ui.AsyncSource[T]) {
	t.Helper()
	var source *ui.AsyncSource[T]
	w := uitest.Open(t, 300, 200, uitest.Options{}, column(func() {
		var a *ui.Async[T]
		if a, source = ui.NewAsyncSource[T](); landed {
			source.Resolve(v)
		}
		build(a)
	}))
	w.Frame()
	return w, source
}

// waits wants meanwhile's look, then v's once it lands.
func waits[T any](t *testing.T, ran *int, name string, v T, meanwhile func(), build func(a *ui.Async[T])) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		*ran++
		live, source := late(t, v, false, build)
		want, _ := late(t, v, true, build)
		still := uitest.Open(t, 300, 200, uitest.Options{}, column(meanwhile))
		still.Frame()
		if slices.Equal(want.Image().Pix, still.Image().Pix) {
			t.Fatal("the value changes nothing: the test shows nothing")
		}
		if !slices.Equal(live.Image().Pix, still.Image().Pix) {
			t.Error("pending, it draws")
		}
		source.Resolve(v)
		live.Frame()
		live.Frame()
		if !slices.Equal(live.Image().Pix, want.Image().Pix) {
			t.Error("landed, it looks unlike one made with the value")
		}
		if got, want := live.Texts(), want.Texts(); !slices.Equal(got, want) {
			t.Errorf("landed, it says %q, want %q", got, want)
		}
	})
}

func TestAPendingValueDrawsNothing(t *testing.T) {
	ran := 0
	list, high := []string{"a", "b", "c"}, func(string) int { return 20 }
	say := func(v string) { text(v)() }
	// Size alone, so that a frame around it has room.
	space := func() { ui.Box().Style(size(60, 40)) }
	well := func(in func()) func() {
		return func() { layout.Panel(layout.PanelOptions{Fill: pixel.Well}, in) }
	}
	waits(t, &ran, "window title", "BAG", none, func(a *ui.Async[string]) { layout.Window(layout.WindowOptions{Title: a.Get}, space) })
	waits(t, &ran, "section title", "Sound", none, func(a *ui.Async[string]) { layout.Section(a, layout.SectionOptions{}, none) })
	waits(t, &ran, "vignette", true, well(space), func(a *ui.Async[bool]) {
		well(func() { layout.Screen(layout.ScreenOptions{Vignette: a.Get}, space) })()
	})
	waits(t, &ran, "grid columns", 3, none, func(a *ui.Async[int]) {
		layout.Grid(list, self, layout.GridOptions{Columns: a.Get, Lines: layout.SolidLines}, named)
	})
	waits(t, &ran, "grid items", list, none, func(a *ui.Async[[]string]) {
		layout.Grid(a, self, layout.GridOptions{Lines: layout.SolidLines}, say)
	})
	waits(t, &ran, "tiles", list, none, func(a *ui.Async[[]string]) { layout.Tiles(a, self, layout.TilesOptions{}, say) })
	waits(t, &ran, "masonry", list, none, func(a *ui.Async[[]string]) { layout.Masonry(a, self, high, layout.MasonryOptions{}, say) })
	// What reads no value stays: the frame, the empty bar.
	waits(t, &ran, "status bar", []layout.Segment{{ID: "a", Text: "Ready"}, {ID: "b", Text: "Ln 1"}},
		func() { layout.StatusBar([]layout.Segment{}, layout.StatusBarOptions{}) },
		func(a *ui.Async[[]layout.Segment]) { layout.StatusBar(a, layout.StatusBarOptions{}) })
	if ran == 0 {
		t.Error("no case ran")
	}
}

func TestPendingTitlesInsideAFrame(t *testing.T) {
	bar := func(a *ui.Async[string]) { layout.TitleBar(a, layout.TitleBarOptions{}) }
	card := func(a *ui.Async[string]) { layout.Card(layout.CardOptions{Title: a.Get}, none) }
	ran := 0
	for _, c := range []struct {
		name             string
		build            func(a *ui.Async[string])
		x, y, wide, high int
		rest             pixel.Slot
	}{
		{"title bar", bar, 16, 0, 118, 18, pixel.Back},
		{"card", card, 2, 2, 146, 20, pixel.Face},
	} {
		t.Run(c.name, func(t *testing.T) {
			ran++
			live, source := late(t, "BAG", false, c.build)
			if n := live.Dots().Count(c.x, c.y, c.wide, c.high, c.rest); n != c.wide*c.high {
				t.Errorf("pending, it draws %d dots", c.wide*c.high-n)
			}
			source.Resolve("BAG")
			live.Frame()
			want, _ := late(t, "BAG", true, c.build)
			if !slices.Equal(live.Image().Pix, want.Image().Pix) || !slices.Equal(live.Texts(), want.Texts()) {
				t.Error("landed, it looks unlike one made with the value")
			}
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

func TestAPendingPaletteDrawsNothing(t *testing.T) {
	ran := 0
	list, hi := []string{"a", "b"}, text("HI")
	at := func() (w, h *ui.Signal[int]) { return ui.NewSignal(40), ui.NewSignal(40) }
	area := func() ui.Element {
		return layout.ScrollArea(ui.NewScrollState(), layout.ScrollAreaOptions{Label: "List"}, rows(9)).Style(size(200, 100))
	}
	for _, c := range []struct {
		name  string
		build func()
	}{
		{"app frame", func() { layout.AppFrame(layout.AppFrameOptions{}, hi, hi, hi, hi) }},
		{"aspect box", func() { layout.AspectBox(layout.AspectBoxOptions{}, hi) }},
		{"card", func() { layout.Card(layout.CardOptions{Title: pixel.Fixed("BAG"), Footer: hi}, hi) }},
		{"CRT frame", func() { layout.CRTFrame(layout.CRTFrameOptions{Brand: "TV"}, hi) }},
		{"divider", func() { layout.Divider(layout.DividerOptions{Style: layout.Ornament}) }},
		{"grid", func() { layout.Grid(list, self, layout.GridOptions{Lines: layout.SolidLines}, named) }},
		{"handheld", func() { layout.Handheld(layout.HandheldOptions{ScreenW: 40, ScreenH: 20, Brand: "GO"}, hi) }},
		{"layers", func() { layout.Layers(layout.LayersOptions{}, hi) }},
		{"masonry", func() {
			layout.Masonry(list, self, func(string) int { return 20 }, layout.MasonryOptions{}, func(v string) { text(v)() })
		}},
		{"panel", func() { layout.Panel(layout.PanelOptions{}, hi) }},
		{"resizable", func() { w, h := at(); layout.Resizable(w, h, layout.ResizableOptions{}, hi) }},
		{"screen", func() { layout.Screen(layout.ScreenOptions{Vignette: pixel.Fixed(true)}, hi) }},
		{"scroll area", func() { area() }},
		{"scroll area turned off", func() { area().Disabled(true) }},
		{"section", func() { layout.Section("Sound", layout.SectionOptions{}, hi) }},
		{"split", func() { w, _ := at(); layout.Split(w, layout.SplitOptions{}, hi, hi) }},
		{"status bar", func() {
			layout.StatusBar([]layout.Segment{{ID: "a", Text: "Ready"}, {ID: "b", Text: "Ln 1"}}, layout.StatusBarOptions{})
		}},
		{"tiles", func() { layout.Tiles(list, self, layout.TilesOptions{}, func(v string) { text(v)() }) }},
		{"title bar", func() { layout.TitleBar("Notes", layout.TitleBarOptions{}) }},
		{"viewport", func() { layout.Viewport(layout.ViewportOptions{W: 40, H: 30}, hi) }},
		{"window", func() { layout.Window(layout.WindowOptions{Title: pixel.Fixed("BAG")}, hi) }},
	} {
		waits(t, &ran, c.name, pixel.WinterNight, none, func(a *ui.Async[*pixel.Palette]) {
			pixel.Scope(pixel.Settings{Palette: a.Get}, c.build)
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

func TestAPendingPaletteHidesTheFocus(t *testing.T) {
	ran := 0
	for name, build := range map[string]func(){
		"split":       func() { layout.Split(ui.NewSignal(40), layout.SplitOptions{}, none, none) },
		"resizable":   func() { layout.Resizable(ui.NewSignal(40), ui.NewSignal(40), layout.ResizableOptions{}, none) },
		"scroll area": func() { layout.ScrollArea(ui.NewScrollState(), layout.ScrollAreaOptions{}, rows(9)) },
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			show := func(landed bool) (*uitest.Window, *ui.AsyncSource[*pixel.Palette]) {
				w, source := late(t, pixel.WinterNight, landed, func(a *ui.Async[*pixel.Palette]) {
					pixel.Scope(pixel.Settings{Palette: a.Get}, build)
				})
				w.Key(0, ui.KeyTab)
				return w, source
			}
			live, source := show(false)
			if d := live.Dots(); d.Count(0, 0, 150, 100, pixel.Back) != 150*100 {
				t.Error("pending, it draws")
			}
			source.Resolve(pixel.WinterNight)
			live.Frame()
			want, _ := show(true)
			want.Frame()
			if !slices.Equal(live.Image().Pix, want.Image().Pix) {
				t.Error("landed, it looks unlike one made with the palette")
			}
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}
