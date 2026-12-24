package pixel_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func span(a, b int) *ui.TextInputRange { return &ui.TextInputRange{Start: a, End: b} }

func TestEditorSpeaksUTF16(t *testing.T) {
	h := openEdit(t, "a😀b", 200, pixel.EditorOptions{})
	h.Click("field")
	h.Key(0, ui.KeyEnd)
	in := h.TextInputState().Client
	if got := in.Selection().Range; got != *span(4, 4) {
		t.Fatalf("caret at %v", got)
	}
	if text, got := in.TextForRange(*span(1, 99)); text != "😀b" || got != *span(1, 4) {
		t.Fatalf("read %q at %v", text, got)
	}
	h.Key(ui.Shift, ui.KeyLeft)
	h.Key(ui.Shift, ui.KeyLeft)
	if got := in.Selection(); got.Range != *span(1, 4) || !got.Reversed {
		t.Fatalf("selection %v", got)
	}
	// An input method marks text again, then takes another.
	in.SetMarkedText(span(1, 3), "né", *span(2, 2))
	h.Frame()
	if r, ok := in.MarkedRange(); !ok || r != *span(1, 3) {
		t.Fatalf("marked %v %v", r, ok)
	}
	if text, _ := in.TextForRange(*span(0, 99)); text != "anéb" {
		t.Fatalf("composing shows %q", text)
	}
	h.want("ab")
	in.ReplaceText(nil, "你😀")
	h.want("a你😀b")
	in.ReplaceText(span(2, 4), "")
	h.want("a你b")
	if _, ok := in.MarkedRange(); ok {
		t.Fatal("still marked after the commit")
	}
}

func TestEditorTellsWhatIsSelectedInAComposition(t *testing.T) {
	const smile = '😀'
	for _, c := range []struct {
		name, mark string
		mask       rune
		chosen     [2]int
		want       *ui.TextInputRange
	}{
		// The caret starts at unit 4, masked 3 or 6.
		{"a part", "x😀yz", 0, [2]int{1, 4}, span(5, 8)},
		{"from the start", "nihao", 0, [2]int{0, 2}, span(4, 6)},
		{"a caret", "nihao", 0, [2]int{2, 2}, span(6, 6)},
		{"inside an emoji", "x😀yz", 0, [2]int{2, 4}, span(5, 8)},
		{"backward", "x😀yz", 0, [2]int{4, 1}, span(5, 8)},
		{"past the end", "x😀", 0, [2]int{1, 99}, span(5, 7)},
		{"before the start", "x😀", 0, [2]int{-5, 1}, span(4, 5)},
		{"under stars", "x😀yz", '★', [2]int{1, 4}, span(4, 6)},
		{"under emoji", "x😀yz", smile, [2]int{1, 4}, span(8, 12)},
	} {
		h := openEdit(t, "a😀b", 200, pixel.EditorOptions{Mask: func() rune { return c.mask }})
		h.Click("field")
		h.Key(0, ui.KeyEnd)
		in := h.TextInputState().Client
		in.SetMarkedText(nil, c.mark, *span(c.chosen[0], c.chosen[1]))
		h.Frame()
		if got := in.Selection(); got.Range != *c.want || got.Reversed {
			t.Errorf("%s: selection %v, want %v", c.name, got, *c.want)
		}
		// Only a caret is drawn, where the selection ends.
		before, _ := in.TextForRange(*span(0, c.want.End))
		all, _ := in.TextForRange(*span(0, 99))
		x, y, w, _ := h.Box("field")
		d, dots := h.Dots(), 0
		if n := d.Count(x+pixel.Measure(before), y+1, 1, 14, pixel.Ink); n != 14 {
			t.Errorf("%s: %d dots of the caret after %q", c.name, n, before)
		}
		for i := range pixel.Measure(all) {
			dots += d.Count(x+i, y+15, 1, 1, pixel.Accent)
		}
		if d.Count(x, y, w, 16, pixel.Accent) != dots || d.Count(x, y, w, 16, pixel.AccentInk) != 0 {
			t.Errorf("%s: more than a line under the composition", c.name)
		}
		in.UnmarkText()
		if got := in.Selection().Range; got.Start != got.End {
			t.Errorf("%s: selection %v after the composition", c.name, got)
		}
	}
}

