package desk_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestShutdownScreenSaysItIsSafe(t *testing.T) {
	tt := view(t, 700, 300, newWorld(), func() { desk.ShutdownScreen(desk.ShutdownScreenOptions{}) })
	find(t, tt, "IT'S NOW SAFE TO TURN OFF YOUR COMPUTER.")
}

func TestBootScreenCountsThenPrints(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		wd := newWorld()
		wd.reduce = reduce
		done := 0
		tt := view(t, 700, 400, wd, func() {
			desk.BootScreen("BIOS", []string{"A", "B", "C"}, desk.BootScreenOptions{OnDone: func() { done++ }})
		})
		x, y, w, _ := dots(find(t, tt, "BIOS"))
		// POST lines print in Faint, one each, under the count.
		lines := func() int {
			n := 0
			for i := range 3 {
				if count(tt.Image(), x, y+6+(3+i)*16, w, 16, pixel.Faint) > 0 {
					n++
				}
			}
			return n
		}
		first := lines()
		later(tt, 2*time.Second)
		if done != 1 || lines() != 3 || reduce != (first == 3) {
			t.Errorf("reduce %v: done %d, %d lines at first, %d after", reduce, done, first, lines())
		}
		later(tt, time.Second)
		if done != 1 {
			t.Errorf("reduce %v: done reported %d times", reduce, done)
		}
	}
}

func TestScreensaverWakesOnAnyInput(t *testing.T) {
	for _, wake := range []string{"key", "alt", "click", "move"} {
		wd := newWorld()
		on, woke := ui.NewSignal(false), 0
		tt := view(t, 600, 400, wd, func() {
			input.Button("SAVER", func() { on.Set(true) }, input.ButtonOptions{})
			desk.Screensaver("LOGO", on, desk.ScreensaverOptions{OnClose: func() { woke++ }})
		})
		click(t, tt, "SAVER")
		if !on.Peek() || !tt.Focused("LOGO") {
			t.Fatalf("%s: the saver did not take over", wake)
		}
		// A small nudge of the pointer is not a wake.
		tt.MoveTo(ui.Point{X: 300, Y: 200})
		tt.MoveTo(ui.Point{X: 304, Y: 200})
		before := moves(tt)
		switch wake {
		case "key":
			tt.Key(0, ui.KeyA)
		case "alt":
			tt.CodeDown(ui.Alt, ui.CodeAltLeft)
			tt.CodeUp(0, ui.CodeAltLeft)
		case "click":
			tt.ClickAt(ui.Point{X: 10, Y: 10})
		case "move":
			tt.MoveTo(ui.Point{X: 380, Y: 300})
		}
		tt.Frame()
		if on.Peek() || woke != 1 || !before {
			t.Errorf("%s: on %v, woke %d, logo moved %v", wake, on.Peek(), woke, before)
		}
		if !tt.Focused("SAVER") {
			t.Errorf("%s: the focus did not come back", wake)
		}
	}
}

func TestLockScreenOpensOnAKeyNotAMove(t *testing.T) {
	wd := newWorld()
	locked, open := ui.NewSignal(true), 0
	tt := view(t, 600, 400, wd, func() {
		desk.LockScreen("Lock", locked, desk.LockScreenOptions{OnClose: func() { open++ }})
	})
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.MoveTo(ui.Point{X: 300, Y: 300})
	tt.Frame()
	if !locked.Peek() {
		t.Fatal("a move unlocked it")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if locked.Peek() || open != 1 {
		t.Fatalf("Space left it locked %v, %d unlocks", locked.Peek(), open)
	}
}
