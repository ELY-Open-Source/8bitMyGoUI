package pixel_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func fixed(p *pixel.Palette) func() *pixel.Palette { return func() *pixel.Palette { return p } }

// alone opens view with nothing around it, not even Use.
func alone(t *testing.T, view func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(view, 40, 30)
	t.Cleanup(func() {
		if got := (&uitest.Window{Tester: tt}).Reports(); got != nil {
			t.Error(got)
		}
		tt.Close()
	})
	return tt
}

func TestUseSetsKitAndBackground(t *testing.T) {
	var k pixel.Kit
	tt := alone(t, func() {
		pixel.Use(pixel.Settings{Palette: fixed(pixel.WinterNight), Dot: 3, Locale: pixel.Zh})
		k = pixel.K()
	})
	if k.Palette().Peek() != pixel.WinterNight || k.Dot() != 3 || k.D(5) != 15 || k.Locale() != pixel.Zh || k.Inert().Peek() {
		t.Fatalf("kit = palette %s dot %v D(5) %v locale %d", k.Palette().Peek().Name, k.Dot(), k.D(5), k.Locale())
	}
	back := pixel.WinterNight.C(pixel.Back)
	want := color.RGBA{back.R, back.G, back.B, 255}
	if got := tt.Image().RGBAAt(20, 15); got != want {
		t.Fatalf("window background %v, want %v", got, want)
	}
}

func TestUseBridgesTheme(t *testing.T) {
	var th ui.Theme
	w := uitest.Open(t, 10, 10, uitest.Options{Palette: pixel.SummerDay}, func() {
		c := ui.Current()
		ui.Effect(func() { th = *c.Theme() })
	})
	for _, p := range []*pixel.Palette{pixel.SummerDay, pixel.AutumnNight} {
		uitest.Set(w, w.Palette, p)
		pairs := []struct {
			name      string
			got, want s.Color
		}{
			{"Background", th.Background, p.C(pixel.Back)},
			{"Surface", th.Surface, p.C(pixel.Face)},
			{"SurfaceHover", th.SurfaceHover, s.Transparent},
			{"SurfacePressed", th.SurfacePressed, p.C(pixel.Shade)},
			{"Border", th.Border, p.C(pixel.Edge)},
			{"Text", th.Text, p.C(pixel.Ink)},
			{"TextMuted", th.TextMuted, p.C(pixel.Faint)},
			{"Accent", th.Accent, s.Transparent},
			{"AccentHover", th.AccentHover, p.C(pixel.AccentLit)},
			{"AccentPressed", th.AccentPressed, p.C(pixel.Accent)},
			{"AccentText", th.AccentText, p.C(pixel.AccentInk)},
			{"Danger", th.Danger, p.C(pixel.Bad)},
			{"Warning", th.Warning, p.C(pixel.Warn)},
			{"Success", th.Success, p.C(pixel.Good)},
			{"Selection", th.Selection, p.C(pixel.AccentLit)},
			{"Focus", th.Focus, p.C(pixel.Accent)},
			{"Scrollbar", th.Scrollbar, s.Transparent},
		}
		for _, pr := range pairs {
			if pr.got != pr.want {
				t.Errorf("%s: theme %s = %v, want %v", p.Name, pr.name, pr.got, pr.want)
			}
		}
		if th.Radius != 0 || th.Dark != p.Night || !th.DisableAutoDimming {
			t.Errorf("%s: Radius %v Dark %v DisableAutoDimming %v", p.Name, th.Radius, th.Dark, th.DisableAutoDimming)
		}
	}
}