func TestEditorCommitsWhatWasComposed(t *testing.T) {
	value, other := ui.NewSignal("ab"), ui.NewSignal("")
	changes := 0
	w := uitest.Open(t, 300, 100, uitest.Options{}, func() {
		ui.Column().Children(func() {
			pixel.Editor(value, pixel.EditorOptions{Label: "one", MaxLength: 6}).OnChange(func() { changes++ })
			pixel.Editor(other, pixel.EditorOptions{Label: "two"})
		})
	})
	w.Click("one")
	w.Key(0, ui.KeyEnd)
	w.Compose("ni", 2)
	w.Click("two")
	if value.Peek() != "abni" || changes != 1 {
		t.Fatalf("leaving kept %q in %d changes", value.Peek(), changes)
	}
	w.Click("one")
	w.Key(0, ui.KeyEnd)
	w.Compose("hao", 3)
	w.ClickAt(ui.Point{X: 1, Y: 8})
	if value.Peek() != "abniha" {
		t.Fatalf("a press kept %q, want it within MaxLength", value.Peek())
	}
	// GTK ends the composition, then replaces its range.
	uitest.Set(w, value, "")
	in := w.TextInputState().Client
	in.SetMarkedText(nil, "ni", *span(2, 2))
	in.UnmarkText()
	in.ReplaceText(span(0, 2), "你")
	if value.Peek() != "你" {
		t.Fatalf("ended, then committed: %q", value.Peek())
	}
}

func TestEditorPlacesTheInputMethod(t *testing.T) {
	h := openEdit(t, "abcd efgh", float32(pixel.Measure("abcd ")*2), pixel.EditorOptions{Multiline: true})
	h.Click("field")
	in := h.TextInputState().Client
	r := h.Find("field")
	box, got, ok := in.BoundsForRange(*span(6, 8))
	if !ok || got != *span(6, 8) || float32(box.X) != r.X+float32(2*pixel.Measure("e")) || float32(box.Y) != r.Y+32 ||
		float32(box.W) != float32(2*pixel.Measure("fg")) || box.H != 32 {
		t.Fatalf("fg at %v for %v, %v", box, got, ok)
	}
	if i, ok := in.IndexForPoint(box.X+1, box.Y+1); !ok || i != 6 {
		t.Fatalf("the point of f is %d", i)
	}
	if _, got, _ := in.BoundsForRange(*span(0, 9)); got != *span(0, 4) {
		t.Fatalf("two lines answer with %v, want the first", got)
	}
	one := openEdit(t, "a long line that cannot fit", 40, pixel.EditorOptions{})
	one.Click("field")
	one.Key(0, ui.KeyEnd)
	if _, _, ok := one.TextInputState().Client.BoundsForRange(*span(0, 1)); ok {
		t.Fatal("text scrolled out of view has a box")
	}
}

func TestEditorMaskTellsNobody(t *testing.T) {
	h := openEdit(t, "secret", 200, pixel.EditorOptions{Mask: stars, Placeholder: "Password"})
	h.UseScreenReader()
	h.Click("field")
	h.Key(ui.Cmd, ui.KeyA)
	a, ok := h.AccessNamed("field")
	if !ok || a.Value != "" {
		t.Fatalf("a screen reader reads %q", a.Value)
	}
	if text, _ := h.TextInputState().Client.TextForRange(*span(0, 99)); text != "★★★★★★" {
		t.Fatalf("an input method reads %q", text)
	}
	plain := openEdit(t, "open", 200, pixel.EditorOptions{})
	plain.UseScreenReader()
	plain.Frame()
	if a, _ := plain.AccessNamed("field"); a.Value != "open" {
		t.Fatalf("an open field reads as %q", a.Value)
	}
}

