package input_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestNumberInputParsesAndSteps(t *testing.T) {
	v, changes := ui.NewSignal(5.0), 0
	w := view(t, 300, 100, func() {
		root, _ := input.NumberInput("Price", v, input.NumberInputOptions{Min: 0, Max: 10})
		root.OnChange(func() { changes++ })
	})
	w.Click("Price")
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("7.5")
	if v.Peek() != 7.5 || changes != 1 {
		t.Fatalf("typing 7.5 left %v after %d changes", v.Peek(), changes)
	}
	edge := func() []pixel.Slot {
		r := w.Find("Price")
		return slots(w, ui.Rect{X: r.X, Y: r.Y - 6, W: r.W, H: 2})
	}
	if slices.Contains(edge(), pixel.Bad) {
		t.Fatal("a good number has a Bad edge")
	}
	w.Type("x")
	if v.Peek() != 7.5 || !slices.Contains(edge(), pixel.Bad) {
		t.Fatalf("bad text changed the value to %v, or the edge stayed: %v", v.Peek(), edge()[:3])
	}
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("9")
	w.Key(0, ui.KeyUp)
	w.Key(0, ui.KeyUp)
	if v.Peek() != 10 || changes != 3 {
		t.Fatalf("Up twice from 9 gave %v after %d changes, want the max 10", v.Peek(), changes)
	}
	// The lower arrow box sits at the right end.
	r := w.Find("Price")
	w.ClickAt(ui.Point{X: r.X + r.W + 2*(3+5), Y: r.Y + r.H - 4})
	if v.Peek() != 9 || changes != 4 {
		t.Fatalf("the lower arrow gave %v after %d changes", v.Peek(), changes)
	}
}

func TestNumberInputRejectsNaNAndSyncsAtOnce(t *testing.T) {
	v, other, changes := ui.NewSignal(5.0), ui.NewSignal(8.0), 0
	one := func(v *ui.Signal[float64], heard func()) func() {
		return func() {
			root, _ := input.NumberInput("N", v, input.NumberInputOptions{Min: 0, Max: 10})
			root.OnChange(heard)
		}
	}
	w, ref := view(t, 300, 100, one(v, func() { changes++ })), view(t, 300, 100, one(other, none))
	r := w.Find("N")
	same := func() bool { return slices.Equal(ink(w, r), ink(ref, r)) }
	uitest.Set(w, v, 8)
	if !same() {
		t.Fatal("an outside change did not show at once")
	}
	w.Click("N")
	uitest.Set(w, v, 3)
	uitest.Set(ref, other, 3)
	ref.Click("N")
	if !same() {
		t.Fatal("a focused field ignored an outside change")
	}
	if changes != 0 {
		t.Fatalf("the app's own Set made %d changes", changes)
	}
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("NaN")
	if v.Peek() != 3 || !slices.Contains(slots(w, ui.Rect{X: r.X, Y: r.Y - 6, W: r.W, H: 2}), pixel.Bad) {
		t.Fatalf("NaN set %v or left the edge plain", v.Peek())
	}
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("10")
	changes = 0
	w.Key(0, ui.KeyUp)
	if v.Peek() != 10 || changes != 0 {
		t.Fatalf("Up at the max gave %v with %d changes", v.Peek(), changes)
	}
}

func TestNumberInputTidiesOnBlurAndTakesARefusal(t *testing.T) {
	v := ui.NewSignal(5.0)
	w := view(t, 300, 200, func() {
		root, _ := input.NumberInput("N", v, input.NumberInputOptions{Min: 0, Max: 100})
		// The caller takes no more than 50.
		root.OnChange(func() { v.Set(min(v.Peek(), 50)) })
		input.Button("after", none, input.ButtonOptions{})
	})
	text := func() string {
		a, _ := w.AccessNamed("N")
		return a.Value
	}
	w.Click("N")
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("7.")
	if v.Peek() != 7 || text() != "7." {
		t.Fatalf("typing 7. gave %v shown as %q", v.Peek(), text())
	}
	w.Click("after")
	if text() != "7" {
		t.Fatalf("leaving the field shows %q", text())
	}
	w.Click("N")
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("50")
	w.Type("0")
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("99")
	if v.Peek() != 50 || text() != "50" {
		t.Fatalf("a refused 99 left %v shown as %q", v.Peek(), text())
	}
}

