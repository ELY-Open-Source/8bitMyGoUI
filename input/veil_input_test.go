package input_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// veilCase is a control, its value, key and drag.
type veilCase struct {
	label string
	build func()
	value func() string
	key   ui.Key
	// dx, dy move the pointer; zeros skip the drag.
	dx, dy float32
}

func reel() []input.Option {
	return []input.Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}, {ID: "d", Label: "D"}}
}

func veilCases() map[string]func() veilCase {
	return map[string]func() veilCase{
		"Knob": func() veilCase {
			v := ui.NewSignal(50.0)
			return veilCase{"Gain", func() { input.Knob("Gain", v, input.KnobOptions{Max: 100}) },
				func() string { return fmt.Sprint(v.Peek()) }, ui.KeyUp, 0, -20}
		},
		"RangeSlider": func() veilCase {
			lo, hi := ui.NewSignal(20.0), ui.NewSignal(80.0)
			return veilCase{"Band low", func() { input.RangeSlider("Band", lo, hi, input.RangeSliderOptions{Max: 100}) },
				func() string { return fmt.Sprint(lo.Peek(), hi.Peek()) }, ui.KeyRight, 20, 0}
		},
		"SlotPicker": func() veilCase {
			v := ui.NewSignal("b")
			return veilCase{"Reel", func() { input.SlotPicker("Reel", v, reel()) }, v.Peek, ui.KeyDown, 0, -40}
		},
		"NumberInput": func() veilCase {
			v := ui.NewSignal(5.0)
			return veilCase{"Lives", func() { input.NumberInput("Lives", v, input.NumberInputOptions{Max: 9}) },
				func() string { return fmt.Sprint(v.Peek()) }, ui.KeyUp, 0, 0}
		},
		"Joystick": func() veilCase {
			var x, y float64
			return veilCase{"Stick", func() { input.Joystick("Stick", func(a, b float64) { x, y = a, b }) },
				func() string { return fmt.Sprintf("%.2f %.2f", x, y) }, ui.KeyRight, 12, 0}
		},
	}
}

// veiled puts build where a busy component puts its content.
func veiled(inert *ui.Signal[bool], build func()) {
	ui.Column().Disabled(inert).Children(func() { pixel.Scope(pixel.Settings{Inert: inert.Get}, build) })
}

// underVeil opens build where the test raises a veil.
func underVeil(t *testing.T, build func()) (*uitest.Window, *ui.Signal[bool]) {
	t.Helper()
	inert := ui.NewSignal(false)
	return view(t, 400, 300, func() { veiled(inert, build) }), inert
}

