package input_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Each control, disabled after taking focus, ignores every input.
func TestDisabledHoldButtonIgnoresAHeldPress(t *testing.T) {
	confirmed := 0
	w := view(t, 400, 200, func() {
		input.HoldButton("HOLD", func() { confirmed++ }, input.HoldButtonOptions{}).Disabled(true)
	})
	w.Press(middle(w.Find("HOLD")), 0)
	w.Advance(2 * time.Second)
	if confirmed != 0 {
		t.Fatal("a disabled hold button confirmed")
	}
}

func TestHoldButtonForgetsAHoldWhenDisabled(t *testing.T) {
	confirmed, off := 0, ui.NewSignal(false)
	w := view(t, 400, 200, func() {
		input.Button("before", none, input.ButtonOptions{})
		input.HoldButton("HOLD", func() { confirmed++ }, input.HoldButtonOptions{}).Disabled(off)
	})
	hold := func(d time.Duration) {
		for end := w.Now().Add(d); w.Now().Before(end); w.Advance(50 * time.Millisecond) {
			w.Key(0, ui.KeySpace)
		}
	}
	w.Click("before")
	w.Key(0, ui.KeyTab)
	hold(500 * time.Millisecond)
	w.Advance(100 * time.Millisecond)
	uitest.Set(w, off, true)
	uitest.Set(w, off, false)
	w.Click("before")
	w.Key(0, ui.KeyTab)
	hold(600 * time.Millisecond)
	if confirmed != 0 {
		t.Fatal("a hold from before disabling counted")
	}
	hold(600 * time.Millisecond)
	if confirmed != 1 {
		t.Fatalf("the second hold confirmed %d times", confirmed)
	}
}

func TestTurnedOffWhilePressed(t *testing.T) {
	confirmed, off, n := 0, ui.NewSignal(false), ui.NewSignal(0)
	var x float64
	w := view(t, 400, 300, func() {
		input.HoldButton("HOLD", func() { confirmed++ }, input.HoldButtonOptions{}).Disabled(off)
		input.Joystick("Stick", func(a, _ float64) { x = a }).Disabled(off)
		input.Stepper("Lives", n, input.StepperOptions{Max: 99}).Disabled(off)
	})
	p := middle(w.Find("HOLD"))
	w.Press(p, 0)
	w.Advance(500 * time.Millisecond)
	uitest.Set(w, off, true)
	w.Advance(time.Second)
	uitest.Set(w, off, false)
	w.Advance(time.Second)
	w.Release(p)
	if confirmed != 0 {
		t.Error("a hold cut off by Disabled confirmed")
	}
	p = middle(w.Find("Stick"))
	w.Press(ui.Point{X: p.X + 20, Y: p.Y}, 0)
	if x <= 0 {
		t.Fatalf("the stick went to %v", x)
	}
	uitest.Set(w, off, true)
	if x != 0 {
		t.Errorf("a stick turned off stays at %v", x)
	}
	w.Release(p)
	uitest.Set(w, off, false)
	r := w.Find("Lives")
	p = ui.Point{X: r.X + r.W + 16, Y: r.Y + r.H/2}
	w.Press(p, 0)
	uitest.Set(w, off, true)
	w.Advance(time.Second)
	uitest.Set(w, off, false)
	w.Advance(time.Second)
	w.Release(p)
	if n.Peek() != 1 {
		t.Errorf("an arrow turned off went on to %d", n.Peek())
	}
}