func TestLateBodiesKeepTheScope(t *testing.T) {
	seen := map[string]*pixel.Palette{}
	note := func(name string) { seen[name] = pixel.K().Palette().Peek() }
	on, pop, dlg, key := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(0)
	items := ui.NewSignalFunc([]int{1}, nil)
	id := func(i int) int { return i }
	row := func(name string, i int) { note(fmt.Sprint(name, i)); ui.Box().Style(s.Height(10)) }
	w := uitest.Open(t, 200, 300, uitest.Options{}, func() {
		pixel.Scope(pixel.Settings{Palette: fixed(pixel.WinterNight)}, func() {
			ui.Show(on, func() { note("raw") })
			pixel.Show(on, func() { note("show") })
			pixel.Show(func() bool { return !on.Get() }, func() {}, func() { note("otherwise") })
			pixel.For(items, id, func(i int) { note(fmt.Sprint("for", i)) })
			pixel.Dynamic(func() { note(fmt.Sprint("dynamic", key.Get())) })
			pixel.DynamicOn(key.Get, func(k int) { note(fmt.Sprint("on", k)) })
			pixel.List(items, id, func(i int, _ ui.ListRow) { row("list", i) }).Style(s.Size(50, 50))
			pixel.PopoverBase(ui.Box().Style(s.Size(9, 9)), pop, func(ui.Element) { note("popover") })
			pixel.DialogBase(dlg, func(_, _ ui.Element) { note("dialog") })
			pixel.Overlay(func() { note("overlay") })
			in := pixel.Keep()
			ui.TreeBase(items, id, func(int) []int { return nil }, func(i int, _ ui.TreeRow) {
				in(func() { row("tree", i) })
			}).Style(s.Size(50, 50))
		})
		note("after")
	})
	on.Set(true)
	pop.Set(true)
	key.Set(1)
	items.Set([]int{1, 2})
	w.Frame()
	pop.Set(false)
	uitest.Set(w, dlg, true)
	if seen["raw"] != pixel.SpringDay || seen["after"] != pixel.SpringDay {
		t.Fatalf("a raw late body saw %v, after the Scope %v; want the window's", seen["raw"], seen["after"])
	}
	for _, n := range []string{"show", "otherwise", "for2", "dynamic1", "on1", "list2", "popover", "dialog", "overlay", "tree2"} {
		if seen[n] != pixel.WinterNight {
			t.Errorf("%s lost its scope: %v", n, seen[n])
		}
	}
}

func TestLateBodiesOutliveARemake(t *testing.T) {
	palettes := map[pixel.Locale]*pixel.Palette{pixel.En: pixel.SpringDay, pixel.Zh: pixel.WinterNight}
	for _, fails := range []bool{false, true} {
		loc, on := ui.NewSignal(pixel.En), ui.NewSignal(false)
		var got pixel.Locale
		var c *ui.Context
		tt := alone(t, func() {
			c = ui.Current()
			ui.DynamicOn(loc.Get, func(l pixel.Locale) {
				pixel.Use(pixel.Settings{Palette: fixed(palettes[l]), Locale: l})
				ui.Show(on, func() { got = pixel.K().Locale() })
				if fails && l == pixel.Zh {
					pixel.Scope(pixel.Settings{Palette: fixed(pixel.AutumnNight)}, func() { panic("not made") })
				}
			})
		})
		want := pixel.Zh
		if fails {
			// MyGo keeps the view it could not replace.
			uitest.MustPanic(t, "not made", func() { loc.Set(pixel.Zh) })
			want = pixel.En
		} else {
			loc.Set(pixel.Zh)
		}
		on.Set(true)
		tt.Frame()
		if got != want {
			t.Fatalf("failed %v: a late body saw locale %d, want %d", fails, got, want)
		}
		back := palettes[want].C(pixel.Back)
		if th := c.Theme().Background; th != back {
			t.Errorf("failed %v: the theme's background is %v, want %v", fails, th, back)
		}
		if px := tt.Image().RGBAAt(20, 15); px != (color.RGBA{back.R, back.G, back.B, 255}) {
			t.Errorf("failed %v: the window's background is %v, want %v", fails, px, back)
		}
	}
}

func TestDotDefaultsToTwo(t *testing.T) {
	alone(t, func() {
		pixel.Use(pixel.Settings{Palette: fixed(pixel.SpringDay)})
		if k := pixel.K(); k.Dot() != 2 || k.Locale() != pixel.En {
			t.Errorf("Dot = %v, Locale = %d, want 2 and En", k.Dot(), k.Locale())
		}
	})
}