func TestEditorMaskFollows(t *testing.T) {
	shown := ui.NewSignal(false)
	h := openEdit(t, "secret", 200, pixel.EditorOptions{Mask: func() rune {
		if shown.Get() {
			return 0
		}
		return '★'
	}})
	h.UseScreenReader()
	h.Click("field")
	h.Key(0, ui.KeyHome)
	h.Type("X")
	x, y, w, _ := h.Box("field")
	ink := func() int { return h.Dots().Count(x+2, y, w-2, 16, pixel.Ink) }
	reads := func(want string) {
		t.Helper()
		if a, _ := h.AccessNamed("field"); a.Value != want {
			t.Fatalf("a screen reader reads %q, want %q", a.Value, want)
		}
	}
	reads("")
	masked := ink()
	uitest.Set(h.Window, shown, true)
	if ink() == masked {
		t.Fatal("the text was not shown in the same frame")
	}
	reads("Xsecret")
	h.Type("Y")
	h.want("XYsecret")
	h.Key(ui.Cmd, ui.KeyZ)
	h.Key(ui.Cmd, ui.KeyZ)
	h.want("secret")
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != "secret" {
		t.Fatalf("a shown text copied as %q", h.Clipboard())
	}
	h.SetClipboard("")
	// The copy lands before the frame that hides it.
	shown.Set(false)
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != "" {
		t.Fatalf("hidden again, it copied %q", h.Clipboard())
	}
	reads("")
	h.Key(0, ui.KeyHome)
	if ink() == 0 || h.changes != 4 {
		t.Fatalf("%d dots, %d changes", ink(), h.changes)
	}
}

func TestEditorMaskWrapsAgain(t *testing.T) {
	const text = "iiii iiii iiii"
	mask := ui.NewSignal('★')
	h := openEdit(t, text, float32(2*pixel.Measure(text)+2), pixel.EditorOptions{Multiline: true, Mask: mask.Get})
	if r := h.Find("field"); r.H <= 32 {
		t.Fatalf("masked, the field is %v high", r.H)
	}
	uitest.Set(h.Window, mask, 0)
	if r := h.Find("field"); r.H != 32 {
		t.Fatalf("shown, the field is %v high, want one line", r.H)
	}
}

func TestEditorHearsARefusal(t *testing.T) {
	value, refused := ui.NewSignal("ab"), 0
	w := uitest.Open(t, 300, 100, uitest.Options{}, func() {
		pixel.Editor(value, pixel.EditorOptions{Label: "field"}).OnChange(func() {
			if value.Peek() == "abc" {
				value.Set("ab")
				refused++
			}
		})
	})
	w.Click("field")
	w.Key(0, ui.KeyEnd)
	w.Type("c")
	if text, _ := w.TextInputState().Client.TextForRange(*span(0, 9)); text != "ab" || refused != 1 {
		t.Fatalf("refused %d times, the field still shows %q", refused, text)
	}
	w.Type("d")
	if value.Peek() != "abd" {
		t.Fatalf("after the refusal: %q", value.Peek())
	}
}

func TestEditorKeyAfterTheCallersOwn(t *testing.T) {
	value := ui.NewSignal("help")
	w := uitest.Open(t, 300, 100, uitest.Options{}, func() {
		pixel.Editor(value, pixel.EditorOptions{Label: "field"}).OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyBackspace {
				value.Set("new")
			}
			return ev.Key == ui.KeyUp
		})
	})
	w.Click("field")
	w.Key(0, ui.KeyBackspace)
	if value.Peek() != "ne" {
		t.Fatalf("the key erased from the old text: %q", value.Peek())
	}
	w.Key(0, ui.KeyUp)
	w.Type("w")
	if value.Peek() != "new" {
		t.Fatalf("the caller's Up moved the caret: %q", value.Peek())
	}
}

