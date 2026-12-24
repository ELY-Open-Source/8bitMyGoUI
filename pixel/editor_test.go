package pixel_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type editTest struct {
	*uitest.Window
	t       *testing.T
	value   *ui.Signal[string]
	off     *ui.Signal[bool]
	changes int
	sent    []string
}

// openEdit shows an editor labeled "field", width DIPs wide.
func openEdit(t *testing.T, v string, width float32, o pixel.EditorOptions) *editTest {
	t.Helper()
	h := &editTest{t: t, value: ui.NewSignal(v), off: ui.NewSignal(false)}
	o.Label = "field"
	o.OnSubmit = func(text string) { h.sent = append(h.sent, text) }
	h.Window = uitest.Open(t, 320, 200, uitest.Options{}, func() {
		ui.Column().Style(s.Width(width+8), s.Padding(4)).Children(func() {
			pixel.Editor(h.value, o).Disabled(h.off).OnChange(func() { h.changes++ })
		})
	})
	return h
}

func stars() rune { return '★' }

func (h *editTest) want(v string) {
	h.t.Helper()
	if h.value.Peek() != v {
		h.t.Fatalf("value %q, want %q", h.value.Peek(), v)
	}
}

// line is the caret's line in the field.
func (h *editTest) line() int {
	h.t.Helper()
	caret, ok := h.TextCaret()
	if !ok {
		h.t.Fatal("the field has no caret")
	}
	return int(caret.Y-h.Find("field").Y) / (2 * pixel.LineHeight)
}

func TestEditorTypingAndKeys(t *testing.T) {
	h := openEdit(t, "", 200, pixel.EditorOptions{})
	h.Click("field")
	h.Type("hello")
	h.want("hello")
	if h.changes != 1 {
		t.Fatalf("typing once reported %d changes", h.changes)
	}
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyLeft)
	if h.changes != 1 {
		t.Fatal("moving the caret reported a change")
	}
	h.Type("X")
	h.want("helXlo")
	h.Key(0, ui.KeyBackspace)
	h.Key(0, ui.KeyDelete)
	h.want("helo")
	h.Key(0, ui.KeyHome)
	h.Type("<")
	h.Key(0, ui.KeyEnd)
	h.Type(">")
	h.want("<helo>")
	h.Key(ui.Shift, ui.KeyLeft)
	h.Key(ui.Shift, ui.KeyLeft)
	h.Type("!")
	h.want("<hel!")
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(h.sent, []string{"<hel!"}) {
		t.Fatalf("Enter submitted %q", h.sent)
	}
	h.want("<hel!")
}

func TestEditorWordsClipboardUndo(t *testing.T) {
	h := openEdit(t, "foo bar baz", 200, pixel.EditorOptions{})
	h.Click("field")
	h.Key(0, ui.KeyEnd)
	h.Key(ui.Alt, ui.KeyLeft)
	h.Type("X")
	h.want("foo bar Xbaz")
	h.Key(ui.Cmd, ui.KeyZ)
	h.want("foo bar baz")
	h.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	h.want("foo bar Xbaz")
	h.Key(ui.Alt, ui.KeyBackspace)
	h.want("foo bar baz")
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != "foo bar baz" {
		t.Fatalf("clipboard %q", h.Clipboard())
	}
	h.Key(0, ui.KeyRight)
	h.Key(ui.Cmd, ui.KeyV)
	h.want("foo bar bazfoo bar baz")
	h.Command("selectAll")
	h.Command("cut")
	h.want("")
	if h.Clipboard() != "foo bar bazfoo bar baz" {
		t.Fatalf("cut put %q on the clipboard", h.Clipboard())
	}
	h.SetClipboard("a\tb\nc")
	h.Command("paste")
	h.want("a b c")
	h.Command("undo")
	h.want("")
	h.Command("redo")
	h.want("a b c")
	h.Command("selectAll")
	h.Command("delete")
	h.want("")
}

func TestEditorMultiline(t *testing.T) {
	h := openEdit(t, "ab\ncd", 200, pixel.EditorOptions{Multiline: true})
	h.Click("field")
	h.Key(ui.Ctrl, ui.KeyEnd)
	h.Key(0, ui.KeyUp)
	h.Type("X")
	h.want("abX\ncd")
	if h.line() != 0 {
		t.Fatalf("caret line %d on the first line", h.line())
	}
	h.Key(0, ui.KeyEnter)
	h.want("abX\n\ncd")
	if h.line() != 1 {
		t.Fatalf("caret line %d after a newline", h.line())
	}
	h.Key(ui.Cmd, ui.KeyEnter)
	if len(h.sent) != 1 {
		t.Fatalf("Cmd+Enter submitted %q", h.sent)
	}
	if r := h.Find("field"); r.H != 3*16*2 {
		t.Fatalf("three lines are %v high, want 96", r.H)
	}
}

