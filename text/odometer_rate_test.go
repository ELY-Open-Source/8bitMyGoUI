package text_test

import (
	"bytes"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

func TestOdometerRollsToValue(t *testing.T) {
	value := ui.NewSignal(5)
	w := open(t, 300, 100, func() { text.Odometer(value.Get, text.OdometerOptions{Digits: 2}) })
	digits := func() (out []pixel.Slot) {
		d := w.Dots()
		for y := range pixel.LineHeight + 2 {
			for x := range 20 {
				out = append(out, d.At(x, y))
			}
		}
		return out
	}
	five := digits()
	uitest.Set(w, value, 6)
	if !w.Shows("6") {
		t.Fatalf("the name stayed: %q", w.Texts())
	}
	// One step at 15 fps, S5's fastest.
	w.Advance(51 * time.Millisecond)
	mid := digits()
	w.Advance(time.Second)
	six := digits()
	if slices.Equal(six, five) || slices.Equal(mid, five) || slices.Equal(mid, six) {
		t.Fatal("the odometer did not roll from 5 through a step to 6")
	}
}

func TestOdometerGrowsWithItsValue(t *testing.T) {
	value := ui.NewSignal(99)
	w := open(t, 300, 100, func() { text.Odometer(value.Get, text.OdometerOptions{}) })
	if _, _, wide, _ := w.Box("99"); wide != 20 {
		t.Fatalf("two digits are %d dots wide", wide)
	}
	uitest.Set(w, value, 100)
	if _, _, wide, _ := w.Box("100"); wide != 30 {
		t.Fatalf("three digits are %d dots wide", wide)
	}
}

func TestOdometerHoldsMaxIntAndRollsWithinS5(t *testing.T) {
	open(t, 400, 100, func() { text.Odometer(pixel.Fixed(math.MaxInt), text.OdometerOptions{}) })
	value := ui.NewSignal(0)
	w := open(t, 400, 100, func() { text.Odometer(value.Get, text.OdometerOptions{Digits: 3}) })
	uitest.Set(w, value, 999)
	// S5: a second of rolling changes at most 15 times.
	changes, last := 0, bytes.Clone(w.Image().Pix)
	for range 60 {
		w.Frame()
		if !bytes.Equal(last, w.Image().Pix) {
			changes++
			last = append(last[:0], w.Image().Pix...)
		}
	}
	if changes > 15 || changes == 0 {
		t.Fatalf("the odometer changed %d times in a second", changes)
	}
}

func TestOdometerShowsBigIntsExactly(t *testing.T) {
	cell := func(v, digits int) (out []pixel.Slot) {
		d := open(t, 400, 100, func() { text.Odometer(pixel.Fixed(v), text.OdometerOptions{Digits: digits}) }).Dots()
		// The last digit's 10-dot cell.
		for y := range 18 {
			for x := range 10 {
				out = append(out, d.At(10*(digits-1)+x, y))
			}
		}
		return out
	}
	// 2^53+1 ends in 3; a float rounds it away.
	if !slices.Equal(cell(9007199254740993, 16), cell(3, 1)) {
		t.Fatal("9007199254740993 does not end in a drawn 3")
	}
}

func TestOdometerRollsHomeOnBigInts(t *testing.T) {
	value := ui.NewSignal(0)
	w := open(t, 400, 100, func() { text.Odometer(value.Get, text.OdometerOptions{Digits: 16}) })
	uitest.Set(w, value, 9007199254740993)
	w.Advance(400 * time.Second / 15)
	// Floats stall short of 2^53+1; the roll must still land.
	ref := open(t, 400, 100, func() { text.Odometer(pixel.Fixed(9007199254740993), text.OdometerOptions{Digits: 16}) })
	if !bytes.Equal(w.Image().Pix, ref.Image().Pix) {
		t.Fatal("the roll never landed on 9007199254740993")
	}
	if w.Timers() != 0 || w.FrameRequested() {
		t.Fatal("at rest the odometer still asks for frames")
	}
}