func TestEditorWrapsInTheFrameItIsGivenRoom(t *testing.T) {
	const text = "像素风格组件库，每个点都经过认真摆放，在限制中创造丰富。"
	value, width := ui.NewSignal(text), ui.NewSignal(float32(200))
	w := uitest.Open(t, 400, 800, uitest.Options{}, func() {
		ui.Row().Style(s.Width(width)).Children(func() {
			ui.Box().Style(s.Width(40), s.Height(10))
			pixel.Editor(value, pixel.EditorOptions{Label: "field", Multiline: true}).Style(s.Grow(1), s.MinWidth(0))
		})
	})
	for _, room := range []float32{200, 100, 300, 200} {
		uitest.Set(w, width, room)
		r := w.Find("field")
		if want := float32(len(pixel.Lines(text, int(room-40)/2-1)) * 32); r.W != room-40 || r.H != want {
			t.Fatalf("room %v: field %v, want %v high", room, r, want)
		}
	}
	uitest.Set(w, value, "")
	if r := w.Find("field"); r.H != 32 {
		t.Fatalf("emptied, the field is %v high", r.H)
	}
}

func TestEditorScrollsItsCaretIntoView(t *testing.T) {
	value, scroll := ui.NewSignal("1\n2\n3\n4\n5\n6"), ui.NewScrollState()
	w := uitest.Open(t, 300, 100, uitest.Options{}, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Height(64)).Children(func() {
			pixel.Editor(value, pixel.EditorOptions{Label: "field", Multiline: true}).Style(s.NoShrink(true))
		})
	})
	at := func(want float32) {
		t.Helper()
		// The scroll of a new line follows its layout.
		w.Frame()
		if y := ui.Untrack(scroll.Y); y != want {
			t.Fatalf("scrolled to %v, want %v", y, want)
		}
	}
	at(0)
	w.ClickAt(ui.Point{X: 2, Y: 8})
	at(0)
	w.Key(ui.Ctrl, ui.KeyEnd)
	at(4 * 32)
	w.Key(0, ui.KeyEnter)
	at(5 * 32)
	w.Key(0, ui.KeyUp)
	at(5 * 32)
	w.Key(0, ui.KeyUp)
	at(4 * 32)
	w.Key(ui.Ctrl, ui.KeyHome)
	at(0)
}

func TestEditorLeavesBrokenTextUntilAnEdit(t *testing.T) {
	h := openEdit(t, "a\xffb", 200, pixel.EditorOptions{})
	h.Click("field")
	h.Key(0, ui.KeyEnd)
	h.Key(0, ui.KeyLeft)
	if h.want("a\xffb"); h.changes != 0 {
		t.Fatalf("moving the caret reported %d changes", h.changes)
	}
	h.Type("c")
	h.want("a\uFFFDcb")
}

func TestEditorShowsItsCaretByTab(t *testing.T) {
	value, other := ui.NewSignal(""), ui.NewSignal("")
	w := uitest.Open(t, 300, 100, uitest.Options{}, func() {
		ui.Column().Children(func() {
			pixel.Editor(value, pixel.EditorOptions{Label: "one"})
			pixel.Editor(other, pixel.EditorOptions{Label: "two"})
		})
	})
	for i, want := range [][2]int{{0, 0}, {14, 0}, {0, 14}} {
		d := w.Dots()
		if got := [2]int{d.Count(0, 0, 1, 16, pixel.Ink), d.Count(0, 16, 1, 16, pixel.Ink)}; got != want {
			t.Fatalf("after %d tabs the carets are %v dots, want %v", i, got, want)
		}
		w.Key(0, ui.KeyTab)
	}
}

func TestEditorShowsItsPlaceholderWhileEmpty(t *testing.T) {
	h := openEdit(t, "", 200, pixel.EditorOptions{Placeholder: "Name"})
	h.UseScreenReader()
	h.Frame()
	x, y, w, _ := h.Box("field")
	if h.Dots().Count(x, y, w, 16, pixel.Faint) == 0 {
		t.Fatal("no placeholder drawn")
	}
	if a, _ := h.AccessNamed("field"); a.Placeholder != "Name" {
		t.Fatalf("a screen reader reads the placeholder %q", a.Placeholder)
	}
	h.Click("field")
	h.Type("x")
	if h.Dots().Count(x, y, w, 16, pixel.Faint) != 0 {
		t.Fatal("the placeholder stays under the text")
	}
}

