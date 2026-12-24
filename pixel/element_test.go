package pixel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestSpriteLettersMatchSlots(t *testing.T) {
	sp := pixel.MustSprite("kbflsenwaAigyrcm")
	d := canvas(t, 16, 1, func(g pixel.Canvas) { g.Sprite(0, 0, sp, 0, pixel.Ink, 1) })
	for i := range 16 {
		if got := d.At(i, 0); got != pixel.Slot(i) {
			t.Fatalf("letter %d drew slot %d", i, got)
		}
	}
}

func TestSilhouetteKeepsShapeInOneSlot(t *testing.T) {
	sp := pixel.MustSprite("#a.g")
	d := canvas(t, 8, 2, func(g pixel.Canvas) { g.Silhouette(0, 0, sp, 0, pixel.Shade, 2) })
	if d.Count(0, 0, 4, 2, pixel.Shade) != 8 || d.Count(4, 0, 2, 2, pixel.Back) != 4 || d.Count(6, 0, 2, 2, pixel.Shade) != 4 {
		t.Fatal("Silhouette must fill the shape, scaled, in one slot")
	}
}

func TestSpriteFramesMirrorScale(t *testing.T) {
	sp := pixel.MustSprite(`
		#a.
		..g

		.r.
		.r.
	`)
	if sp.W != 3 || sp.H != 2 || sp.Frames() != 2 {
		t.Fatalf("sprite %d×%d with %d frames", sp.W, sp.H, sp.Frames())
	}
	d := canvas(t, 6, 4, func(g pixel.Canvas) {
		g.Sprite(0, 0, sp, 0, pixel.Magic, 1)
		g.Sprite(3, 0, sp, 3, pixel.Ink, 1)
		g.Sprite(0, 2, sp.Mirror(), 0, pixel.Magic, 1)
	})
	checks := map[[2]int]pixel.Slot{
		{0, 0}: pixel.Magic, {1, 0}: pixel.Accent, {2, 0}: pixel.Back, {2, 1}: pixel.Good,
		{4, 0}: pixel.Bad, {4, 1}: pixel.Bad, {3, 0}: pixel.Back,
		{2, 2}: pixel.Magic, {1, 2}: pixel.Accent, {0, 3}: pixel.Good,
	}
	for p, want := range checks {
		if got := d.At(p[0], p[1]); got != want {
			t.Fatalf("dot %v = %d, want %d", p, got, want)
		}
	}
	big := canvas(t, 6, 4, func(g pixel.Canvas) { g.Sprite(0, 0, sp, 0, pixel.Magic, 2) })
	if big.Count(0, 0, 2, 2, pixel.Magic) != 4 || big.Count(2, 0, 2, 2, pixel.Accent) != 4 {
		t.Fatal("scale 2 must fill 2×2 dots per art pixel")
	}
	for want, art := range map[string]string{`pixel: sprite row "abc" is not 2 wide`: "ab\nabc", "pixel: sprite character 'z'": "az", "pixel: empty sprite": "  ", "pixel: sprite frames of 1 and 2 rows": "aa\n\naa\naa"} {
		panics(t, want, func() { pixel.MustSprite(art) })
	}
}

func TestWrapFollowsSameFrameResize(t *testing.T) {
	const text = "像素风格组件库，每个点都经过认真摆放，在限制中创造丰富。"
	width := ui.NewSignal(float32(120))
	w := uitest.Open(t, 400, 800, uitest.Options{}, func() {
		ui.Column().Style(s.Width(width)).Children(func() { pixel.Text(text, pixel.TextOptions{Wrap: true}) })
	})
	for _, room := range []float32{120, 60, 200, 120} {
		uitest.Set(w, width, room)
		if got, want := w.Find(text).H, float32(len(pixel.Lines(text, int(room/2)))*16*2); got != want {
			t.Fatalf("width %v: text height %v, want %v", room, got, want)
		}
	}
}