func TestScopeOverridesAndRestores(t *testing.T) {
	outer, inner := ui.NewSignal(false), ui.NewSignal(false)
	var in, same, after pixel.Kit
	w := uitest.Open(t, 10, 10, uitest.Options{Palette: pixel.AutumnDay, Locale: pixel.Zh}, func() {
		pixel.Scope(pixel.Settings{Inert: outer.Get}, func() {
			pixel.Scope(pixel.Settings{Palette: fixed(pixel.SummerNight), Dot: 4, Inert: inner.Get}, func() { in = pixel.K() })
			same = pixel.K()
		})
		after = pixel.K()
	})
	if in.Palette().Peek() != pixel.SummerNight || in.Dot() != 4 {
		t.Fatalf("inside Scope: %s dot %v", in.Palette().Peek().Name, in.Dot())
	}
	if same.Palette().Peek() != pixel.AutumnDay || same.Dot() != 2 || in.Locale() != pixel.Zh {
		t.Fatal("unset fields did not keep the outer settings")
	}
	if after.Palette().Peek() != pixel.AutumnDay {
		t.Fatalf("after Scope: %s, want Autumn Day", after.Palette().Peek().Name)
	}
	for _, tc := range []struct{ outer, inner bool }{{true, false}, {false, true}, {false, false}} {
		outer.Set(tc.outer)
		uitest.Set(w, inner, tc.inner)
		if in.Inert().Peek() != (tc.outer || tc.inner) || same.Inert().Peek() != tc.outer || after.Inert().Peek() {
			t.Fatalf("%+v: inert inside %v, between %v, outside %v", tc, in.Inert().Peek(), same.Inert().Peek(), after.Inert().Peek())
		}
	}
}

func TestKWithoutUsePanics(t *testing.T) {
	panics(t, "pixel: Use was not called in this window", func() { ui.NewTester(func() { pixel.K() }, 10, 10) })
}

func TestInvalidSettingsPanic(t *testing.T) {
	use := func(set pixel.Settings) { ui.NewTester(func() { pixel.Use(set) }, 10, 10) }
	scope := func(set pixel.Settings) {
		uitest.Open(t, 10, 10, uitest.Options{}, func() {
			pixel.Scope(set, func() { pixel.Text("A", pixel.TextOptions{}) })
		})
	}
	panics(t, "pixel: Use requires non-nil Settings.Palette", func() { use(pixel.Settings{}) })
	for name, open := range map[string]func(pixel.Settings){"Use": use, "Scope": scope} {
		for want, set := range map[string]pixel.Settings{
			"Settings.Palette returned nil palette": {Palette: fixed(nil)},
			"invalid Settings.Dot 5 (0 to 4)":       {Palette: fixed(pixel.SpringDay), Dot: 5},
			"invalid Settings.Dot -1 (0 to 4)":      {Palette: fixed(pixel.SpringDay), Dot: -1},
			"invalid Settings.Locale 3 (0 to 2)":    {Palette: fixed(pixel.SpringDay), Locale: 3},
			"invalid Settings.Locale 255 (0 to 2)":  {Palette: fixed(pixel.SpringDay), Locale: 255},
		} {
			panics(t, "pixel: "+name+" "+want, func() { open(set) })
		}
	}
	inner := ui.NewSignal(pixel.SpringDay)
	w := uitest.Open(t, 10, 10, uitest.Options{}, func() {
		pixel.Scope(pixel.Settings{Palette: inner.Get}, func() { pixel.Text("A", pixel.TextOptions{}) })
	})
	for name, followed := range map[string]*ui.Signal[*pixel.Palette]{"Use": w.Palette, "Scope": inner} {
		panics(t, "pixel: "+name+" Settings.Palette returned nil palette", func() { uitest.Set(w, followed, nil) })
		uitest.Set(w, followed, pixel.WinterDay)
	}
}