func TestEditorUndoesACompositionWhole(t *testing.T) {
	h := openEdit(t, "ab", 200, pixel.EditorOptions{})
	h.Click("field")
	h.Key(0, ui.KeyEnd)
	in := h.TextInputState().Client
	// macOS names the marked range as the one to replace.
	in.SetMarkedText(nil, "ni", *span(2, 2))
	in.SetMarkedText(span(2, 4), "nih", *span(3, 3))
	h.want("ab")
	in.ReplaceText(span(2, 5), "你")
	h.want("ab你")
	if h.changes != 1 {
		t.Fatalf("one composition reported %d changes", h.changes)
	}
	h.Key(ui.Cmd, ui.KeyZ)
	h.want("ab")
}

func TestEditorKeepsACompositionAVeilEnds(t *testing.T) {
	value, busy, changes := ui.NewSignal("ab"), ui.NewSignal(false), 0
	w := uitest.Open(t, 300, 100, uitest.Options{}, func() {
		pixel.Editor(value, pixel.EditorOptions{Label: "field"}).Disabled(busy).OnChange(func() { changes++ })
		ui.Shortcut(ui.Cmd, ui.KeyS, func() { busy.Set(true) })
		ui.Shortcut(ui.Cmd, ui.KeyL, func() {
			// The veil falls first, before the value is told.
			busy.Set(true)
			value.Set("server")
		})
	})
	compose := func(key ui.Key) {
		uitest.Set(w, busy, false)
		w.Click("field")
		w.Key(0, ui.KeyEnd)
		w.Compose("ni", 2)
		w.Key(ui.Cmd, key)
	}
	compose(ui.KeyS)
	if value.Peek() != "abni" || changes != 1 {
		t.Fatalf("the veil left %q after %d changes", value.Peek(), changes)
	}
	compose(ui.KeyL)
	if value.Peek() != "server" || changes != 1 {
		t.Fatalf("the caller's write became %q after %d changes", value.Peek(), changes)
	}
}

func TestEditorHidesWhileItsMaskPends(t *testing.T) {
	for _, then := range []rune{0, '*'} {
		var source *ui.AsyncSource[rune]
		value := ui.NewSignal("secret")
		w := uitest.Open(t, 320, 60, uitest.Options{}, func() {
			var mask *ui.Async[rune]
			mask, source = ui.NewAsyncSource[rune]()
			pixel.Editor(value, pixel.EditorOptions{Label: "field", Mask: mask.Get})
		})
		w.UseScreenReader()
		w.Click("field")
		// gives is what the field tells, types and copies.
		gives := func() (told, typed, copied string) {
			t.Helper()
			w.Key(ui.Cmd, ui.KeyA)
			w.Key(ui.Cmd, ui.KeyC)
			a, ok := w.AccessNamed("field")
			if !ok {
				t.Fatal("no field to read")
			}
			typed, _ = w.TextInputState().Client.TextForRange(*span(0, 99))
			return a.Value, typed, w.Clipboard()
		}
		if told, typed, copied := gives(); told != "" || strings.ContainsAny(typed, "secret") || copied != "" {
			t.Errorf("pending, it tells %q, types %q, copies %q", told, typed, copied)
		}
		if w.Key(ui.Cmd, ui.KeyX); value.Peek() != "secret" || w.Clipboard() != "" {
			t.Errorf("pending, a cut left %q and copied %q", value.Peek(), w.Clipboard())
		}
		source.Resolve(then)
		w.Frame()
		want := [3]string{"", "******", ""}
		if then == 0 {
			want = [3]string{"secret", "secret", "secret"}
		}
		if told, typed, copied := gives(); [3]string{told, typed, copied} != want {
			t.Errorf("mask %q: it tells %q, types %q, copies %q", then, told, typed, copied)
		}
	}
}