func TestTextElement(t *testing.T) {
	const long = "像素风格组件库，每个点都经过认真摆放。"
	w := uitest.Open(t, 400, 400, uitest.Options{}, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			pixel.Text("HELLO", pixel.TextOptions{Scale: 2})
			ui.Column().Style(s.Width(120)).Children(func() { pixel.Text(long, pixel.TextOptions{Wrap: true}) })
			pixel.Text("one\ntwo\nthree", pixel.TextOptions{MaxLines: 2})
			ui.Row().Children(func() { pixel.Text("fits", pixel.TextOptions{Wrap: true}) })
		})
	})
	if r, want := w.Find("HELLO"), float32(pixel.Measure("HELLO")*2*2); r.W != want || r.H != 2*16*2 {
		t.Fatalf("HELLO box %v, want %v×64", r, want)
	}
	if r, lines := w.Find(long), len(pixel.Lines(long, 60)); r.H != float32(lines*16*2) || lines < 3 {
		t.Fatalf("wrapped box %v, want %d lines", r, lines)
	}
	if r := w.Find("one\ntwo\nthree"); r.H != 2*16*2 {
		t.Fatalf("MaxLines box height %v, want 64", r.H)
	}
	if r := w.Find("fits"); r.W != float32(pixel.Measure("fits")*2) || r.H != 32 {
		t.Fatalf("a wrapping text with room is %v", r)
	}
	if a, _ := w.AccessNamed("HELLO"); a.Role != ui.RoleText {
		t.Fatalf("role %v", a.Role)
	}
}

func TestTextChecksItsOptionsInTheBody(t *testing.T) {
	for _, tc := range []struct {
		o    pixel.TextOptions
		want string
	}{
		{pixel.TextOptions{MaxLines: -1}, `pixel: Text "Title" invalid MaxLines -1 (>=0; 0 means unlimited)`},
		{pixel.TextOptions{Scale: 9}, `pixel: Text "Title" invalid Scale 9 (must be 1..4)`},
		{pixel.TextOptions{Scale: -1}, `pixel: Text "Title" invalid Scale -1 (must be 1..4)`},
		{pixel.TextOptions{Slot: pixel.Slots}, `pixel: Text "Title" invalid Slot 16 (0 to 15)`},
		{pixel.TextOptions{Slot: 255}, `pixel: Text "Title" invalid Slot 255 (0 to 15)`},
	} {
		var got any
		// Hidden, it is never measured nor drawn.
		uitest.Open(t, 100, 40, uitest.Options{}, func() {
			ui.Box().Hidden(true).Children(func() {
				defer func() { got = recover() }()
				pixel.Text("Title", tc.o)
			})
		})
		if got != tc.want {
			t.Errorf("the body panics %v, want %q", got, tc.want)
		}
	}
}

func TestTextChecksWhatPickReturns(t *testing.T) {
	const want = `pixel: Text "Title" Pick returned invalid slot 16 (0 to 15)`
	open := func(slot *ui.Signal[pixel.Slot]) *uitest.Window {
		// Hidden, it is never measured nor drawn.
		return uitest.Open(t, 100, 40, uitest.Options{}, func() {
			ui.Box().Hidden(true).Children(func() {
				pixel.Text("Title", pixel.TextOptions{Pick: func(p *pixel.Palette) pixel.Slot {
					if p.Night {
						return pixel.Slots
					}
					return slot.Get()
				}})
			})
		})
	}
	panics(t, want, func() { open(ui.NewSignal[pixel.Slot](pixel.Slots)) })
	slot := ui.NewSignal(pixel.Magic)
	w := open(slot)
	panics(t, want, func() { uitest.Set(w, slot, pixel.Slots) })
	uitest.Set(w, slot, pixel.Ink)
	panics(t, want, func() { uitest.Set(w, w.Palette, pixel.SpringNight) })
	uitest.Set(w, w.Palette, pixel.SpringDay)
}

func TestTextFollowsItsValueAndSlot(t *testing.T) {
	text, bad := ui.NewSignal("III"), ui.NewSignal(false)
	w := uitest.Open(t, 200, 100, uitest.Options{}, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			pixel.Text(text, pixel.TextOptions{Pick: func(p *pixel.Palette) pixel.Slot {
				switch {
				case bad.Get():
					return pixel.Bad
				case p.Night:
					return pixel.Info
				}
				return pixel.Good
			}})
		})
	})
	inks := func(want pixel.Slot) {
		t.Helper()
		d, box := w.Dots(), w.Find(text.Peek())
		if box.W != float32(2*pixel.Measure(text.Peek())) || d.Count(0, 0, 60, 16, want) == 0 || d.Count(0, 0, 60, 16, want)+d.Count(0, 0, 60, 16, pixel.Back) != 60*16 {
			t.Fatalf("%q in %v is not all %v", text.Peek(), box, want)
		}
	}
	inks(pixel.Good)
	uitest.Set(w, w.Palette, pixel.WinterNight)
	inks(pixel.Info)
	uitest.Set(w, bad, true)
	inks(pixel.Bad)
	uitest.Set(w, text, "WWWWW")
	inks(pixel.Bad)
	// As wide as before, the new text still paints.
	uitest.Set(w, text, "圆圆")
	was := w.Dots().Count(0, 0, 60, 16, pixel.Bad)
	if pixel.Measure("圆圆") != pixel.Measure("一一") {
		t.Fatal("the two texts must be equally wide")
	}
	uitest.Set(w, text, "一一")
	if n := w.Dots().Count(0, 0, 60, 16, pixel.Bad); n >= was {
		t.Fatalf("%d dots of ink after %d: the old text stayed", n, was)
	}
}

