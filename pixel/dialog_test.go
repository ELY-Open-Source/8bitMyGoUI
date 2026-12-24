package pixel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// asked is a button that opens a dialog around content.
type asked struct {
	*uitest.Window
	open        *ui.Signal[bool]
	opens, acts int
}

func ask(t *testing.T, content func(act func())) *asked {
	a := &asked{open: ui.NewSignal(false)}
	act := func() {
		a.acts++
		a.open.Set(false)
	}
	a.Window = uitest.Open(t, 300, 200, uitest.Options{}, func() {
		block("open", new(pixel.State), func() { a.opens++; a.open.Set(true) })
		pixel.DialogBase(a.open, func(_, panel ui.Element) {
			panel.Label("panel")
			content(act)
		})
	})
	a.Key(0, ui.KeyTab)
	return a
}

func buttons(act func()) {
	block("answer", new(pixel.State), act)
	block("next", new(pixel.State), func() {})
}

// ownKey acts on Enter in its own OnKey.
func ownKey(act func()) ui.Element {
	return pixel.Shell(ui.Box().Focusable().Label("own")).Style(s.Size(9, 9)).OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key == ui.KeyEnter {
			act()
		}
		return ev.Key == ui.KeyEnter
	})
}

func choices(act func()) *ui.ListElement[int, int] {
	return pixel.List([]int{1, 2}, itself, func(i int, _ ui.ListRow) { rowOf(i) }).Select(ui.NewSignal(1)).OnActivate(func(int) { act() })
}

func (a *asked) repeat(key ui.Key) {
	for range 5 {
		a.KeyRepeat(0, key)
	}
}

func (a *asked) want(t *testing.T, what string, opens, acts int, open bool) {
	t.Helper()
	if a.opens != opens || a.acts != acts || a.open.Peek() != open || a.Shows("panel") != open {
		t.Errorf("%s: %d opens, %d actions, open %v; want %d, %d, %v", what, a.opens, a.acts, a.open.Peek(), opens, acts, open)
	}
}

func TestAHeldEnterOpensADialogAndDoesNotAnswerIt(t *testing.T) {
	cells := func() pixel.Cells { return pixel.Cells{Cols: 2, N: 4, W: 8, H: 8} }
	for name, content := range map[string]func(act func()){
		"button": buttons,
		"field": func(act func()) {
			pixel.Editor(ui.NewSignal("x"), pixel.EditorOptions{Label: "field", OnSubmit: func(string) { act() }})
		},
		"field focused late": func(act func()) {
			buttons(func() {})
			pixel.Editor(ui.NewSignal("x"), pixel.EditorOptions{Label: "field", OnSubmit: func(string) { act() }}).AutoFocus()
		},
		"grid": func(act func()) { pixel.Pad("grid", cells, ui.NewSignal(0), func(int) { act() }) },
		"list": func(act func()) {
			pixel.Shell(choices(act).Element).Label("list").Style(s.Size(40, 40))
		},
		"bare list": func(act func()) { choices(act).Style(s.Size(40, 40)) },
		"own keys": func(act func()) {
			pixel.Show(true, func() { ownKey(act) })
		},
	} {
		a := ask(t, content)
		a.KeyPress(0, ui.KeyEnter)
		a.want(t, name+" as Enter goes down", 1, 0, true)
		a.repeat(ui.KeyEnter)
		// Shift alone does not let Enter go.
		a.CodeDown(ui.Shift, ui.CodeShiftLeft)
		a.CodeUp(0, ui.CodeShiftLeft)
		a.repeat(ui.KeyEnter)
		a.want(t, name+" while Enter is held", 1, 0, true)
		a.KeyRelease(0, ui.KeyEnter)
		a.want(t, name+" as Enter is let go", 1, 0, true)
		a.Key(0, ui.KeyEnter)
		a.want(t, name+" on a fresh Enter", 1, 1, false)
		if !a.Focused("open") {
			t.Errorf("%s: the opener did not get the focus back", name)
		}
	}
}

// A lone modifier's repeats belong to whoever hears any key.
func TestAModifierHeldSinceBeforeReachesTheDialog(t *testing.T) {
	heard := 0
	a := ask(t, func(func()) {
		pixel.Shell(ui.Box().Focusable().Label("own")).Style(s.Size(9, 9)).OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyUnknown {
				heard++
			}
			return false
		})
	})
	uitest.Set(a.Window, a.open, true)
	a.KeyRepeat(ui.Shift, ui.KeyUnknown)
	if !a.Focused("own") || heard != 1 {
		t.Fatalf("focused %v, a held Shift was heard %d times, want 1", a.Focused("own"), heard)
	}
}

