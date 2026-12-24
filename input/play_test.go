package input_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// spot is dot x, y of the element labeled l.
func spot(w *uitest.Window, l string, x, y int) ui.Point {
	r := w.Find(l)
	return ui.Point{X: r.X + float32(2*x), Y: r.Y + float32(2*y)}
}

func TestRatingClicksArrowsAndClears(t *testing.T) {
	stars, hearts, changes := ui.NewSignal(0), ui.NewSignal(0), 0
	w := view(t, 400, 200, func() {
		input.Rating("Stars", stars, input.RatingOptions{}).OnChange(func() { changes++ })
		input.Rating("Love", hearts, input.RatingOptions{Max: 3, Hearts: true})
	})
	w.Click("3/5")
	w.Click("3/5")
	if stars.Peek() != 0 {
		t.Fatalf("clicking the rating again left %d", stars.Peek())
	}
	w.Click("4/5")
	w.Key(0, ui.KeyRight)
	if stars.Peek() != 5 || changes != 4 {
		t.Fatalf("click and Right gave %d after %d changes", stars.Peek(), changes)
	}
	w.Key(0, ui.KeyHome)
	if stars.Peek() != 1 {
		t.Fatalf("Home gave %d", stars.Peek())
	}
	// Only a filled mark has an Accent middle dot.
	lit := func(l string) bool {
		x, y, wide, high := w.Box(l)
		return w.Dots().At(x+wide/2, y+high/2) == pixel.Accent
	}
	if !lit("1/5") || lit("2/5") {
		t.Fatal("marks do not show the rating")
	}
	faint := func(l string) (out []bool) {
		for _, s := range slots(w, w.Find(l)) {
			out = append(out, s == pixel.Faint)
		}
		return out
	}
	if slices.Equal(faint("3/5"), faint("3/3")) {
		t.Fatal("hearts look like stars")
	}
}

func TestRatingNavigationNeverClears(t *testing.T) {
	one, five := ui.NewSignal(1), ui.NewSignal(1)
	w := view(t, 400, 200, func() {
		input.Rating("One", one, input.RatingOptions{Max: 1})
		input.Rating("Five", five, input.RatingOptions{})
	})
	w.Click("1/1")
	w.Click("1/1")
	w.Key(0, ui.KeyRight)
	if one.Peek() != 1 {
		t.Fatalf("Right on a lone mark left %d", one.Peek())
	}
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyHome)
	if five.Peek() != 1 {
		t.Fatalf("Home onto the chosen mark left %d", five.Peek())
	}
}

func TestKnobDragsKeysAndSnapsToSixteenAngles(t *testing.T) {
	v, twin := ui.NewSignal(0.5), ui.NewSignal(0.52)
	w := view(t, 400, 200, func() {
		input.Knob("Gain", v, input.KnobOptions{Step: 0.05})
		input.Knob("Twin", twin, input.KnobOptions{})
	})
	if !slices.Equal(ink(w, w.Find("Gain")), ink(w, w.Find("Twin"))) {
		t.Fatal("0.5 and 0.52 share an angle but look apart")
	}
	p := middle(w.Find("Gain"))
	w.Press(p, 0)
	// Each one-dot move is under half a step.
	for i := 1; i <= 16; i++ {
		w.MoveTo(ui.Point{X: p.X, Y: p.Y - float32(2*i)})
	}
	w.Release(ui.Point{X: p.X, Y: p.Y - 32})
	if math.Abs(v.Peek()-0.75) > 1e-9 {
		t.Fatalf("dragging up 16 dots gave %v, want 0.75", v.Peek())
	}
	w.Key(0, ui.KeyDown)
	if math.Abs(v.Peek()-0.7) > 1e-9 {
		t.Fatalf("Down gave %v", v.Peek())
	}
	w.Key(0, ui.KeyEnd)
	if v.Peek() != 1 || slices.Equal(ink(w, w.Find("Gain")), ink(w, w.Find("Twin"))) {
		t.Fatalf("End gave %v, or the pointer did not turn", v.Peek())
	}
}

func TestDPadReportsArms(t *testing.T) {
	var got []input.Direction
	w := view(t, 400, 200, func() { input.DPad("Pad", func(d input.Direction) { got = append(got, d) }) })
	w.ClickAt(spot(w, "Pad", 18, 18))
	w.ClickAt(spot(w, "Pad", 18, 4))
	w.Key(0, ui.KeyRight)
	// The pointer rests on Up; Enter must not click it.
	w.Key(0, ui.KeyEnter)
	if !slices.Equal(got, []input.Direction{input.Up, input.Right}) {
		t.Fatalf("got %v, want up then right", got)
	}
	x, y, _, _ := w.Box("Pad")
	arm := func() pixel.Slot { return w.Dots().At(x+26, y+14) }
	if arm() != pixel.Shade {
		t.Fatal("a key press did not light its arm")
	}
	w.Advance(200 * time.Millisecond)
	if arm() != pixel.Face {
		t.Fatal("the arm stayed down")
	}
}

func TestHoldButtonNeedsTheHold(t *testing.T) {
	confirmed := 0
	w := view(t, 400, 200, func() { input.HoldButton("ERASE", func() { confirmed++ }, input.HoldButtonOptions{}) })
	p := middle(w.Find("ERASE"))
	w.Press(p, 0)
	w.Advance(500 * time.Millisecond)
	if !shows(w, "ERASE", pixel.Accent) {
		t.Fatal("half a hold shows no fill")
	}
	w.Release(p)
	w.Press(p, 0)
	w.Advance(900 * time.Millisecond)
	if confirmed != 0 {
		t.Fatal("letting go did not restart the hold")
	}
	w.Advance(200 * time.Millisecond)
	w.Advance(200 * time.Millisecond)
	w.Release(p)
	if confirmed != 1 {
		t.Fatalf("a full hold confirmed %d times", confirmed)
	}
	// Keys: repeats every 50 ms after a 500 ms delay.
	w.Key(0, ui.KeySpace)
	w.Advance(480 * time.Millisecond)
	for range 6 {
		w.Key(0, ui.KeySpace)
		w.Advance(30 * time.Millisecond)
	}
	// Released at 750 ms; frames continue past one second.
	for range 12 {
		w.Advance(100 * time.Millisecond)
	}
	if confirmed != 1 {
		t.Fatal("keys let go early still confirmed")
	}
	w.Key(0, ui.KeySpace)
	for range 25 {
		w.Advance(50 * time.Millisecond)
		w.Key(0, ui.KeySpace)
	}
	if confirmed != 2 {
		t.Fatalf("a held key confirmed %d times in all", confirmed)
	}
}

func TestKnobStepPanics(t *testing.T) {
	uitest.MustPanic(t, "input: Step -0.1 is negative", func() {
		view(t, 200, 100, func() { input.Knob("K", ui.NewSignal(0.5), input.KnobOptions{Step: -0.1}) })
	})
}