func TestEditorEnterSends(t *testing.T) {
	h := openEdit(t, "hi", 200, pixel.EditorOptions{Multiline: true, EnterSends: true})
	h.Click("field")
	h.Key(ui.Shift, ui.KeyEnter)
	h.Type("yo")
	h.want("hi\nyo")
	h.Key(0, ui.KeyEnter)
	if len(h.sent) != 1 {
		t.Fatalf("Enter submitted %q", h.sent)
	}
	h.want("hi\nyo")
}

func TestEditorNamesItselfAsItPanics(t *testing.T) {
	text := ui.NewSignal("")
	for want, c := range map[string]struct {
		value *ui.Signal[string]
		o     pixel.EditorOptions
	}{
		`pixel: Editor "Name" invalid MaxLength -1 (>=0; 0 means unlimited)`: {text, pixel.EditorOptions{MaxLength: -1}},
		`pixel: Editor "Name" EnterSends requires Multiline`:                 {text, pixel.EditorOptions{EnterSends: true}},
		`pixel: Editor "Name" requires non-nil value signal`:                 {nil, pixel.EditorOptions{}},
	} {
		c.o.Label = "Name"
		panics(t, want, func() { uitest.Open(t, 100, 100, uitest.Options{}, func() { pixel.Editor(c.value, c.o) }) })
	}
}

func TestEditorLimitsAndMask(t *testing.T) {
	h := openEdit(t, "", 200, pixel.EditorOptions{MaxLength: 5})
	h.Click("field")
	h.Type("abcdefg")
	h.want("abcde")
	h.Type("h")
	if h.changes != 1 {
		t.Fatalf("a full field reported %d changes", h.changes)
	}
	m := openEdit(t, "secret", 200, pixel.EditorOptions{Mask: stars})
	m.Click("field")
	m.Key(ui.Cmd, ui.KeyA)
	m.Key(ui.Cmd, ui.KeyC)
	m.Key(ui.Cmd, ui.KeyX)
	if m.Clipboard() != "" {
		t.Fatalf("masked text reached the clipboard: %q", m.Clipboard())
	}
	m.want("secret")
}

func TestEditorComposition(t *testing.T) {
	h := openEdit(t, "ab", 200, pixel.EditorOptions{})
	h.Click("field")
	h.Key(0, ui.KeyEnd)
	h.Compose("ni", 2)
	h.want("ab")
	if r, ok := h.TextCaret(); !ok || r.H != 32 || r.X != float32(4+2*pixel.Measure("abni")) {
		t.Fatalf("caret %v active %v", r, ok)
	}
	x, y, _, _ := h.Box("field")
	if n := h.Dots().Count(x+pixel.Measure("ab"), y+15, pixel.Measure("ni"), 1, pixel.Accent); n != (pixel.Measure("ni")+1)/2 {
		t.Fatalf("%d dots under the composition", n)
	}
	h.Compose("", 0)
	h.want("ab")
	h.Compose("ni", 2)
	h.Type("你")
	h.want("ab你")
	if h.changes != 1 {
		t.Fatalf("composing and committing reported %d changes", h.changes)
	}
	h.Key(ui.Cmd, ui.KeyA)
	h.Compose("x", 1)
	h.want("")
}

func TestEditorPointer(t *testing.T) {
	h := openEdit(t, "hello world", 300, pixel.EditorOptions{})
	r := h.Find("field")
	at := ui.Point{X: r.X + float32(pixel.Measure("hello ")+4)*2, Y: r.Y + 8}
	end := ui.Point{X: r.X + r.W - 1, Y: r.Y + 8}
	h.ClickCount(at, 2)
	h.Type("there")
	h.want("hello there")
	h.Drag(ui.Point{X: r.X + 1, Y: r.Y + 8}, end)
	h.Type("Z")
	h.want("Z")
	h.Type(" one two")
	h.ClickCount(end, 3)
	h.Type("all")
	h.want("all")
	h.ClickAt(ui.Point{X: r.X, Y: r.Y + 8})
	h.Press(end, ui.Shift)
	h.Release(end)
	h.Type("!")
	h.want("!")
}