func TestFieldsTypeSubmitClear(t *testing.T) {
	name, query, secret := ui.NewSignal(""), ui.NewSignal("slime"), ui.NewSignal("abc")
	submits, sent, cleared := 0, "", 0
	w := view(t, 500, 300, func() {
		input.TextInput("Name", name, input.TextInputOptions{MaxLength: 3, OnSubmit: func(s string) { submits, sent = submits+1, s }})
		find, _ := input.SearchField("Find", query, input.SearchFieldOptions{})
		find.OnChange(func() { cleared++ })
		input.PasswordInput("Secret", secret, input.PasswordInputOptions{})
	})
	w.Click("Name")
	w.Type("Link!")
	w.Key(0, ui.KeyEnter)
	if name.Peek() != "Lin" || submits != 1 || sent != "Lin" {
		t.Fatalf("name %q, submits %d of %q", name.Peek(), submits, sent)
	}
	w.Click("Find")
	w.Key(0, ui.KeyEscape)
	w.Key(0, ui.KeyEscape)
	if query.Peek() != "" || cleared != 1 {
		t.Fatalf("Escape left %q after %d changes", query.Peek(), cleared)
	}
	hidden := func() []bool { return ink(w, w.Find("Secret")) }
	masked := hidden()
	w.Click("Show")
	if slices.Equal(hidden(), masked) {
		t.Fatal("the eye did not reveal the password in the same frame")
	}
	if !focused(t, w, "Show") {
		t.Fatal("the eye lost the focus as it changed")
	}
	w.Click("Find")
	uitest.Set(w, query, "potion")
	w.Key(0, ui.KeyEscape)
	r := w.Find("Find")
	shown := ink(w, r)
	w.Frame()
	if query.Peek() != "" || !slices.Equal(shown, ink(w, r)) {
		t.Fatalf("Escape left %q, or showed the old text a frame", query.Peek())
	}
}

func TestTextAreaFollowsTheCaret(t *testing.T) {
	notes := ui.NewSignal("")
	w := view(t, 400, 300, func() {
		input.TextArea("Notes", notes, input.TextAreaOptions{Lines: 2, MaxLength: 50})
		pixel.Text("F", pixel.TextOptions{})
	})
	w.Click("Notes")
	w.Type("A\nB\nC\nD\nE\nF")
	if !w.Shows("11/50") {
		t.Fatalf("no character count in %q", w.Texts())
	}
	// A new line scrolls into view a frame later.
	w.Frame()
	area, ref := w.Find("Notes"), w.Find("F")
	last := ink(w, ui.Rect{X: area.X, Y: area.Y + area.H - ref.H, W: ref.W, H: ref.H})
	if !slices.Equal(ink(w, ref), last) {
		t.Fatal("the caret's line F is not the bottom line in view")
	}
	// The app's text shows its end, focused or not.
	w.Key(ui.Ctrl, ui.KeyHome)
	uitest.Set(w, notes, "A\nB\nC\nD\nE\nE\nF")
	w.Frame()
	area = w.Find("Notes")
	if !slices.Equal(ink(w, ref), ink(w, ui.Rect{X: area.X, Y: area.Y + area.H - ref.H, W: ref.W, H: ref.H})) {
		t.Fatal("a text set from outside does not show its end")
	}
}

func TestTextAreaEnterSends(t *testing.T) {
	notes, sent := ui.NewSignal(""), ""
	w := view(t, 400, 300, func() {
		input.TextArea("Notes", notes, input.TextAreaOptions{EnterSends: true, OnSubmit: func(s string) { sent = s }})
	})
	w.Click("Notes")
	w.Type("hi")
	w.Key(ui.Shift, ui.KeyEnter)
	w.Type("you")
	w.Key(0, ui.KeyEnter)
	if notes.Peek() != "hi\nyou" || sent != "hi\nyou" {
		t.Fatalf("Shift+Enter and Enter left %q and sent %q", notes.Peek(), sent)
	}
}

func TestTextAreaHoldsStillWhenOff(t *testing.T) {
	for _, kind := range []string{"disabled", "inert"} {
		notes, off := ui.NewSignal("A\nB\nC\nD\nE\nF"), ui.NewSignal(false)
		w := view(t, 400, 300, func() {
			root, _ := input.TextArea("Notes", notes, input.TextAreaOptions{Lines: 2})
			if kind == "disabled" {
				root.Disabled(off)
			}
		})
		w.Frame()
		p := middle(w.Find("Notes"))
		p.Y = w.Find("Notes").Y + w.Find("Notes").H - 10
		uitest.Set(w, map[string]*ui.Signal[bool]{"disabled": off, "inert": w.Inert}[kind], true)
		all := ui.Rect{W: 400, H: 300}
		before := slots(w, all)
		w.Scroll(p, 0, -64)
		if !slices.Equal(before, slots(w, all)) {
			t.Errorf("the wheel scrolled a text area turned %s", kind)
		}
		uitest.Set(w, off, false)
		uitest.Set(w, w.Inert, false)
		before = slots(w, all)
		w.Scroll(p, 0, -64)
		if slices.Equal(before, slots(w, all)) {
			t.Error("the wheel does not scroll a live text area")
		}
	}
}