func TestAnotherKeyLeavesTheOpenerHeld(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyA} {
		a := ask(t, buttons)
		a.KeyPress(0, ui.KeyEnter)
		a.Key(0, key)
		a.repeat(ui.KeyEnter)
		a.want(t, "Enter held past another key", 1, 0, true)
		a.KeyRelease(0, ui.KeyEnter)
		a.Key(0, ui.KeyEnter)
		a.want(t, "a fresh Enter", 1, 1, false)
	}
}

func TestAHeldEnterOutlastsADialogInside(t *testing.T) {
	inner := ui.NewSignal(true)
	a := ask(t, func(act func()) {
		pixel.DialogBase(inner, func(_, panel ui.Element) { panel.Label("inner") })
		ownKey(act).AutoFocus()
	})
	a.KeyPress(0, ui.KeyEnter)
	if !a.Shows("inner") {
		t.Fatal("the inner dialog is not open")
	}
	uitest.Set(a.Window, inner, false)
	if a.Shows("inner") || !a.Focused("own") {
		t.Fatal("the outer dialog did not get the focus")
	}
	a.repeat(ui.KeyEnter)
	a.want(t, "Enter held", 1, 0, true)
	a.KeyRelease(0, ui.KeyEnter)
	a.Key(0, ui.KeyEnter)
	a.want(t, "a fresh Enter", 1, 1, false)
}

func TestADialogsOtherKeysWork(t *testing.T) {
	a := ask(t, buttons)
	a.KeyPress(0, ui.KeyEnter)
	a.repeat(ui.KeyEnter)
	a.KeyPress(0, ui.KeyTab)
	if !a.Focused("next") {
		t.Error("Tab did not move the focus")
	}
	a.KeyRepeat(0, ui.KeyTab)
	if !a.Focused("answer") {
		t.Error("a held Tab did not go on")
	}
	a.KeyRelease(0, ui.KeyTab)
	a.Key(0, ui.KeySpace)
	a.want(t, "Space", 1, 1, false)
	a.Key(0, ui.KeySpace)
	a.want(t, "Space on the opener", 2, 1, true)
	a.Key(0, ui.KeyEscape)
	a.want(t, "Escape", 2, 1, false)
	uitest.Set(a.Window, a.open, true)
	a.Key(0, ui.KeyEnter)
	a.want(t, "Enter in a dialog the app opened", 2, 2, false)
}

// A second opening holds its key again, as in v0.8.3.
func TestAnEnterHeldOnAnAnswerOpensTheDialogOnce(t *testing.T) {
	a := ask(t, buttons)
	a.Key(0, ui.KeyEnter)
	a.KeyPress(0, ui.KeyEnter)
	a.want(t, "the answer", 1, 1, false)
	a.repeat(ui.KeyEnter)
	a.want(t, "Enter still held", 2, 1, true)
}

func TestAHeldEscapeClosesOneDialog(t *testing.T) {
	first, second := ui.NewSignal(true), ui.NewSignal(false)
	w := uitest.Open(t, 300, 200, uitest.Options{}, func() {
		pixel.DialogBase(pixel.Dismissed(first, func() { second.Set(true) }), func(_, _ ui.Element) { buttons(func() {}) })
		pixel.DialogBase(pixel.Dismissed(second, nil), func(_, panel ui.Element) { panel.Label("sure?") })
	})
	w.KeyPress(0, ui.KeyEscape)
	w.KeyRepeat(0, ui.KeyEscape)
	if first.Peek() || !second.Peek() || !w.Shows("sure?") {
		t.Fatalf("held: first %v, second %v", first.Peek(), second.Peek())
	}
	w.KeyRelease(0, ui.KeyEscape)
	w.Key(0, ui.KeyEscape)
	if second.Peek() {
		t.Fatal("a fresh Escape did not close the second dialog")
	}
}

func TestAPlainButtonRepeatsWhileEnterIsHeld(t *testing.T) {
	n := 0
	w := uitest.Open(t, 60, 40, uitest.Options{}, func() { block("go", new(pixel.State), func() { n++ }) })
	w.Key(0, ui.KeyTab)
	w.KeyPress(0, ui.KeyEnter)
	for range 5 {
		w.KeyRepeat(0, ui.KeyEnter)
	}
	if n != 6 {
		t.Fatalf("%d clicks, want 6", n)
	}
}
