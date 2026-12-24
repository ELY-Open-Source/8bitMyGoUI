package pixel_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestPaintRepaintsAsFollowDoes(t *testing.T) {
	ink, draws := ui.NewSignal(pixel.Good), 0
	w := uitest.Open(t, 8, 8, uitest.Options{}, func() {
		k, el := pixel.K(), ui.Box().Style(s.Size(8))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			draws++
			g.Rect(0, 0, g.W, g.H, ink.Peek())
		}, func() { ink.Get() })
	})
	shows := func(want pixel.Slot) {
		t.Helper()
		if n := w.Dots().Count(0, 0, 4, 4, want); n != 16 {
			t.Fatalf("%d dots in slot %d, want 16", n, want)
		}
	}
	shows(pixel.Good)
	uitest.Set(w, ink, pixel.Bad)
	shows(pixel.Bad)
	uitest.Set(w, w.Palette, pixel.WinterNight)
	shows(pixel.Bad)
	was := draws
	uitest.Set(w, w.Inert, true)
	if draws == was {
		t.Fatal("it did not repaint as the settings changed")
	}
}

func TestPaintWithoutReads(t *testing.T) {
	d := uitest.Open(t, 8, 8, uitest.Options{}, func() {
		pixel.Paint(pixel.K(), ui.Box().Style(s.Size(8)), func(g pixel.Canvas) { g.Rect(0, 0, 4, 4, pixel.Good) }, nil)
	}).Dots()
	if n := d.Count(0, 0, 4, 4, pixel.Good); n != 16 {
		t.Fatalf("%d dots drawn, want 16", n)
	}
}

// waited counts the cases that ran.
var waited int

// waits opens build on a pending value; then v lands.
func waits[T any](t *testing.T, name string, v T, build func(a *ui.Async[T])) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		waited++
		open := func(landed bool) (*uitest.Window, *ui.AsyncSource[T]) {
			var source *ui.AsyncSource[T]
			w := uitest.Open(t, 200, 60, uitest.Options{}, func() {
				ui.Row().Children(func() {
					var a *ui.Async[T]
					a, source = ui.NewAsyncSource[T]()
					if landed {
						source.Resolve(v)
					}
					build(a)
					ui.Box().Label("next").Style(s.Size(2))
				})
			})
			return w, source
		}
		blank := uitest.Open(t, 200, 60, uitest.Options{}, func() {}).Image().Pix
		live, source := open(false)
		want, _ := open(true)
		if !bytes.Equal(live.Image().Pix, blank) {
			t.Error("pending, it draws")
		}
		if bytes.Equal(want.Image().Pix, blank) {
			t.Fatal("with its value it draws nothing: the test shows nothing")
		}
		source.Resolve(v)
		live.Frame()
		if !bytes.Equal(live.Image().Pix, want.Image().Pix) {
			t.Error("landed, it looks unlike one made with the value")
		}
		if got, want := live.Find("next"), want.Find("next"); got != want {
			t.Errorf("landed, its neighbor is at %v, want %v", got, want)
		}
	})
}

func TestAPendingValueDrawsNothing(t *testing.T) {
	waited = 0
	// Drawn before the picture lands, fn would panic.
	waits(t, "Paint", pixel.MustSprite("gg\ngg"), func(a *ui.Async[*pixel.Sprite]) {
		art := ui.NewMemo(a.Get)
		pixel.Paint(pixel.K(), ui.Box().Style(s.Size(20)), func(g pixel.Canvas) {
			g.Sprite(0, 0, art.Peek(), 0, pixel.Ink, 1)
		}, func() { art.Get() })
	})
	waits(t, "Text", "HELLO", func(a *ui.Async[string]) { pixel.Text(a, pixel.TextOptions{}) })
	waits(t, "wrapped Text", "HELLO", func(a *ui.Async[string]) { pixel.Text(a, pixel.TextOptions{Wrap: true}) })
	waits(t, "Text's Pick", pixel.Good, func(a *ui.Async[pixel.Slot]) {
		pixel.Text("HELLO", pixel.TextOptions{Pick: func(*pixel.Palette) pixel.Slot { return a.Get() }})
	})
	waits(t, "Text under a palette", pixel.WinterNight, func(a *ui.Async[*pixel.Palette]) {
		pixel.Scope(pixel.Settings{Palette: a.Get}, func() { pixel.Text("HELLO", pixel.TextOptions{}) })
	})
	// Draw and DrawOver without Paint wait for the palette too.
	for name, set := range map[string]func(ui.Element, func(*ui.Painter, ui.Rect)) ui.Element{
		"Draw": ui.Element.Draw, "DrawOver": ui.Element.DrawOver,
	} {
		waits(t, name+" under a palette", pixel.WinterNight, func(a *ui.Async[*pixel.Palette]) {
			pixel.Scope(pixel.Settings{Palette: a.Get}, func() {
				k, el := pixel.K(), ui.Box().Style(s.Size(20))
				set(el, func(p *ui.Painter, r ui.Rect) {
					g := k.Canvas(p, r)
					g.Frame(0, 0, g.W, g.H, pixel.Raised, pixel.Face)
				})
				k.Follow(el, nil)
			})
		})
	}
	waits(t, "Editor's Mask", '★', func(a *ui.Async[rune]) {
		ui.Box().Style(s.Width(120)).Children(func() {
			pixel.Editor(ui.NewSignal("secret"), pixel.EditorOptions{Label: "field", Mask: a.Get})
		})
	})
	if waited == 0 {
		t.Error("no case ran")
	}
}