// block is a control that shows its whole state.
func block(label string, st *pixel.State, onClick func()) ui.Element {
	k := pixel.K()
	el := pixel.Shell(ui.ButtonBase().Label(label)).Style(s.Size(k.D(12), s.Length(k.D(8)))).OnClick(onClick)
	k.Follow(el, nil)
	return el.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		*st = g.State(el)
		g.Rect(0, 0, 12, 8, pixel.Accent)
		g.Finish(*st)
	})
}

func TestShellKeepsLookAndBehavior(t *testing.T) {
	off, clicks, st := ui.NewSignal(false), 0, pixel.State{}
	w := uitest.Open(t, 100, 100, uitest.Options{Palette: pixel.SummerDay}, func() {
		k := pixel.K()
		ui.Box().Style(s.Size(k.D(16), s.Length(k.D(4))))
		ui.Row().Children(func() {
			ui.Box().Style(s.Size(k.D(16), s.Length(k.D(8))))
			block("go", &st, func() { clicks++ }).Disabled(off)
		})
	})
	at := ui.Point{X: 40, Y: 16}
	w.Press(at, 0)
	if !st.Press || !st.Hover {
		t.Fatalf("held: state %+v", st)
	}
	w.Release(at)
	if clicks != 1 || st.Press {
		t.Fatalf("enabled shell: %d clicks, state %+v", clicks, st)
	}
	w.Key(0, ui.KeyTab)
	if !st.Focus {
		t.Fatal("Tab did not give the base visible focus")
	}
	d := w.Dots()
	if d.At(14, 2) != pixel.Accent || d.At(15, 2) != pixel.Back || d.At(29, 13) != pixel.Accent {
		t.Fatal("focus ring dots missing around the shell")
	}
	if d.Count(3, 5, 12, 6, pixel.Edge) == 0 || d.Count(3, 5, 12, 6, pixel.Lit) == 0 {
		t.Fatal("hand cursor missing left of the shell")
	}
	uitest.Set(w, off, true)
	w.ClickAt(at)
	w.Key(0, ui.KeyEnter)
	if clicks != 1 || !st.Disabled || st.Focus {
		t.Fatalf("disabled: clicks %d, state %+v", clicks, st)
	}
	d = w.Dots()
	if a, f := d.Count(16, 4, 12, 8, pixel.Accent), d.Count(16, 4, 12, 8, pixel.Face); a != 48 || f != 48 {
		t.Fatalf("disabled: %d dots at full color, %d dithered", a, f)
	}
}

func TestInertKeepsTheLookAndParksTheFocus(t *testing.T) {
	busy, clicks := ui.NewSignal(false), 0
	var in, out pixel.State
	w := uitest.Open(t, 100, 100, uitest.Options{}, func() {
		ui.Column().Disabled(busy).Children(func() {
			pixel.Scope(pixel.Settings{Inert: busy.Get}, func() { block("in", &in, func() { clicks++ }) })
		})
		block("out", &out, func() {})
	})
	w.Key(0, ui.KeyTab)
	uitest.Set(w, busy, true)
	w.Key(0, ui.KeyEnter)
	if d := w.Dots(); clicks != 0 || in.Disabled || w.Focused("in") || d.Count(0, 0, 12, 8, pixel.Accent) != 96 {
		t.Fatalf("under the veil: %d clicks, state %+v", clicks, in)
	}
	uitest.Set(w, busy, false)
	if !w.Focused("in") {
		t.Fatal("the focus did not come back")
	}
	uitest.Set(w, busy, true)
	if err := w.Focus("out"); err != nil {
		t.Fatal(err)
	}
	uitest.Set(w, busy, false)
	if !w.Focused("out") {
		t.Fatal("Park took the focus from another control")
	}
}