// textCase is a text field and an edit.
type textCase struct {
	name string
	make func(v *ui.Signal[string]) ui.Element
	edit func(w *uitest.Window)
}

func first(root, _ ui.Element) ui.Element { return root }

func textCases() []textCase {
	typed := func(w *uitest.Window) { w.Type("7") }
	enter := func(w *uitest.Window) { w.Key(0, ui.KeyEnter) }
	return []textCase{
		{"TextInput", func(v *ui.Signal[string]) ui.Element { return first(input.TextInput("x", v, input.TextInputOptions{})) }, typed},
		{"TextArea", func(v *ui.Signal[string]) ui.Element { return first(input.TextArea("x", v, input.TextAreaOptions{})) }, typed},
		{"PasswordInput", func(v *ui.Signal[string]) ui.Element {
			return first(input.PasswordInput("x", v, input.PasswordInputOptions{}))
		}, typed},
		{"SearchField", func(v *ui.Signal[string]) ui.Element {
			return first(input.SearchField("x", v, input.SearchFieldOptions{}))
		}, typed},
		{"Autocomplete", func(v *ui.Signal[string]) ui.Element {
			return input.Autocomplete("x", v, []string{"12345"}, input.AutocompleteOptions{})
		}, enter},
		{"Combobox", func(v *ui.Signal[string]) ui.Element {
			return input.Combobox("x", v, []string{"12", "9"}, input.ComboboxOptions{})
		}, typed},
		{"PinInput", func(v *ui.Signal[string]) ui.Element { return input.PinInput("x", v, input.PinInputOptions{}) }, typed},
		{"NameEntry", func(v *ui.Signal[string]) ui.Element { return input.NameEntry("x", v, input.NameEntryOptions{}) }, enter},
		{"VirtualKeyboard", func(v *ui.Signal[string]) ui.Element {
			return input.VirtualKeyboard("x", v, input.VirtualKeyboardOptions{})
		}, enter},
		{"EditableText", func(v *ui.Signal[string]) ui.Element {
			return input.EditableText("x", v, input.EditableTextOptions{})
		}, func(w *uitest.Window) {
			w.Key(0, ui.KeyEnter)
			w.Type("7")
			w.Key(0, ui.KeyEnter)
		}},
	}
}

