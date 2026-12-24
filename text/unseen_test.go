package text_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// away shows view above and below a long scroll's gap.
func away(t *testing.T, low bool, view func()) *uitest.Window {
	t.Helper()
	gap := func(h float32) { ui.Box().Style(style.Height(h), style.NoShrink(true)) }
	return open(t, 200, 100, func() {
		ui.Column().Style(style.Size(200, 100), style.Overflow(style.Scroll)).Children(func() {
			if low {
				gap(400)
			}
			view()
			gap(800)
		})
	})
}

// corner is where no text of these tests lies.
var corner = ui.Point{X: 190, Y: 90}

// scrolled moves the view by dy DIPs, the pointer aside.
func scrolled(w *uitest.Window, dy float32) {
	w.Scroll(corner, 0, dy)
	w.Frame()
}

func TestChangesOutOfViewKeepTime(t *testing.T) {
	number, word := ui.NewSignal(5), ui.NewSignal("ABCDEFGHIJ")
	odometer := func() { text.Odometer(number.Get, text.OdometerOptions{Digits: 3}) }
	scramble := func() { text.ScrambleText(word, text.ScrambleTextOptions{}) }
	for _, tc := range []struct {
		name string
		view func()
	}{{"odometer", odometer}, {"scramble", scramble}} {
		number.Set(5)
		word.Set("ABCDEFGHIJ")
		w := away(t, false, tc.view)
		at(t, w, 30*step)
		scrolled(w, 400)
		number.Set(900)
		word.Set("KLMNOPQRST")
		at(t, w, 90*step)
		scrolled(w, -400)
		back := bytes.Clone(w.Image().Pix)
		w.Advance(2 * time.Second)
		if !bytes.Equal(back, w.Image().Pix) {
			t.Errorf("%s: four seconds after its change it still moved", tc.name)
		}
		w.Dots().Keep()
	}
}

// A roll nobody sees ends before the next change.
func TestOdometerRollsOnBetweenChangesOutOfView(t *testing.T) {
	number := ui.NewSignal(5)
	odometer := func() { text.Odometer(number.Get, text.OdometerOptions{Digits: 3}) }
	w := away(t, false, odometer)
	uitest.Set(w, number, 900)
	at(t, w, 3*step)
	scrolled(w, 400)
	at(t, w, 60*step)
	number.Set(5)
	scrolled(w, -400)
	ref := away(t, false, odometer)
	if bytes.Equal(w.Image().Pix, ref.Image().Pix) {
		t.Fatal("the way from 900 back to 5 was not shown")
	}
	at(t, w, 120*step)
	if !bytes.Equal(w.Image().Pix, ref.Image().Pix) {
		t.Fatal("the odometer did not end at 5")
	}
}

func TestScrambleMountedOutOfViewKeepsTime(t *testing.T) {
	w := away(t, true, func() { text.ScrambleText("ABCDEFGHIJ", text.ScrambleTextOptions{}) })
	at(t, w, 60*step)
	scrolled(w, 400)
	back := bytes.Clone(w.Image().Pix)
	w.Advance(2 * time.Second)
	if !bytes.Equal(back, w.Image().Pix) {
		t.Fatal("a scramble mounted four seconds ago still moved")
	}
}

// The first scramble waits for Reduce Motion to end.
func TestScrambleBeginsAsReduceMotionEnds(t *testing.T) {
	w := uitest.Open(t, 200, 100, uitest.Options{Now: start, Reduce: true}, func() {
		text.ScrambleText("ABCDEFGHIJ", text.ScrambleTextOptions{})
	})
	at(t, w, 30*step)
	rest := bytes.Clone(w.Image().Pix)
	w.SetReduceMotion(false)
	w.Frame()
	if bytes.Equal(rest, w.Image().Pix) {
		t.Fatal("the text did not scramble")
	}
	at(t, w, 60*step)
	if !bytes.Equal(rest, w.Image().Pix) {
		t.Fatal("the text did not settle")
	}
}

// Each stop out of view ends as one never stopped.
func TestMarqueeRunsOnOutOfView(t *testing.T) {
	marquee := func() { text.Marquee("HELLO", text.MarqueeOptions{Width: 60}) }
	const late = 5 * time.Millisecond
	still := func(w *uitest.Window, on bool) {
		w.SetReduceMotion(on)
		w.Frame()
	}
	for _, tc := range []struct {
		name string
		low  bool
		run  func(w *uitest.Window)
		// lost is how many steps the marquee rested.
		lost int
	}{
		{"mounted there", true, func(w *uitest.Window) {}, 0},
		{"left by the pointer", false, func(w *uitest.Window) {
			at(t, w, 5*step+late)
			w.MoveTo(ui.Point{X: 10, Y: 10})
			at(t, w, 9*step+late)
			scrolled(w, 400)
		}, 4},
		{"stilled there", false, func(w *uitest.Window) {
			at(t, w, 5*step+late)
			scrolled(w, 400)
			at(t, w, 7*step+late)
			still(w, true)
			at(t, w, 10*step+late)
			still(w, false)
		}, 3},
	} {
		w := away(t, tc.low, marquee)
		tc.run(w)
		at(t, w, 40*step+late)
		if tc.low {
			scrolled(w, 400)
		} else {
			scrolled(w, -400)
		}
		at(t, w, 42*step+late)
		ref := away(t, false, marquee)
		at(t, ref, time.Duration(42-tc.lost)*step+late)
		ref.MoveTo(corner)
		dots, want := w.Dots(), ref.Dots()
		for y := range pixel.LineHeight {
			for x := range 60 {
				if dots.At(x, y) != want.At(x, y) {
					t.Fatalf("%s: dot %d,%d is not that of a marquee running on", tc.name, x, y)
				}
			}
		}
	}
}

func TestReduceMotionRestsTheOdometerAndTheShake(t *testing.T) {
	number := ui.NewSignal(5)
	w := uitest.Open(t, 200, 200, uitest.Options{Reduce: true}, func() {
		text.Odometer(number.Get, text.OdometerOptions{Digits: 3})
		text.ShakeText("SHAKE", text.ShakeTextOptions{Seed: 7})
		pixel.Text("SHAKE", pixel.TextOptions{})
	})
	ref := uitest.Open(t, 200, 200, uitest.Options{Reduce: true}, func() {
		text.Odometer(pixel.Fixed(900), text.OdometerOptions{Digits: 3})
		text.ShakeText("SHAKE", text.ShakeTextOptions{Seed: 7})
		pixel.Text("SHAKE", pixel.TextOptions{})
	})
	if uitest.Set(w, number, 900); !bytes.Equal(w.Image().Pix, ref.Image().Pix) {
		t.Error("the odometer rolled")
	}
	d, shake := w.Dots(), pixel.LineHeight+2
	for y := range pixel.LineHeight {
		for x := range pixel.Measure("SHAKE") {
			if d.At(1+x, shake+1+y) != d.At(x, 2*shake+y) {
				t.Fatalf("the shake moved dot %d,%d", x, y)
			}
		}
	}
}