func TestTextTakesTheRoomItTookOnV083(t *testing.T) {
	const say = "SOME WORDS HERE"
	own := float32(2 * pixel.Measure(say))
	for _, c := range []struct {
		name  string
		style s.Attr
		wide  float32
		want  float32
	}{
		{"tight", s.Of(), 60, own},
		{"tight, growing", s.Grow(1), 60, own},
		{"roomy, growing", s.Grow(1), 400, 370},
		{"a lower MinWidth", s.MinWidth(20), 60, 30},
		{"a higher MinWidth", s.MinWidth(300), 60, 300},
		{"a lower MaxWidth", s.MaxWidth(40), 60, 40},
		{"a lower Width", s.Width(40), 60, 40},
		{"a higher Width", s.Width(300), 60, 300},
		{"clipped, tight", s.Overflow(s.Clip), 60, 30},
		{"clipped, roomy", s.Overflow(s.Clip), 400, own},
	} {
		w := uitest.Open(t, 800, 60, uitest.Options{}, func() {
			ui.Row().Style(s.Width(c.wide)).Children(func() {
				pixel.Text(say, pixel.TextOptions{}).Style(c.style)
				ui.Box().Label("rest").Style(s.Size(30), s.NoShrink(true))
			})
		})
		if got, rest := w.Find(say), w.Find("rest"); got.W != c.want || got.H != 32 || rest.X != c.want {
			t.Errorf("%s: the text is %v and the rest at %v, want %v wide and 32 high", c.name, got, rest.X, c.want)
		}
	}
	// A column of its default Align does not stretch it.
	w := uitest.Open(t, 400, 60, uitest.Options{}, func() {
		ui.Column().Children(func() { pixel.Text(say, pixel.TextOptions{}) })
	})
	if got := w.Find(say); got.W != own {
		t.Errorf("in a column it is %v wide, want %v", got.W, own)
	}
}

func TestTextsWidthFollowsInATightRow(t *testing.T) {
	text := ui.NewSignal("one\nlonger\nthe longest line")
	w := uitest.Open(t, 800, 200, uitest.Options{}, func() {
		ui.Row().Style(s.Width(10)).Children(func() {
			pixel.Text(text, pixel.TextOptions{Scale: 2, MaxLines: 2})
			ui.Box().Label("rest").Style(s.Size(4), s.NoShrink(true))
		})
	})
	for _, c := range []struct {
		text, widest string
		lines        float32
	}{
		{text.Peek(), "longer…", 2},
		{"HI", "HI", 1},
		{"", "", 1},
		{"SOMEWHAT WIDER", "SOMEWHAT WIDER", 1},
	} {
		uitest.Set(w, text, c.text)
		if got, want := w.Find("rest").X, float32(4*pixel.Measure(c.widest)); got != want {
			t.Errorf("%q takes %v, want %v", c.text, got, want)
		}
		if c.text != "" && w.Find(c.text).H != c.lines*64 {
			t.Errorf("%q is %v high, want %v lines", c.text, w.Find(c.text).H, c.lines)
		}
	}
}

func TestBoolReadsEveryKind(t *testing.T) {
	type flag bool
	on := ui.NewSignal(false)
	var source *ui.AsyncSource[bool]
	var followed, fixed map[string]*ui.Memo[bool]
	w := uitest.Open(t, 10, 10, uitest.Options{}, func() {
		var landed *ui.Async[bool]
		landed, source = ui.NewAsyncSource[bool]()
		source.Resolve(false)
		followed = map[string]*ui.Memo[bool]{
			"signal": pixel.Bool(on), "func": pixel.Bool(on.Get),
			"memo": pixel.Bool(ui.NewMemo(on.Get)), "async": pixel.Bool(landed),
		}
		fixed = map[string]*ui.Memo[bool]{"bool": pixel.Bool(true), "named bool": pixel.Bool(flag(true))}
	})
	for _, want := range []bool{false, true, false} {
		source.Resolve(want)
		uitest.Set(w, on, want)
		for name, m := range followed {
			if m.Peek() != want {
				t.Errorf("%s: %v, want %v", name, m.Peek(), want)
			}
		}
	}
	for name, m := range fixed {
		if !m.Peek() {
			t.Errorf("%s: false, want true", name)
		}
	}
}