func TestTextFieldsReportEditsAndFollowTheApp(t *testing.T) {
	ran := 0
	for _, tc := range textCases() {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			v, changes := ui.NewSignal("12"), 0
			w := view(t, 400, 400, func() { tc.make(v).OnChange(func() { changes++ }) })
			w.Key(0, ui.KeyTab)
			tc.edit(w)
			if v.Peek() == "12" || changes != 1 {
				t.Fatalf("an edit left %q after %d changes", v.Peek(), changes)
			}
			all := ui.Rect{W: 400, H: 400}
			look := slots(w, all)
			// The same length shows masked fields too.
			uitest.Set(w, v, "8")
			if changes != 1 {
				t.Error("the app's own Set was heard as an edit")
			}
			if slices.Equal(look, slots(w, all)) {
				t.Error("a value set from outside does not show")
			}
			w.Dots().Keep()
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestTextFieldsTakeNothingWhenOff(t *testing.T) {
	ran := 0
	for _, tc := range textCases() {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			v, off := ui.NewSignal("12"), ui.NewSignal(false)
			w := view(t, 400, 400, func() { tc.make(v).Disabled(off) })
			w.Key(0, ui.KeyTab)
			uitest.Set(w, off, true)
			tc.edit(w)
			w.Dots().Keep()
			if v.Peek() != "12" {
				t.Errorf("turned off, it took an edit: %q", v.Peek())
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestEditableTextTurnedOffDropsItsDraft(t *testing.T) {
	v, off := ui.NewSignal("Hero"), ui.NewSignal(false)
	w := view(t, 400, 200, func() { input.EditableText("Name", v, input.EditableTextOptions{}).Disabled(off) })
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyEnter)
	w.Type("x")
	uitest.Set(w, off, true)
	w.Frame()
	uitest.Set(w, off, false)
	if a, ok := w.AccessByRole(ui.RoleButton, "Name"); !ok || v.Peek() != "Hero" {
		t.Fatalf("still editing, value %q, %v", v.Peek(), a)
	}
}

func TestTokenFieldReportsOnceAndLeavesTheCallersSlice(t *testing.T) {
	first := []string{"a", "b", "c"}
	tags := ui.NewSignalFunc(first, slices.Equal[[]string])
	changes := 0
	w := view(t, 500, 200, func() {
		input.TokenField("Tags", tags, input.TokenFieldOptions{}).OnChange(func() { changes++ })
	})
	w.Key(0, ui.KeyTab)
	w.Click("REMOVE a")
	if !slices.Equal(tags.Peek(), []string{"b", "c"}) || changes != 1 || !slices.Equal(first, []string{"a", "b", "c"}) {
		t.Fatalf("the × left %q after %d changes, the caller's slice %q", tags.Peek(), changes, first)
	}
	r := w.Find("Tags")
	w.ClickAt(ui.Point{X: r.X + r.W - 20, Y: r.Y + 20})
	w.Type("d,e,b,f")
	if !slices.Equal(tags.Peek(), []string{"b", "c", "d", "e"}) || changes != 2 {
		t.Fatalf("a paste gave %q after %d changes", tags.Peek(), changes)
	}
	w.Key(0, ui.KeyEnter)
	if !slices.Contains(tags.Peek(), "f") || changes != 3 {
		t.Fatalf("Enter gave %q after %d changes", tags.Peek(), changes)
	}
	uitest.Set(w, tags, []string{"zz"})
	if !w.Shows("zz") || w.Shows("REMOVE b") || changes != 3 {
		t.Fatalf("tokens from outside: %q after %d changes", w.Texts(), changes)
	}
}

func TestComboboxFollowsItsOptions(t *testing.T) {
	v, options, chosen, changes := ui.NewSignal(""), ui.NewSignalFunc([]string{"Ant", "Bee"}, slices.Equal[[]string]), 0, 0
	w := view(t, 400, 400, func() {
		input.Combobox("Bug", v, options, input.ComboboxOptions{OnChoose: func(string) { chosen++ }}).OnChange(func() { changes++ })
	})
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyDown)
	uitest.Set(w, options, []string{"Cricket"})
	if w.Shows("Bee") || !w.Shows("Cricket") {
		t.Fatalf("the list shows %q", w.Texts())
	}
	w.Key(0, ui.KeyEnter)
	if v.Peek() != "Cricket" || chosen != 1 || changes != 1 {
		t.Fatalf("Enter took %q, chosen %d, changes %d", v.Peek(), chosen, changes)
	}
	// Taking what is there is a choice, not an edit.
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyEnter)
	if chosen != 2 || changes != 1 {
		t.Fatalf("the same option: chosen %d, changes %d", chosen, changes)
	}
	w.Key(0, ui.KeyDown)
	uitest.MustPanic(t, `input: Combobox "Bug" duplicate key x (keys must be unique)`, func() { options.Set([]string{"x", "x"}) })
}

func TestAutocompleteSubmitsOnlyWithoutACompletion(t *testing.T) {
	v, list, accepted, sent := ui.NewSignal(""), ui.NewSignalFunc([]string{"Fire"}, slices.Equal[[]string]), "", ""
	w := view(t, 400, 200, func() {
		input.Autocomplete("Spell", v, list, input.AutocompleteOptions{OnAccept: func(s string) { accepted = s }, OnSubmit: func(s string) { sent = s }})
	})
	w.Key(0, ui.KeyTab)
	w.Type("Fi")
	w.Key(0, ui.KeyEnter)
	if accepted != "Fire" || sent != "" {
		t.Fatalf("Enter accepted %q and sent %q", accepted, sent)
	}
	uitest.Set(w, list, []string{"Firestorm"})
	if a, _ := w.AccessNamed("Spell"); a.Description != "Firestorm" {
		t.Fatalf("new suggestions tell %q", a.Description)
	}
	uitest.Set(w, list, nil)
	w.Key(0, ui.KeyEnter)
	if sent != "Fire" {
		t.Fatalf("Enter without a completion sent %q", sent)
	}
}