func TestReduceMotionFollowsPreferenceAndSetting(t *testing.T) {
	still := ui.NewSignal(false)
	var out, in bool
	var k pixel.Kit
	w := uitest.Open(t, 20, 20, uitest.Options{}, func() {
		show := func(to *bool) {
			k := pixel.K()
			el := ui.Box().Style(s.Size(4, 4))
			el.Draw(func(p *ui.Painter, r ui.Rect) { *to = k.Canvas(p, r).Reduce() })
			k.Follow(el, nil)
		}
		show(&out)
		pixel.Scope(pixel.Settings{Reduce: still.Get}, func() { show(&in); k = pixel.K() })
	})
	want := func(what string, o, i bool) {
		t.Helper()
		if out != o || in != i || k.Reduce().Peek() != i {
			t.Fatalf("%s: outside %v, inside %v and %v", what, out, in, k.Reduce().Peek())
		}
	}
	want("by default", false, false)
	uitest.Set(w, still, true)
	want("set in a scope", false, true)
	still.Set(false)
	w.SetReduceMotion(true)
	w.Frame()
	want("as the desktop asks", true, true)
}

func TestValuesOfEveryKind(t *testing.T) {
	type name string
	str, num := ui.NewSignal("b"), ui.NewSignal(2.5)
	var strs []ui.Reader[string]
	var nums []ui.Reader[float64]
	var off, on ui.Reader[bool]
	w := uitest.Open(t, 10, 10, uitest.Options{}, func() {
		strs = []ui.Reader[string]{pixel.Str("a"), pixel.Str(name("a")), pixel.Str(str), pixel.Str(str.Get), pixel.Str(ui.NewMemo(str.Get))}
		nums = []ui.Reader[float64]{pixel.Num(2), pixel.Num(float32(1.5)), pixel.Num(num), pixel.Num(num.Get), pixel.Num(ui.NewMemo(num.Get))}
		off, on = pixel.Flag[bool](nil), pixel.Flag(func() bool { return str.Get() == "c" })
	})
	read := func() string {
		out := fmt.Sprint(off.Peek(), on.Peek())
		for _, r := range strs {
			out += " " + r.Peek()
		}
		for _, r := range nums {
			out += " " + fmt.Sprint(r.Peek())
		}
		return out
	}
	if got := read(); got != "false false a a b b b 2 1.5 2.5 2.5 2.5" {
		t.Fatal(got)
	}
	str.Set("c")
	uitest.Set(w, num, 4)
	if got := read(); got != "false true a a c c c 2 1.5 4 4 4" {
		t.Fatal(got)
	}
}

func TestFlagTakesEveryKindOfOption(t *testing.T) {
	art, slot := pixel.MustSprite("a"), ui.NewSignal(pixel.Ink)
	var none, fixed ui.Reader[*pixel.Sprite]
	var zero, follows ui.Reader[pixel.Slot]
	w := uitest.Open(t, 10, 10, uitest.Options{}, func() {
		none, fixed = pixel.Flag[*pixel.Sprite](nil), pixel.Flag(pixel.Fixed(art))
		zero, follows = pixel.Flag[pixel.Slot](nil), pixel.Flag(slot.Get)
	})
	if none.Peek() != nil || fixed.Peek() != art || zero.Peek() != 0 || follows.Peek() != pixel.Ink {
		t.Fatalf("nil %v and %v, fixed %v, followed %v", none.Peek(), zero.Peek(), fixed.Peek(), follows.Peek())
	}
	if uitest.Set(w, slot, pixel.Bad); follows.Peek() != pixel.Bad {
		t.Fatalf("a changed option reads %v", follows.Peek())
	}
}

func TestFixedKeepsItsValue(t *testing.T) {
	n := 3
	get := pixel.Fixed(n)
	if n = 4; get() != 3 {
		t.Fatalf("a fixed 3 became %d", get())
	}
	// Slices, which Go cannot compare, are fine too.
	if got := pixel.Fixed([]string{"a"})(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("a fixed slice reads %q", got)
	}
}