func TestVeilsStopDragsAndKeys(t *testing.T) {
	ran := 0
	for name, mk := range veilCases() {
		t.Run(name, func(t *testing.T) {
			ran++
			if tc := mk(); tc.dx != 0 || tc.dy != 0 {
				w, inert := underVeil(t, tc.build)
				p := middle(w.Find(tc.label))
				start := tc.value()
				w.Press(p, 0)
				w.MoveTo(ui.Point{X: p.X + tc.dx, Y: p.Y + tc.dy})
				moved := tc.value()
				if moved == start {
					t.Fatalf("the drag did nothing to %s", start)
				}
				inert.Set(true)
				far := ui.Point{X: p.X + 2*tc.dx, Y: p.Y + 2*tc.dy}
				w.MoveTo(far)
				// A stick let go is centered; values stay.
				if got := tc.value(); got != moved && got != "0.00 0.00" {
					t.Errorf("a drag under the veil moved %s to %s", moved, got)
				}
				w.Release(far)
			}
			tc := mk()
			w, inert := underVeil(t, tc.build)
			w.Key(0, ui.KeyTab)
			before := tc.value()
			inert.Set(true)
			w.Key(0, tc.key)
			if got := tc.value(); got != before {
				t.Errorf("a key in the veil's first frame moved %s to %s", before, got)
			}
			// The key works again once the veil lifts.
			uitest.Set(w, inert, false)
			w.Key(0, tc.key)
			if tc.value() == before {
				t.Error("the key does nothing after the veil")
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestSlotPickerWheelStopsUnderAVeil(t *testing.T) {
	v := ui.NewSignal("b")
	w, inert := underVeil(t, func() { input.SlotPicker("Reel", v, reel()) })
	uitest.Set(w, inert, true)
	p := middle(w.Find("Reel"))
	w.Scroll(p, 0, 100)
	if v.Peek() != "b" {
		t.Fatalf("the wheel turned a veiled reel to %s", v.Peek())
	}
	uitest.Set(w, inert, false)
	w.Scroll(p, 0, 100)
	if v.Peek() == "b" {
		t.Fatal("the wheel did not turn the reel")
	}
}

func TestVeilStopsHoldsAndPicks(t *testing.T) {
	// HoldButton: Space repeats, and the veil falls before the end.
	for _, veil := range []bool{false, true} {
		confirmed := 0
		w, inert := underVeil(t, func() { input.HoldButton("ERASE", func() { confirmed++ }, input.HoldButtonOptions{}) })
		w.Key(0, ui.KeyTab)
		w.KeyPress(0, ui.KeySpace)
		for i := range 30 {
			if i == 8 && confirmed != 0 {
				t.Fatal("the hold ended before the veil could fall")
			}
			if i == 8 && veil {
				inert.Set(true)
			}
			w.Advance(50 * time.Millisecond)
			w.KeyRepeat(0, ui.KeySpace)
		}
		if want := map[bool]int{false: 1, true: 0}[veil]; confirmed != want {
			t.Fatalf("veil %v: a hold confirmed %d times", veil, confirmed)
		}
	}
	// Autocomplete and Combobox: Tab or Enter as the veil falls.
	for name, tc := range map[string]struct {
		key   ui.Key
		build func(v *ui.Signal[string])
	}{
		"Autocomplete": {ui.KeyTab, func(v *ui.Signal[string]) {
			input.Autocomplete("Hero", v, []string{"Quux"}, input.AutocompleteOptions{})
		}},
		"Combobox": {ui.KeyEnter, func(v *ui.Signal[string]) {
			input.Combobox("Hero", v, []string{"Quux"}, input.ComboboxOptions{})
		}},
	} {
		v := ui.NewSignal("")
		w, inert := underVeil(t, func() { tc.build(v) })
		w.Key(0, ui.KeyTab)
		w.Type("Qu")
		inert.Set(true)
		w.Key(0, tc.key)
		if v.Peek() != "Qu" {
			t.Errorf("%s: a key as the veil fell made %q", name, v.Peek())
		}
	}
}

func TestVeilStopsTyping(t *testing.T) {
	tokens := func(_ *ui.Signal[string], tags *ui.Signal[[]string]) {
		input.TokenField("Tags", tags, input.TokenFieldOptions{})
	}
	for name, tc := range map[string]struct {
		build func(v *ui.Signal[string], tags *ui.Signal[[]string])
		// last is the key or text coming with the veil.
		last string
	}{
		"TextInput": {func(v *ui.Signal[string], _ *ui.Signal[[]string]) {
			input.TextInput("Name", v, input.TextInputOptions{})
		}, "Z"},
		"TokenField":       {tokens, "enter"},
		"TokenField comma": {tokens, ","},
		"EditableText": {func(v *ui.Signal[string], _ *ui.Signal[[]string]) {
			input.EditableText("Hero", v, input.EditableTextOptions{})
		}, "enter"},
	} {
		v, tags := ui.NewSignal("before"), ui.NewSignalFunc([]string{}, slices.Equal[[]string])
		w, inert := underVeil(t, func() { tc.build(v, tags) })
		w.Key(0, ui.KeyTab)
		if name == "EditableText" {
			w.Key(0, ui.KeyEnter)
		}
		w.Type("ab")
		inert.Set(true)
		if tc.last == "enter" {
			w.Key(0, ui.KeyEnter)
		} else {
			w.Type(tc.last)
		}
		if want := map[string]string{"TextInput": "beforeab", "EditableText": "before"}[name]; want != "" && v.Peek() != want || len(tags.Peek()) != 0 {
			t.Errorf("%s: a key as the veil fell left %q, tags %q", name, v.Peek(), tags.Peek())
		}
	}
}

func TestRadioGroupSpaceAsAVeilFallsTurnsNothing(t *testing.T) {
	sel := ui.NewSignal("a")
	w, inert := underVeil(t, func() { input.RadioGroup(reel(), sel, input.RadioGroupOptions{}) })
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyDown)
	// Focus stays on B as the caller sets A again.
	uitest.Set(w, sel, "a")
	inert.Set(true)
	w.Key(0, ui.KeySpace)
	if sel.Peek() != "a" {
		t.Fatalf("Space as the veil fell chose %s", sel.Peek())
	}
}

func TestEditorKeepsTheCallersValueAsAVeilFalls(t *testing.T) {
	v := ui.NewSignal("before")
	w, inert := underVeil(t, func() { input.TextInput("Text", v, input.TextInputOptions{}) })
	w.Key(0, ui.KeyTab)
	// The caller writes as the veil falls on a letter.
	v.Set("server")
	inert.Set(true)
	w.Type("x")
	if v.Peek() != "server" {
		t.Fatalf("the caller's value became %q", v.Peek())
	}
}

func TestHandlersActNotAsAVeilFalls(t *testing.T) {
	// PinInput: a digit typed as the veil or Disabled falls.
	for _, kind := range []string{"inert", "disabled"} {
		v, off, complete := ui.NewSignal("123"), ui.NewSignal(false), 0
		w, inert := underVeil(t, func() {
			input.PinInput("PIN", v, input.PinInputOptions{OnComplete: func(string) { complete++ }}).Disabled(off)
		})
		w.Key(0, ui.KeyTab)
		map[string]*ui.Signal[bool]{"inert": inert, "disabled": off}[kind].Set(true)
		w.Type("4")
		if v.Peek() != "123" || complete != 0 {
			t.Errorf("PinInput %s: %q, complete %d", kind, v.Peek(), complete)
		}
	}
	// CheatCode: the code's last key comes with the veil.
	wins := 0
	w, inert := underVeil(t, func() {
		input.CheatCode("Code", func() { wins++ }, input.CheatCodeOptions{Sequence: []ui.Key{ui.KeyB, ui.KeyA}})
	})
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyB)
	inert.Set(true)
	w.Key(0, ui.KeyA)
	if wins != 0 {
		t.Errorf("the code unlocked under the veil %d times", wins)
	}
	// The veil forgot the trail, so A alone wins nothing.
	uitest.Set(w, inert, false)
	w.Key(0, ui.KeyA)
	if wins != 0 {
		t.Error("the trail outlived the veil")
	}
	// SlotPicker: a wheel notch comes with the veil.
	slot := ui.NewSignal("a")
	w, inert = underVeil(t, func() { input.SlotPicker("Slots", slot, reel()) })
	p := middle(w.Find("Slots"))
	inert.Set(true)
	w.Scroll(p, 0, 40)
	if slot.Peek() != "a" {
		t.Errorf("the wheel turned a veiled reel to %s", slot.Peek())
	}
}

func TestComboboxPicksNothingAsAVeilFalls(t *testing.T) {
	for _, kind := range []string{"none", "inert", "disabled"} {
		off, v, chosen := ui.NewSignal(false), ui.NewSignal(""), 0
		w, inert := underVeil(t, func() {
			input.Combobox("Combo", v, []string{"Alpha", "Beta"}, input.ComboboxOptions{OnChoose: func(string) { chosen++ }}).Disabled(off)
		})
		w.Key(0, ui.KeyTab)
		w.Key(0, ui.KeyDown)
		p := middle(w.Find("Beta"))
		// The press comes before the veil, the release after.
		w.Press(p, 0)
		if kind != "none" {
			map[string]*ui.Signal[bool]{"inert": inert, "disabled": off}[kind].Set(true)
		}
		w.Release(p)
		if kind == "none" {
			if v.Peek() != "Beta" || chosen != 1 {
				t.Errorf("a live list picked %q, %d times", v.Peek(), chosen)
			}
		} else if v.Peek() != "" || chosen != 0 {
			t.Errorf("%s: picked %q, %d times", kind, v.Peek(), chosen)
		}
	}
}
