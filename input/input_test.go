package input_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func view(t *testing.T, w, h float32, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{}, build)
}

func none() {}

func middle(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

// slots are the palette slots of a box's dots.
func slots(w *uitest.Window, r ui.Rect) (out []pixel.Slot) {
	d := w.Dots()
	for y := int(r.Y) / 2; y < int(r.Y+r.H)/2; y++ {
		for x := int(r.X) / 2; x < int(r.X+r.W)/2; x++ {
			out = append(out, d.At(x, y))
		}
	}
	return out
}

// ink is where a box holds Ink, ignoring its background.
func ink(w *uitest.Window, r ui.Rect) (out []bool) {
	for _, s := range slots(w, r) {
		out = append(out, s == pixel.Ink)
	}
	return out
}

func TestIconButtonNeedsAName(t *testing.T) {
	view(t, 100, 100, func() {
		uitest.MustPanic(t, "input: IconButton needs a name", func() {
			input.IconButton(pixel.Fixed(icon.Star), "", none, input.IconButtonOptions{})
		})
	})
}

func TestIconButtonFollowsItsIconAndName(t *testing.T) {
	art, name, clicks := ui.NewSignal(icon.Eye), ui.NewSignal("Show"), 0
	w := view(t, 100, 100, func() {
		input.IconButton(art.Get, name, func() { clicks++ }, input.IconButtonOptions{Variant: pixel.Fixed(input.Primary)})
	})
	if _, _, wide, high := w.Box("Show"); wide != high || wide != pixel.LineHeight+4 {
		t.Errorf("an icon button is %d×%d dots", wide, high)
	}
	before := slots(w, w.Find("Show"))
	if !slices.Contains(before, pixel.Accent) {
		t.Error("a primary icon button has no Accent face")
	}
	uitest.Set(w, art, icon.EyeOff)
	uitest.Set(w, name, "Hide")
	if slices.Equal(before, slots(w, w.Find("Hide"))) {
		t.Error("the new icon was not drawn")
	}
	w.Click("Hide")
	if clicks != 1 {
		t.Errorf("one click ran the action %d times", clicks)
	}
}

func TestButtonGroupIsOneTabStop(t *testing.T) {
	var got []string
	w := view(t, 400, 100, func() {
		input.ButtonGroup([]input.Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}},
			func(id string) { got = append(got, id) }, input.ButtonGroupOptions{Label: "Command"})
		input.Button("after", none, input.ButtonOptions{})
	})
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyEnter)
	if !slices.Equal(got, []string{"b"}) {
		t.Fatalf("Tab, Right, Enter clicked %v", got)
	}
	w.Key(0, ui.KeyTab)
	if !w.Focused("after") {
		t.Fatal("Tab did not leave the group")
	}
	// Neighbors share one edge.
	ax, _, wide, _ := w.Box("A")
	if bx, _, _, _ := w.Box("B"); bx != ax+wide-1 {
		t.Errorf("B starts at %d, want %d", bx, ax+wide-1)
	}
	view(t, 100, 100, func() {
		uitest.MustPanic(t, `input: ButtonGroup "Twins" duplicate key a (keys must be unique)`, func() {
			input.ButtonGroup([]input.Option{{ID: "a"}, {ID: "a"}}, func(string) {}, input.ButtonGroupOptions{Label: "Twins"})
		})
	})
}