func TestParkForACallersDisabled(t *testing.T) {
	for _, first := range []bool{true, false} {
		off, st := ui.NewSignal(false), pixel.State{}
		w := uitest.Open(t, 100, 100, uitest.Options{}, func() {
			el := block("a", &st, func() {})
			if first {
				pixel.Park(el, off.Get)
			}
			el.Disabled(off)
			if !first {
				pixel.Park(el, off.Get)
			}
		})
		w.Key(0, ui.KeyTab)
		uitest.Set(w, off, true)
		if w.Focused("a") {
			t.Fatalf("Park first %v: a disabled control holds the focus", first)
		}
		uitest.Set(w, off, false)
		if !w.Focused("a") {
			t.Fatalf("Park first %v: the focus did not come back", first)
		}
	}
}

func TestParkInADialog(t *testing.T) {
	open, off, behind, st := ui.NewSignal(false), ui.NewSignal(false), 0, pixel.State{}
	w := uitest.Open(t, 300, 200, uitest.Options{}, func() {
		block("open", &st, func() { open.Set(true) })
		ui.Shortcut(0, ui.KeyR, func() { behind++ })
		pixel.DialogBase(open, func(_, panel ui.Element) {
			panel.Label("panel")
			pixel.Park(block("in", &st, func() {}).Disabled(off), off.Get)
			block("next", &st, func() {})
		})
	})
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyEnter)
	if !w.Focused("in") {
		t.Fatal("the first control did not take the focus")
	}
	uitest.Set(w, off, true)
	w.Key(0, ui.KeyR)
	if w.Focused("in") || behind != 0 {
		t.Fatalf("turned off: focused %v, %d keys behind", w.Focused("in"), behind)
	}
	uitest.Set(w, off, false)
	if !w.Focused("in") {
		t.Fatal("the focus did not come back in the dialog")
	}
	uitest.Set(w, off, true)
	w.Key(0, ui.KeyTab)
	uitest.Set(w, off, false)
	if !w.Focused("next") {
		t.Fatal("Park took the focus from the dialog's other control")
	}
	w.Key(0, ui.KeyEscape)
	if open.Peek() || !w.Focused("open") {
		t.Fatal("the opener did not get the focus back")
	}
}

func TestDismissedNeedsASignal(t *testing.T) {
	panics(t, "pixel: Dismissed requires non-nil open signal", func() {
		ui.NewTester(func() { pixel.Dismissed(nil, nil) }, 10, 10)
	})
}

func TestDismissedTellsTheUsersClosing(t *testing.T) {
	open, closed, refuse, st := ui.NewSignal(false), 0, false, pixel.State{}
	w := uitest.Open(t, 300, 200, uitest.Options{}, func() {
		pixel.DialogBase(pixel.Dismissed(open, func() {
			closed++
			if refuse {
				open.Set(true)
			}
		}), func(_, panel ui.Element) {
			panel.Label("panel")
			block("done", &st, func() { open.Set(false) })
		})
	})
	step := func(what string, shown bool, closes int) {
		t.Helper()
		if w.Shows("panel") != shown || open.Peek() != shown || closed != closes {
			t.Fatalf("%s: shown %v, open %v, %d closes", what, w.Shows("panel"), open.Peek(), closed)
		}
	}
	uitest.Set(w, open, true)
	step("opened", true, 0)
	w.Click("done")
	step("an action", false, 0)
	uitest.Set(w, open, true)
	w.Key(0, ui.KeyEscape)
	step("Escape", false, 1)
	refuse = true
	uitest.Set(w, open, true)
	w.Key(0, ui.KeyEscape)
	step("refused", true, 2)
	uitest.Set(w, open, false)
	step("closed by the app", false, 2)
}

func TestVeilAnchorsAcrossElements(t *testing.T) {
	d := uitest.Open(t, 14, 6, uitest.Options{}, func() {
		k := pixel.K()
		ui.Box().Style(s.Size(k.D(1), s.Length(k.D(1))))
		ui.Row().Children(func() {
			ui.Box().Style(s.Size(k.D(3), s.Length(k.D(2))))
			ui.Box().Style(s.Size(k.D(4), s.Length(k.D(2)))).Draw(func(p *ui.Painter, r ui.Rect) {
				k.Canvas(p, r).Checker(0, 0, 4, 2, pixel.Ink)
			})
		})
	}).Dots()
	if d.At(3, 1) != pixel.Ink || d.At(4, 1) != pixel.Back || d.At(3, 2) != pixel.Back || d.At(4, 2) != pixel.Ink {
		t.Fatal("checker phase follows the element, not the window")
	}
}
