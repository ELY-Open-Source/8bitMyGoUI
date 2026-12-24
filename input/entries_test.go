package input_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestPinInputTypesBacksAndPastes(t *testing.T) {
	pin, complete, code := ui.NewSignal(""), 0, ""
	w := view(t, 400, 200, func() {
		input.PinInput("PIN", pin, input.PinInputOptions{OnComplete: func(s string) { complete, code = complete+1, s }})
	})
	w.Click("PIN")
	w.Type("12a3")
	w.Key(0, ui.KeyBackspace)
	if pin.Peek() != "12" {
		t.Fatalf("typing and Backspace left %q", pin.Peek())
	}
	w.SetClipboard("98765")
	w.Command("paste")
	if pin.Peek() != "1298" || complete != 1 || code != "1298" {
		t.Fatalf("paste left %q, complete %d times with %q", pin.Peek(), complete, code)
	}
	// Native hosts paste on Cmd+V, as a key.
	w.Key(0, ui.KeyBackspace)
	w.Key(0, ui.KeyBackspace)
	w.SetClipboard("55")
	w.Key(ui.Cmd, ui.KeyV)
	if pin.Peek() != "1255" || complete != 2 {
		t.Fatalf("Cmd+V left %q, complete %d times", pin.Peek(), complete)
	}
	r := w.Find("PIN")
	if at, ok := w.TextCaret(); !ok || at.X != r.X+2*4*16 || at.Y != r.Y {
		t.Fatalf("input methods hear of a caret at %v, %v", at, ok)
	}
}

func TestNameEntrySpellsAndConfirms(t *testing.T) {
	name, confirmed := ui.NewSignal(""), 0
	w := view(t, 400, 300, func() {
		input.NameEntry("Initials", name, input.NameEntryOptions{OnConfirm: func(string) { confirmed++ }})
	})
	r := w.Find("Initials")
	w.ClickAt(ui.Point{X: r.X + 2*(3*14+7), Y: r.Y + 2*7})
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyEnter)
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeySpace)
	if name.Peek() != "DEL" || confirmed != 0 {
		t.Fatalf("spelled %q", name.Peek())
	}
	w.Key(0, ui.KeyEnter)
	if confirmed != 1 {
		t.Fatal("the cursor did not jump to END after three letters")
	}
	w.Key(0, ui.KeyLeft)
	w.Key(0, ui.KeyEnter)
	if name.Peek() != "DE" {
		t.Fatalf("DEL left %q", name.Peek())
	}
}

func TestVirtualKeyboardTypes(t *testing.T) {
	text, sent := ui.NewSignal(""), 0
	w := view(t, 400, 300, func() {
		input.VirtualKeyboard("Keys", text, input.VirtualKeyboardOptions{OnSubmit: func(string) { sent++ }})
	})
	r := w.Find("Keys")
	w.ClickAt(ui.Point{X: r.X + 2*7, Y: r.Y + 2*(14+7)})
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyEnter)
	w.Key(0, ui.KeyEnd)
	w.Key(0, ui.KeyLeft)
	w.Key(0, ui.KeyEnter)
	w.Key(0, ui.KeyUp)
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyEnter)
	if text.Peek() != "QW" {
		t.Fatalf("typed %q", text.Peek())
	}
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyEnter)
	if sent != 1 {
		t.Fatal("enter did not submit")
	}
}

func TestComboboxReachesEveryOption(t *testing.T) {
	v := ui.NewSignal("")
	letters := []string{"A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8", "A9"}
	w := view(t, 400, 400, func() { input.Combobox("Pick", v, letters, input.ComboboxOptions{}) })
	w.Click("Pick")
	w.Key(0, ui.KeyDown)
	if w.Shows("A9") {
		t.Fatal("more than eight rows show")
	}
	// A resting pointer must not steal the light.
	w.MoveTo(middle(w.Find("A1")))
	for range 8 {
		w.Key(0, ui.KeyDown)
	}
	if w.Shows("A1") || !w.Shows("A9") {
		t.Fatal("the rows did not follow the lit option")
	}
	w.Dots().Keep()
	w.Key(0, ui.KeyEnter)
	if v.Peek() != "A9" {
		t.Fatalf("eight Downs and Enter took %q", v.Peek())
	}
	w.Key(0, ui.KeyDown)
	// With the pointer on the first row, the wheel moves.
	p := middle(w.Find("A1"))
	w.MoveTo(p)
	w.Scroll(p, 0, 4*2*pixel.LineHeight)
	w.Key(0, ui.KeyEnter)
	if v.Peek() != "A5" {
		t.Fatalf("four rows of wheel then Enter took %q", v.Peek())
	}
	// A pointer that moves lights the row under it.
	w.Key(0, ui.KeyDown)
	w.MoveTo(middle(w.Find("A3")))
	w.Key(0, ui.KeyEnter)
	if v.Peek() != "A3" {
		t.Fatalf("the pointer on A3 and Enter took %q", v.Peek())
	}
}

