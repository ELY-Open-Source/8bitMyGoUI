package pixel_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestDrawingPanicsOutsideItsRanges(t *testing.T) {
	sp := pixel.MustSprite("a")
	for _, c := range []struct {
		name, want string
		bad        []int
		draw       func(g pixel.Canvas, n int)
	}{
		{"Text", "pixel: scale %d outside 1–4", []int{-1, 0, 5}, func(g pixel.Canvas, n int) { g.Text(0, 0, "A", pixel.Ink, n) }},
		{"TextBlend", "pixel: scale %d outside 1–4", []int{-1, 0, 5}, func(g pixel.Canvas, n int) { g.TextBlend(0, 0, "A", pixel.Ink, pixel.Bad, n) }},
		{"Micro", "pixel: scale %d outside 1–4", []int{-1, 0, 5}, func(g pixel.Canvas, n int) { g.Micro(0, 0, "A", pixel.Ink, n) }},
		{"Sprite", "pixel: scale %d outside 1–4", []int{-1, 0, 5}, func(g pixel.Canvas, n int) { g.Sprite(0, 0, sp, 0, pixel.Ink, n) }},
		{"Silhouette", "pixel: scale %d outside 1–4", []int{-1, 0, 5}, func(g pixel.Canvas, n int) { g.Silhouette(0, 0, sp, 0, pixel.Ink, n) }},
		{"TextVeil's scale", "pixel: scale %d outside 1–4", []int{-1, 0, 5}, func(g pixel.Canvas, n int) { g.TextVeil(0, 0, "A", pixel.Ink, 8, n) }},
		{"TextVeil's level", "pixel: dither level %d outside 0–16", []int{-1, 17}, func(g pixel.Canvas, n int) { g.TextVeil(0, 0, "A", pixel.Ink, n, 1) }},
		{"Dither", "pixel: dither level %d outside 0–16", []int{-1, 17}, func(g pixel.Canvas, n int) { g.Dither(0, 0, 1, 1, pixel.Ink, pixel.Bad, n) }},
		{"Veil", "pixel: dither level %d outside 0–16", []int{-1, 17}, func(g pixel.Canvas, n int) { g.Veil(0, 0, 1, 1, pixel.Ink, n) }},
		{"Circle", "pixel: negative radius %d", []int{-1, -9}, func(g pixel.Canvas, n int) { g.Circle(0, 0, n, pixel.Ink) }},
		{"Disc", "pixel: negative radius %d", []int{-1, -2, -9}, func(g pixel.Canvas, n int) { g.Disc(0, 0, n, pixel.Ink) }},
	} {
		for _, n := range c.bad {
			got := caught(func() { canvas(t, 4, 4, func(g pixel.Canvas) { c.draw(g, n) }) })
			if want := fmt.Sprintf(c.want, n); got != any(want) {
				t.Errorf("%s at %d: panic %v, want %q", c.name, n, got, want)
			}
		}
	}
}

func TestHelpersPanicOnWhatTheyCannotTake(t *testing.T) {
	msg := func(l pixel.Locale) func() {
		return func() { uitest.Open(t, 10, 10, uitest.Options{Locale: l}, func() { pixel.K().Msg("no_such_key") }) }
	}
	for want, fn := range map[string]func(){
		"pixel: micro font lacks '@'":                  func() { pixel.MicroWidth("A@") },
		"pixel: micro font lacks '~'":                  func() { canvas(t, 4, 4, func(g pixel.Canvas) { g.Micro(0, 0, "~", pixel.Ink, 1) }) },
		"pixel: MaxLines -1":                           func() { pixel.Wrap("a", 0, -1) },
		"pixel: Row Gap -1 is negative":                func() { pixel.Or("Row Gap", -1, 4) },
		`pixel: no message "no_such_key" for locale 1`: msg(pixel.En),
		`pixel: no message "no_such_key" for locale 2`: msg(pixel.Zh),
	} {
		panics(t, want, fn)
	}
	if zero, set := pixel.Or("Row Gap", 0, 4), pixel.Or("Row Gap", 3, 4); zero != 4 || set != 3 {
		t.Errorf("Or gives %d for zero and %d for 3, want 4 and 3", zero, set)
	}
}