func TestDisabledWhileFocusedTakesNoInput(t *testing.T) {
	type state struct {
		s      *ui.Signal[string]
		n      *ui.Signal[int]
		f      *ui.Signal[float64]
		tags   *ui.Signal[[]string]
		slot   *ui.Signal[pixel.Slot]
		events int
	}
	abc := []input.Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}}
	cases := []struct {
		name, label, start string
		build              func(v *state) ui.Element
	}{
		{"Select", "Class", "", func(v *state) ui.Element { return input.Select("Class", v.s, abc, input.SelectOptions{}) }},
		{"MultiSelect", "Gear", "", func(v *state) ui.Element { return input.MultiSelect("Gear", v.tags, abc, input.MultiSelectOptions{}) }},
		{"Combobox", "Fruit", "", func(v *state) ui.Element {
			return input.Combobox("Fruit", v.s, []string{"Apple"}, input.ComboboxOptions{})
		}},
		{"Autocomplete", "Spell", "", func(v *state) ui.Element {
			return input.Autocomplete("Spell", v.s, []string{"Fire"}, input.AutocompleteOptions{})
		}},
		{"TokenField", "Tags", "", func(v *state) ui.Element { return input.TokenField("Tags", v.tags, input.TokenFieldOptions{}) }},
		{"Segmented", "B", "a", func(v *state) ui.Element { return input.Segmented("Mode", abc, v.s) }},
		{"Rating", "2/5", "", func(v *state) ui.Element { return input.Rating("Stars", v.n, input.RatingOptions{}) }},
		{"Knob", "Gain", "", func(v *state) ui.Element { return input.Knob("Gain", v.f, input.KnobOptions{}) }},
		{"PinInput", "PIN", "", func(v *state) ui.Element { return input.PinInput("PIN", v.s, input.PinInputOptions{}) }},
		{"NameEntry", "Initials", "", func(v *state) ui.Element { return input.NameEntry("Initials", v.s, input.NameEntryOptions{}) }},
		{"VirtualKeyboard", "Keys", "", func(v *state) ui.Element {
			return input.VirtualKeyboard("Keys", v.s, input.VirtualKeyboardOptions{})
		}},
		{"DPad", "Pad", "", func(v *state) ui.Element { return input.DPad("Pad", func(input.Direction) { v.events++ }) }},
		{"HoldButton", "HOLD", "", func(v *state) ui.Element {
			return input.HoldButton("HOLD", func() { v.events++ }, input.HoldButtonOptions{Duration: time.Millisecond})
		}},
		{"EditableText", "Name", "", func(v *state) ui.Element { return input.EditableText("Name", v.s, input.EditableTextOptions{}) }},
		{"ColorSlot", "Paint", "", func(v *state) ui.Element { return input.ColorSlot("Paint", v.slot) }},
		{"Joystick", "Stick", "", func(v *state) ui.Element { return input.Joystick("Stick", func(_, _ float64) { v.events++ }) }},
		{"CheatCode", "Cheat", "", func(v *state) ui.Element {
			return input.CheatCode("Cheat", func() { v.events++ }, input.CheatCodeOptions{Sequence: []ui.Key{ui.KeyUp}})
		}},
		{"SlotPicker", "Reel", "a", func(v *state) ui.Element { return input.SlotPicker("Reel", v.s, abc) }},
	}
	ran := 0
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			v := state{s: ui.NewSignal(tc.start), n: ui.NewSignal(0), f: ui.NewSignal(0.0), tags: ui.NewSignalFunc([]string(nil), nil), slot: ui.NewSignal(pixel.Slot(0))}
			off := ui.NewSignal(false)
			w := view(t, 400, 300, func() {
				tc.build(&v).Disabled(off)
				ui.Box().Style(style.Size(4, 4)).Label("elsewhere")
			})
			now := func() string {
				return fmt.Sprint(v.s.Peek(), v.n.Peek(), v.f.Peek(), v.tags.Peek(), v.slot.Peek(), v.events)
			}
			w.Click(tc.label)
			if tc.name == "EditableText" {
				w.Key(0, ui.KeyEnter)
			}
			uitest.Set(w, off, true)
			// A popup closes one frame after its control turns off.
			w.Frame()
			if w.Shows("A") && tc.name != "Segmented" && tc.name != "SlotPicker" {
				t.Fatal("a disabled control's popup stayed open")
			}
			// Focused counts ancestors: only a shared one may hold it.
			if w.Focused(tc.label) && !w.Focused("elsewhere") {
				t.Fatal("a disabled control kept the focus")
			}
			before := now()
			w.Type("1a,")
			w.SetClipboard("12")
			w.Command("paste")
			for _, k := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeySpace, ui.KeyEnter, ui.KeyBackspace} {
				w.Key(0, k)
			}
			w.ClickAt(middle(w.Find(tc.label)))
			if got := now(); got != before {
				t.Fatalf("disabled control changed: %s to %s", before, got)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestInertSteppersTakeNoPress(t *testing.T) {
	n, v := ui.NewSignal(5), ui.NewSignal(5.0)
	w := uitest.Open(t, 600, 100, uitest.Options{Inert: true}, func() {
		ui.Row().Children(func() {
			input.Stepper("Lives", n, input.StepperOptions{Max: 9})
			input.NumberInput("Speed", v, input.NumberInputOptions{Max: 10})
		})
	})
	s, f := w.Find("Lives"), w.Find("Speed")
	// Arrows sit left of a stepper, right of a field.
	use := func() {
		p := ui.Point{X: s.X - 12, Y: s.Y + 8}
		w.Press(p, 0)
		w.Release(p)
		w.ClickAt(ui.Point{X: f.X + f.W + 10, Y: f.Y + 4})
	}
	use()
	if n.Peek() != 5 || v.Peek() != 5 {
		t.Fatalf("inert arrows set %d and %v", n.Peek(), v.Peek())
	}
	uitest.Set(w, w.Inert, false)
	use()
	if n.Peek() != 4 || v.Peek() != 6 {
		t.Fatalf("without the veil the arrows set %d and %v", n.Peek(), v.Peek())
	}
}