func TestSlidersDragKeysAndSteps(t *testing.T) {
	v, s, f := ui.NewSignal(0.0), ui.NewSignal(0.0), ui.NewSignal(0.0)
	low, high, off := ui.NewSignal(20.0), ui.NewSignal(60.0), ui.NewSignal(false)
	w := view(t, 500, 300, func() {
		ui.Column().Style(style.Gap(10), style.Align(style.Start)).Children(func() {
			input.Slider("vol", v, input.SliderOptions{Width: 100}).Disabled(off)
			input.StepSlider("speed", s, input.StepSliderOptions{Min: 0, Max: 100, Step: 20, Width: 100})
			input.RangeSlider("lv", low, high, input.RangeSliderOptions{Min: 0, Max: 100, Width: 100})
			input.Fader("master", f, input.FaderOptions{Height: 50})
		})
	})
	r := w.Find("vol")
	w.ClickAt(ui.Point{X: r.X + r.W*0.75, Y: r.Y + r.H/2})
	if v.Peek() < 0.7 || v.Peek() > 0.8 {
		t.Fatalf("a click three quarters along set %v", v.Peek())
	}
	w.Key(0, ui.KeyHome)
	w.Key(0, ui.KeyRight)
	if v.Peek() != 0.05 {
		t.Fatalf("Home then Right gave %v, want 0.05", v.Peek())
	}
	sr := w.Find("speed")
	w.ClickAt(ui.Point{X: sr.X + 100*2*0.33, Y: sr.Y + sr.H/2})
	if s.Peek() != 40 {
		t.Fatalf("a third along snapped to %v, want 40", s.Peek())
	}
	w.Key(0, ui.KeyRight)
	if s.Peek() != 60 || !w.Shows("60") {
		t.Fatalf("Right stepped to %v, shown %v, want 60", s.Peek(), w.Shows("60"))
	}
	p := middle(w.Find("lv low"))
	w.Press(p, 0)
	w.MoveTo(ui.Point{X: p.X + 184, Y: p.Y})
	w.Release(ui.Point{X: p.X + 184, Y: p.Y})
	if low.Peek() != high.Peek() {
		t.Fatalf("dragging low past high left %v and %v", low.Peek(), high.Peek())
	}
	fr := w.Find("master")
	w.ClickAt(ui.Point{X: fr.X + fr.W/2, Y: fr.Y + 2})
	if f.Peek() < 0.9 {
		t.Fatalf("a click at the fader's top set %v", f.Peek())
	}
	off.Set(true)
	uitest.Set(w, v, 0.5)
	w.ClickAt(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
	if v.Peek() != 0.5 {
		t.Fatal("a disabled slider moved")
	}
}

// valueCase is a control on fresh state, and its readers.
type valueCase struct {
	name, label string
	key         ui.Key
	build       func() (el ui.Element, value func() float64, set func())
}

func floatCase(name, label string, key ui.Key, to float64, build func(v *ui.Signal[float64]) ui.Element) valueCase {
	return valueCase{name, label, key, func() (ui.Element, func() float64, func()) {
		v := ui.NewSignal(0.5)
		return build(v), v.Peek, func() { v.Set(to) }
	}}
}

func intCase(name, label string, key ui.Key, build func(v *ui.Signal[int]) ui.Element) valueCase {
	return valueCase{name, label, key, func() (ui.Element, func() float64, func()) {
		v := ui.NewSignal(3)
		return build(v), func() float64 { return float64(v.Peek()) }, func() { v.Set(1) }
	}}
}

func TestOnChangeHearsEachEditAndTheLookFollows(t *testing.T) {
	cases := []valueCase{
		floatCase("Slider", "x", ui.KeyRight, 0.1, func(v *ui.Signal[float64]) ui.Element { return input.Slider("x", v, input.SliderOptions{}) }),
		floatCase("StepSlider", "x", ui.KeyRight, 0.1, func(v *ui.Signal[float64]) ui.Element {
			return input.StepSlider("x", v, input.StepSliderOptions{})
		}),
		floatCase("Fader", "x", ui.KeyUp, 0.1, func(v *ui.Signal[float64]) ui.Element { return input.Fader("x", v, input.FaderOptions{}) }),
		floatCase("Knob", "x", ui.KeyUp, 0.1, func(v *ui.Signal[float64]) ui.Element { return input.Knob("x", v, input.KnobOptions{}) }),
		floatCase("RangeSlider low", "x", ui.KeyRight, 0.1, func(v *ui.Signal[float64]) ui.Element {
			return input.RangeSlider("x", v, ui.NewSignal(0.9), input.RangeSliderOptions{})
		}),
		intCase("Stepper", "x", ui.KeyRight, func(v *ui.Signal[int]) ui.Element { return input.Stepper("x", v, input.StepperOptions{Max: 9}) }),
		intCase("Rating", "x", ui.KeyRight, func(v *ui.Signal[int]) ui.Element { return input.Rating("x", v, input.RatingOptions{}) }),
	}
	ran := 0
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			changes := 0
			var value func() float64
			var set func()
			w := view(t, 400, 200, func() {
				var el ui.Element
				el, value, set = tc.build()
				el.OnChange(func() { changes++ })
			})
			before := value()
			w.Key(0, ui.KeyTab)
			w.Key(0, tc.key)
			if value() <= before || changes != 1 {
				t.Fatalf("a key moved %v to %v with %d changes", before, value(), changes)
			}
			look := slots(w, w.Find(tc.label))
			set()
			w.Frame()
			if changes != 1 {
				t.Errorf("the app's own Set was heard as an edit")
			}
			if slices.Equal(look, slots(w, w.Find(tc.label))) {
				t.Error("a value set from outside does not show")
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestAnEditThatChangesNothingIsSilent(t *testing.T) {
	v, n, changes := ui.NewSignal(1.0), ui.NewSignal(9), 0
	heard := func() { changes++ }
	w := view(t, 400, 200, func() {
		input.Slider("vol", v, input.SliderOptions{}).OnChange(heard)
		input.Stepper("Lives", n, input.StepperOptions{Max: 9}).OnChange(heard)
	})
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyEnd)
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyUp)
	if changes != 0 || v.Peek() != 1 || n.Peek() != 9 {
		t.Errorf("%d changes at the top, %v and %d", changes, v.Peek(), n.Peek())
	}
}

func TestSlideBaseLeavesTheDrawing(t *testing.T) {
	v, changes := ui.NewSignal(0.0), 0
	w := view(t, 300, 100, func() {
		input.SlideBase("dial", v, input.RailOptions{Max: 8, Step: 1}).Style(style.Size(160, 20)).OnChange(func() { changes++ })
	})
	r := w.Find("dial")
	w.ClickAt(ui.Point{X: r.X + 82, Y: r.Y + 5})
	if a, _ := w.AccessNamed("dial"); v.Peek() != 4 || changes != 1 || a.Role != ui.RoleSlider || a.Value != "4" {
		t.Errorf("half way set %v, %d changes, reads %q as %v", v.Peek(), changes, a.Value, a.Role)
	}
}

func TestStepperRepeatsWhileHeld(t *testing.T) {
	n, changes := ui.NewSignal(5), 0
	w := view(t, 300, 100, func() {
		input.Stepper("Lives", n, input.StepperOptions{Min: 0, Max: 20}).OnChange(func() { changes++ })
	})
	r := w.Find("Lives")
	right := ui.Point{X: r.X + r.W + 4 + 12, Y: r.Y + r.H/2}
	w.Press(right, 0)
	if n.Peek() != 6 || changes != 1 {
		t.Fatalf("a press stepped to %d with %d changes", n.Peek(), changes)
	}
	w.Advance(300 * time.Millisecond)
	if n.Peek() != 6 {
		t.Fatalf("repeat began early: %d", n.Peek())
	}
	w.Advance(400 * time.Millisecond)
	w.Release(right)
	if n.Peek() != 9 {
		t.Fatalf("700 ms held gave %d, want 9", n.Peek())
	}
	w.Advance(time.Second)
	if n.Peek() != 9 {
		t.Fatalf("a released arrow went on to %d", n.Peek())
	}
	w.Click("Lives")
	w.Key(0, ui.KeyDown)
	if n.Peek() != 8 {
		t.Fatalf("Down stepped to %d", n.Peek())
	}
	n.Set(30)
	w.Key(0, ui.KeyUp)
	if n.Peek() != 20 {
		t.Fatalf("Up past the top gave %d", n.Peek())
	}
}

func TestStepSliderStaysOnStepsWithinMax(t *testing.T) {
	s := ui.NewSignal(0.0)
	w := view(t, 300, 100, func() {
		input.StepSlider("odd", s, input.StepSliderOptions{Min: 0, Max: 10, Step: 6})
	})
	w.Click("odd")
	w.Key(0, ui.KeyEnd)
	if s.Peek() != 6 {
		t.Fatalf("End went to %v, want the last step 6", s.Peek())
	}
	f := ui.NewSignal(0.0)
	w = view(t, 300, 100, func() {
		input.StepSlider("tenths", f, input.StepSliderOptions{Min: 0, Max: 0.3, Step: 0.1})
	})
	w.Click("tenths")
	w.Key(0, ui.KeyEnd)
	if math.Abs(f.Peek()-0.3) > 1e-9 {
		t.Fatalf("End over tenths went to %v, want 0.3", f.Peek())
	}
}

func TestFieldErrorFollows(t *testing.T) {
	bad := ui.NewSignal("")
	w := view(t, 300, 200, func() {
		input.Field("Call sign", input.FieldOptions{Description: "Shown.", Error: bad.Get}, func() { input.Button("X", none, input.ButtonOptions{}) })
	})
	uitest.Set(w, bad, "Taken!")
	if r := w.Find("Taken!"); r.Y <= w.Find("Shown.").Y {
		t.Error("the error is not below the description")
	}
	uitest.Set(w, bad, "")
	if w.Shows("Taken!") {
		t.Error("the error stayed")
	}
}

func TestCoreControlsPanic(t *testing.T) {
	v, n := ui.NewSignal(0.5), ui.NewSignal(1)
	ran := 0
	view(t, 300, 200, func() {
		for want, fn := range map[string]func(){
			"input: range 2 to 1 is empty":               func() { input.Slider("a", v, input.SliderOptions{Min: 2, Max: 1}) },
			"input: Step -1 is negative":                 func() { input.Knob("a", v, input.KnobOptions{Step: -1}) },
			"pixel: Slider Width -1 is negative":         func() { input.Slider("a", v, input.SliderOptions{Width: -1}) },
			"input: Stepper range 3 to 1 is empty":       func() { input.Stepper("a", n, input.StepperOptions{Min: 3, Max: 1}) },
			"pixel: Rating Max -1 is negative":           func() { input.Rating("a", n, input.RatingOptions{Max: -1}) },
			"input: HoldButton Duration -1ns":            func() { input.HoldButton("a", none, input.HoldButtonOptions{Duration: -1}) },
			"input: unknown Size 9":                      func() { input.Button("a", none, input.ButtonOptions{Size: 9}) },
			"input: unknown Variant 9":                   func() { input.Button("a", none, input.ButtonOptions{Variant: pixel.Fixed(input.Variant(9))}) },
			"input: Button requires non-nil text":        func() { input.Button((func() string)(nil), none, input.ButtonOptions{}) },
			`input: Button "a" requires non-nil onClick`: func() { input.Button("a", nil, input.ButtonOptions{}) },
			"input: RangeSlider low 0.8 above high 0.2": func() {
				input.RangeSlider("a", ui.NewSignal(0.8), ui.NewSignal(0.2), input.RangeSliderOptions{})
			},
		} {
			ran++
			uitest.MustPanic(t, want, fn)
		}
	})
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestStepperHoldsTheAppsValueInRange(t *testing.T) {
	n, changes := ui.NewSignal(30), 0
	w := view(t, 300, 100, func() {
		input.Stepper("Lives", n, input.StepperOptions{Max: 20}).OnChange(func() { changes++ })
	})
	if n.Peek() != 20 {
		t.Errorf("a first value past the top stayed %d", n.Peek())
	}
	uitest.Set(w, n, -5)
	if a, _ := w.AccessNamed("Lives"); n.Peek() != 0 || a.Value != "0" || changes != 0 {
		t.Errorf("a later one became %d, read %q, with %d changes", n.Peek(), a.Value, changes)
	}
}

func TestTabEntersARatingAtItsMark(t *testing.T) {
	n := ui.NewSignal(3)
	w := view(t, 300, 100, func() { input.Rating("Stars", n, input.RatingOptions{}) })
	w.Key(0, ui.KeyTab)
	if a, _ := w.AccessNamed("3/5"); !a.Focused || !a.Checked || n.Peek() != 3 {
		t.Errorf("Tab reads %+v and left %d", a, n.Peek())
	}
}