func TestEditorDoubleClickHoldsItsWordAsThePointerShakes(t *testing.T) {
	h := openEdit(t, "hello world", 300, pixel.EditorOptions{})
	r := h.Find("field")
	at := ui.Point{X: r.X + float32(pixel.Measure("hello ")+4)*2, Y: r.Y + 8}
	h.PressButton(at, 0, 2)
	h.MoveTo(ui.Point{X: at.X + 2, Y: at.Y})
	h.ReleaseButton(at, 0)
	h.PressButton(ui.Point{X: r.X, Y: at.Y}, 1, 1)
	h.ReleaseButton(ui.Point{X: r.X, Y: at.Y}, 1)
	h.Type("there")
	h.want("hello there")
}

func TestEditorExternalChangeAndDisabled(t *testing.T) {
	h := openEdit(t, "start", 200, pixel.EditorOptions{})
	h.Click("field")
	uitest.Set(h.Window, h.value, "reset")
	x, y, w, _ := h.Box("field")
	if h.Dots().Count(x+pixel.Measure("reset"), y+1, 1, 14, pixel.Ink) != 14 {
		t.Fatal("the caret is not behind the new value")
	}
	if h.changes != 0 {
		t.Fatal("the caller's own change came back as an edit")
	}
	h.Type("!")
	h.want("reset!")
	uitest.Set(h.Window, h.off, true)
	h.ClickAt(ui.Point{X: 20, Y: 20})
	h.Type("x")
	h.Key(0, ui.KeyBackspace)
	h.Key(0, ui.KeyEnter)
	h.want("reset!")
	if h.Focused("field") || h.sent != nil {
		t.Fatal("a disabled editor took the focus or a key")
	}
	d := h.Dots()
	if d.Count(x, y, w, 16, pixel.Ink) != 0 || d.Count(x, y, w, 16, pixel.Faint) == 0 {
		t.Fatal("a disabled editor must draw its text in Faint")
	}
}

func TestEditorKeepsCaretInView(t *testing.T) {
	h := openEdit(t, "", 40, pixel.EditorOptions{})
	h.Click("field")
	inside := func() {
		t.Helper()
		field, caret := h.Find("field"), h.caret()
		if caret.X < field.X || caret.X+caret.W > field.X+field.W {
			t.Fatalf("caret %v outside field %v", caret, field)
		}
	}
	h.Type("a long line that cannot fit in a narrow field")
	inside()
	h.Key(0, ui.KeyHome)
	inside()
	h.Type("<")
	h.want("<a long line that cannot fit in a narrow field")
}

func (h *editTest) caret() ui.Rect {
	h.t.Helper()
	r, ok := h.TextCaret()
	if !ok {
		h.t.Fatal("the field has no caret")
	}
	return r
}

func TestEditorCaretBlinks(t *testing.T) {
	h := openEdit(t, "pixel", 200, pixel.EditorOptions{})
	if d, ok := h.NextTimer(); ok {
		t.Fatalf("an editor without the focus repaints in %v", d)
	}
	h.Click("field")
	h.Key(0, ui.KeyEnd)
	x, y, _, _ := h.Box("field")
	caret := func() int { return h.Dots().Count(x+pixel.Measure("pixel"), y+1, 1, 14, pixel.Ink) }
	if caret() != 14 {
		t.Fatal("caret not drawn after the text")
	}
	h.Advance(500 * time.Millisecond)
	if caret() != 0 {
		t.Fatal("caret did not blink off")
	}
	h.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	h.Frame()
	if caret() != 14 {
		t.Fatal("caret hidden under Reduce Motion")
	}
}

func TestMultilineCaretInsideField(t *testing.T) {
	h := openEdit(t, "ab", float32(pixel.Measure("ab")*2), pixel.EditorOptions{Multiline: true})
	h.Click("field")
	h.Key(ui.Ctrl, ui.KeyEnd)
	field, caret := h.Find("field"), h.caret()
	if caret.X+caret.W > field.X+field.W || caret.Y+caret.H > field.Y+field.H {
		t.Fatalf("caret %v outside field %v", caret, field)
	}
}