func TestComboboxFiltersAndChooses(t *testing.T) {
	fruit, chosen := ui.NewSignal(""), 0
	w := view(t, 400, 300, func() {
		input.Combobox("Fruit", fruit, []string{"Apple", "Apricot", "Banana", "Cherry"}, input.ComboboxOptions{OnChoose: func(string) { chosen++ }})
		input.Button("after", none, input.ButtonOptions{})
	})
	w.Click("Fruit")
	w.Type("ap")
	if w.Shows("Banana") {
		t.Fatal("Banana does not match ap")
	}
	w.Find("Apricot")
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyEnter)
	if fruit.Peek() != "Apricot" || chosen != 1 {
		t.Fatalf("Down, Enter took %q", fruit.Peek())
	}
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("b")
	w.Click("Banana")
	if fruit.Peek() != "Banana" || !focused(t, w, "Fruit") {
		t.Fatalf("a click took %q; focus kept %v", fruit.Peek(), focused(t, w, "Fruit"))
	}
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("c")
	w.Find("Cherry")
	w.Key(0, ui.KeyEscape)
	if w.Shows("Cherry") {
		t.Fatal("Escape left the list open")
	}
	w.Type("h")
	w.Find("Cherry")
	w.Key(0, ui.KeyTab)
	if w.Shows("Cherry") || !w.Focused("after") {
		t.Fatal("leaving the field left the list open")
	}
}

func TestAutocompleteGhostsAndAccepts(t *testing.T) {
	monster, accepted := ui.NewSignal(""), 0
	w := view(t, 400, 200, func() {
		input.Autocomplete("Monster", monster, []string{"Dragon", "Drake", "Dungeon"}, input.AutocompleteOptions{OnAccept: func(string) { accepted++ }})
		input.Button("after", none, input.ButtonOptions{})
	})
	ghost := func() bool { return slices.Contains(slots(w, w.Find("Monster")), pixel.Faint) }
	w.Click("Monster")
	w.Type("zz")
	if ghost() {
		t.Fatal("a ghost shows without a completion")
	}
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("dra")
	if !ghost() {
		t.Fatal("no ghost completion")
	}
	w.Key(0, ui.KeyTab)
	if monster.Peek() != "Dragon" || accepted != 1 || !focused(t, w, "Monster") {
		t.Fatalf("Tab took %q, focus kept %v", monster.Peek(), focused(t, w, "Monster"))
	}
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("dun")
	w.Key(0, ui.KeyEnter)
	if monster.Peek() != "Dungeon" || accepted != 2 {
		t.Fatalf("Enter took %q", monster.Peek())
	}
	w.Key(0, ui.KeyTab)
	if !w.Focused("after") {
		t.Fatal("Tab without a completion kept the focus")
	}
}

func TestTokenFieldAddsAndRemoves(t *testing.T) {
	tags := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	w := view(t, 400, 200, func() { input.TokenField("Tags", tags, input.TokenFieldOptions{}) })
	w.Key(0, ui.KeyTab)
	w.Type("fire")
	w.Key(0, ui.KeyEnter)
	w.Type("ice,wind,")
	w.Type("fire")
	w.Key(0, ui.KeyEnter)
	if !slices.Equal(tags.Peek(), []string{"fire", "ice", "wind"}) {
		t.Fatalf("Enter and commas gave %q", tags.Peek())
	}
	w.Type("x")
	w.Key(0, ui.KeyBackspace)
	w.Key(0, ui.KeyBackspace)
	if !slices.Equal(tags.Peek(), []string{"fire", "ice"}) {
		t.Fatalf("Backspace on empty gave %q", tags.Peek())
	}
	w.Dots().Keep()
	w.Click("REMOVE fire")
	if !slices.Equal(tags.Peek(), []string{"ice"}) {
		t.Fatalf("the × gave %q", tags.Peek())
	}
}

func TestTextFieldsPanic(t *testing.T) {
	text := ui.NewSignal("")
	cases := map[string]func(){
		"TextInput": func() { input.TextInput("x", nil, input.TextInputOptions{}) },
		"TextArea":  func() { input.TextArea("x", nil, input.TextAreaOptions{}) },
		"PasswordInput": func() {
			input.PasswordInput("x", nil, input.PasswordInputOptions{})
		},
		"SearchField":     func() { input.SearchField("x", nil, input.SearchFieldOptions{}) },
		"Autocomplete":    func() { input.Autocomplete("x", nil, []string{}, input.AutocompleteOptions{}) },
		"Combobox":        func() { input.Combobox("x", nil, []string{}, input.ComboboxOptions{}) },
		"NumberInput":     func() { input.NumberInput("x", nil, input.NumberInputOptions{}) },
		"PinInput":        func() { input.PinInput("x", nil, input.PinInputOptions{}) },
		"NameEntry":       func() { input.NameEntry("x", nil, input.NameEntryOptions{}) },
		"TokenField":      func() { input.TokenField("x", nil, input.TokenFieldOptions{}) },
		"EditableText":    func() { input.EditableText("x", nil, input.EditableTextOptions{}) },
		"VirtualKeyboard": func() { input.VirtualKeyboard("x", nil, input.VirtualKeyboardOptions{}) },
		"CheatCode":       func() { input.CheatCode("x", nil, input.CheatCodeOptions{}) },
		"suggestions":     func() { input.Autocomplete("x", text, (func() []string)(nil), input.AutocompleteOptions{}) },
		"options":         func() { input.Combobox("x", text, (func() []string)(nil), input.ComboboxOptions{}) },
	}
	view(t, 100, 100, func() {
		for name, fn := range cases {
			func() {
				defer func() {
					if _, ok := recover().(string); !ok {
						t.Errorf("%s: a missing part did not panic in our words", name)
					}
				}()
				fn()
			}()
		}
		uitest.MustPanic(t, "input: range 5 to 2 is empty", func() {
			input.NumberInput("x", ui.NewSignal(1.0), input.NumberInputOptions{Min: 5, Max: 2})
		})
		uitest.MustPanic(t, "pixel: Width -1 is negative", func() { input.TextInput("x", text, input.TextInputOptions{Width: -1}) })
	})
}