func TestMissingArgumentsPanicInTheBody(t *testing.T) {
	open, cue := ui.NewSignal(false), ui.NewSignal(0)
	row, listRow := func(int) {}, func(int, ui.ListRow) {}
	cells := func() pixel.Cells { return pixel.Cells{Cols: 1, N: 1, W: 1, H: 1} }
	// dead gives use no element, then one already gone.
	dead := func(use func(el ui.Element)) []func() {
		return []func(){func() { use(ui.Element{}) }, func() {
			el := ui.Box()
			el.Remove()
			use(el)
		}}
	}
	for _, c := range []struct {
		want  string
		views []func()
	}{
		{"pixel: Text requires non-nil text", []func(){
			func() { pixel.Text((func() string)(nil), pixel.TextOptions{}) },
			func() { pixel.Text((*ui.Signal[string])(nil), pixel.TextOptions{}) },
			func() { pixel.Text((*ui.Memo[string])(nil), pixel.TextOptions{}) },
			func() { pixel.Text((*ui.Async[string])(nil), pixel.TextOptions{}) },
		}},
		{"pixel: Pad requires non-nil label", []func(){
			func() { pixel.Pad((func() string)(nil), cells, ui.NewSignal(0), nil) },
			func() { pixel.Pad((*ui.Signal[string])(nil), cells, ui.NewSignal(0), nil) },
			func() { pixel.Pad((*ui.Memo[string])(nil), cells, ui.NewSignal(0), nil) },
			func() { pixel.Pad((*ui.Async[string])(nil), cells, ui.NewSignal(0), nil) },
		}},
		{`pixel: Pad "grid" requires non-nil cells`, []func(){func() { pixel.Pad("grid", nil, ui.NewSignal(0), nil) }}},
		{"pixel: Str requires non-nil value", []func(){
			func() { pixel.Str((func() string)(nil)) },
			func() { pixel.Str((*ui.Signal[string])(nil)) },
			func() { pixel.Str((*ui.Memo[string])(nil)) },
			func() { pixel.Str((*ui.Async[string])(nil)) },
		}},
		{"pixel: Num requires non-nil value", []func(){
			func() { pixel.Num((func() float64)(nil)) },
			func() { pixel.Num((*ui.Signal[float64])(nil)) },
			func() { pixel.Num((*ui.Memo[float64])(nil)) },
			func() { pixel.Num((*ui.Async[float64])(nil)) },
		}},
		{"pixel: Bool requires non-nil value", []func(){
			func() { pixel.Bool((func() bool)(nil)) },
			func() { pixel.Bool((*ui.Signal[bool])(nil)) },
			func() { pixel.Bool((*ui.Memo[bool])(nil)) },
			func() { pixel.Bool((*ui.Async[bool])(nil)) },
		}},
		{"pixel: Show requires non-nil cond", []func(){
			func() { pixel.Show((func() bool)(nil), nil) },
			func() { pixel.Show((*ui.Signal[bool])(nil), nil) },
			func() { pixel.Show((*ui.Memo[bool])(nil), nil) },
			func() { pixel.Show((*ui.Async[bool])(nil), nil) },
		}},
		{"pixel: For requires non-nil items", []func(){
			func() { pixel.For((func() []int)(nil), itself, row) },
			func() { pixel.For((*ui.Signal[[]int])(nil), itself, row) },
			func() { pixel.For((*ui.Memo[[]int])(nil), itself, row) },
			func() { pixel.For((*ui.Async[[]int])(nil), itself, row) },
		}},
		{"pixel: For requires non-nil key", []func(){func() { pixel.For([]int(nil), (func(int) int)(nil), row) }}},
		{"pixel: For requires non-nil row", []func(){func() { pixel.For([]int(nil), itself, nil) }}},
		{"pixel: Dynamic requires non-nil fn", []func(){func() { pixel.Dynamic(nil) }}},
		{"pixel: DynamicOn requires non-nil key", []func(){func() { pixel.DynamicOn(nil, row) }}},
		{"pixel: DynamicOn requires non-nil fn", []func(){func() { pixel.DynamicOn(func() int { return 0 }, nil) }}},
		{"pixel: List requires non-nil items", []func(){
			func() { pixel.List((func() []int)(nil), itself, listRow) },
			func() { pixel.List((*ui.Signal[[]int])(nil), itself, listRow) },
			func() { pixel.List((*ui.Memo[[]int])(nil), itself, listRow) },
			func() { pixel.List((*ui.Async[[]int])(nil), itself, listRow) },
		}},
		{"pixel: List requires non-nil key", []func(){func() { pixel.List([]int(nil), (func(int) int)(nil), listRow) }}},
		{"pixel: List requires non-nil row", []func(){func() { pixel.List([]int(nil), itself, nil) }}},
		{"pixel: Overlay requires non-nil fn", []func(){func() { pixel.Overlay(nil) }}},
		{"pixel: PopoverBase requires live anchor element", dead(func(el ui.Element) { pixel.PopoverBase(el, open, func(ui.Element) {}) })},
		{"pixel: PopoverBase requires non-nil open signal", []func(){func() { pixel.PopoverBase(ui.Box(), nil, func(ui.Element) {}) }}},
		{"pixel: PopoverBase requires non-nil fn", []func(){func() { pixel.PopoverBase(ui.Box(), open, nil) }}},
		{"pixel: DialogBase requires non-nil open signal", []func(){func() { pixel.DialogBase(nil, func(_, _ ui.Element) {}) }}},
		{"pixel: DialogBase requires non-nil fn", []func(){func() { pixel.DialogBase(open, nil) }}},
		{"pixel: Scope requires non-nil fn", []func(){func() { pixel.Scope(pixel.Settings{}, nil) }}},
		{"pixel: At requires non-nil next", []func(){func() { pixel.At(nil) }}},
		{"pixel: Toward requires live el element", dead(func(el ui.Element) { pixel.Toward(el, open.Get, 8, 1) })},
		{"pixel: Toward requires non-nil on", []func(){func() { pixel.Toward(ui.Box(), nil, 8, 1) }}},
		{"pixel: Cued requires live el element", dead(func(el ui.Element) { pixel.Cued(el, cue.Get, 8, 1) })},
		{"pixel: Cued requires non-nil cue", []func(){func() { pixel.Cued(ui.Box(), nil, 8, 1) }}},
		{"pixel: Cued invalid done -1 (>=0)", []func(){func() { pixel.Cued(ui.Box(), cue.Get, 8, -1) }}},
		{"pixel: State requires live el element", dead(func(el ui.Element) {
			k := pixel.K()
			ui.Box().Style(s.Size(4, 4)).Draw(func(p *ui.Painter, r ui.Rect) { k.Canvas(p, r).State(el) })
		})},
		{"pixel: Shell requires live el element", dead(func(el ui.Element) { pixel.Shell(el) })},
		{"pixel: Park requires live el element", dead(func(el ui.Element) { pixel.Park(el, open.Get) })},
		{"pixel: Park requires non-nil off", []func(){func() { pixel.Park(ui.Box(), nil) }}},
		{"pixel: Paint requires live el element", dead(func(el ui.Element) { pixel.Paint(pixel.K(), el, func(pixel.Canvas) {}, nil) })},
		{"pixel: Paint requires non-nil fn", []func(){func() { pixel.Paint(pixel.K(), ui.Box(), nil, nil) }}},
		{"pixel: Follow requires live el element", dead(func(el ui.Element) { pixel.K().Follow(el, nil) })},
	} {
		for i, view := range c.views {
			if got := caught(func() { uitest.Open(t, 20, 20, uitest.Options{}, view) }); got != any(c.want) {
				t.Errorf("view %d: panic %v, want %q", i, got, c.want)
			}
		}
	}
	// Empty lists and zero steps are valid.
	uitest.Open(t, 20, 20, uitest.Options{}, func() {
		pixel.For([]int(nil), itself, row)
		pixel.List([]int(nil), itself, listRow)
		pixel.Cued(ui.Box(), cue.Get, 8, 0)
	})
}