func TestEditorDrawsCaretAndSelection(t *testing.T) {
	h := openEdit(t, "pixel", 200, pixel.EditorOptions{})
	h.Click("field")
	x, y, w, _ := h.Box("field")
	for _, p := range []*pixel.Palette{pixel.SpringDay, pixel.WinterNight} {
		uitest.Set(h.Window, h.Palette, p)
		h.Key(0, ui.KeyEnd)
		d := h.Dots()
		d.Keep()
		if d.Count(x, y, w, 16, pixel.Ink) == 0 {
			t.Fatal("no text drawn")
		}
		if d.Count(x, y, w, 16, pixel.Accent) != 0 {
			t.Fatal("selection drawn without a selection")
		}
		h.Key(ui.Cmd, ui.KeyA)
		d = h.Dots()
		if d.Count(x, y, pixel.Measure("pixel"), 16, pixel.Accent) == 0 || d.Count(x, y, w, 16, pixel.AccentInk) == 0 {
			t.Fatal("selection not drawn in Accent with AccentInk text")
		}
	}
}

func TestEditorOwnsTypingKeys(t *testing.T) {
	value, shortcuts := ui.NewSignal(""), 0
	keys := []ui.Key{ui.KeyP, ui.KeySlash, ui.KeyBracketRight, ui.KeySpace}
	w := uitest.Open(t, 300, 100, uitest.Options{}, func() {
		pixel.Editor(value, pixel.EditorOptions{Label: "field"})
		for _, key := range keys {
			ui.Shortcut(0, key, func() { shortcuts++ })
		}
	})
	w.Click("field")
	for i, text := range []string{"p", "/", "]", " "} {
		w.Key(0, keys[i])
		w.Type(text)
	}
	if value.Peek() != "p/] " || shortcuts != 0 {
		t.Fatalf("value %q, shortcuts fired %d times", value.Peek(), shortcuts)
	}
	w.ClickAt(ui.Point{X: 150, Y: 90})
	w.Key(0, ui.KeyP)
	if shortcuts != 1 {
		t.Fatalf("after leaving the field, P fired %d shortcuts", shortcuts)
	}
}

func TestEditorSpaceDoesNotScroll(t *testing.T) {
	value, scroll := ui.NewSignal(""), ui.NewScrollState()
	w := uitest.Open(t, 300, 100, uitest.Options{}, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Height(100)).Children(func() {
			pixel.Editor(value, pixel.EditorOptions{Label: "field"})
			ui.Box().Style(s.Height(1000), s.NoShrink(true))
		})
	})
	w.Click("field")
	w.Key(0, ui.KeySpace)
	w.Type(" ")
	if y := ui.Untrack(scroll.Y); value.Peek() != " " || y != 0 {
		t.Fatalf("value %q, scrolled to %v", value.Peek(), y)
	}
	w.ClickAt(ui.Point{X: 150, Y: 90})
	w.Key(0, ui.KeySpace)
	w.Advance(time.Second)
	if ui.Untrack(scroll.Y) == 0 {
		t.Fatal("Space scrolls nothing here even without the field")
	}
}

func TestEditorTakesAValueChangedBetweenFrames(t *testing.T) {
	h := openEdit(t, "help", 200, pixel.EditorOptions{})
	h.Click("field")
	// The caller clears it; a key lands before a frame.
	h.value.Set("")
	h.Type("x")
	h.want("x")
}

func TestEditorVeilKeepsCallersAndClipboard(t *testing.T) {
	value, busy := ui.NewSignal("SecretValue"), ui.NewSignal(false)
	w := uitest.Open(t, 400, 100, uitest.Options{}, func() {
		ui.Column().Disabled(busy).Children(func() {
			pixel.Scope(pixel.Settings{Inert: busy.Get}, func() { pixel.Editor(value, pixel.EditorOptions{Label: "Edit"}) })
		})
	})
	w.Key(0, ui.KeyTab)
	w.Key(ui.Cmd, ui.KeyA)
	w.SetClipboard("original")
	before := w.Dots()
	busy.Set(true)
	// Each lands before the veil's first frame.
	for _, command := range []string{"copy", "cut", "paste", "delete"} {
		w.Command(command)
	}
	w.Type("x")
	w.Key(0, ui.KeyBackspace)
	if w.Clipboard() != "original" || value.Peek() != "SecretValue" {
		t.Fatalf("under the veil: clipboard %q, value %q", w.Clipboard(), value.Peek())
	}
	if d := w.Dots(); d.Count(0, 0, 200, 16, pixel.Accent) != before.Count(0, 0, 200, 16, pixel.Accent) || d.Count(0, 0, 200, 16, pixel.Faint) != 0 {
		t.Fatal("a veil changed the editor's look")
	}
	value.Set("server")
	uitest.Set(w, busy, false)
	w.Frame()
	if !w.Focused("Edit") {
		t.Fatal("the focus did not come back")
	}
	w.Type("!")
	if value.Peek() != "server!" {
		t.Fatalf("the caller's write became %q", value.Peek())
	}
}
