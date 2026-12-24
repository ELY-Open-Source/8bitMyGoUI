package overlay_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func pad(dips float32, fn func()) {
	ui.Column().Style(s.Padding(dips), s.Gap(20), s.Align(s.Start)).Children(fn)
}

func TestPopoverOpensBelowWithANotch(t *testing.T) {
	open := sig(false)
	w := view(t, 640, 400, false, func() {
		pad(40, func() {
			b := btn("MAP", func() { open.Set(!open.Peek()) })
			overlay.Popover("Map", b, open, overlay.PopoverOptions{}, func() { say("You are here.") })
		})
	})
	w.Click("MAP")
	a, p := w.Find("MAP"), w.Find("You are here.")
	if p.Y <= a.Y+a.H {
		t.Fatalf("panel text at %v, anchor %v", p, a)
	}
	// The notch tip sits under the anchor's middle.
	if tip := w.Dots().At(int(a.X+a.W/2)/2, (int(a.Y+a.H)+1)/2); tip != pixel.Edge && tip != pixel.Face {
		t.Fatalf("no notch under the anchor: %v", tip)
	}
	w.Dots().Keep()
	w.Key(0, ui.KeyEscape)
	if open.Peek() || w.Shows("You are here.") {
		t.Fatal("Escape did not close it")
	}
}

func TestTooltipWaitsForRestOrKeyboard(t *testing.T) {
	w := view(t, 640, 400, false, func() {
		pad(80, func() {
			btn("FIRST", func() {})
			overlay.Tooltip("Casts fire", overlay.TooltipOptions{}, func() { btn("FIRE", func() {}) })
		})
	})
	r := w.Find("FIRE")
	w.MoveTo(ui.Point{X: r.X + 4, Y: r.Y + 4})
	w.Advance(300 * time.Millisecond)
	if w.Shows("Casts fire") {
		t.Fatal("the tip showed before 500 ms")
	}
	w.Advance(300 * time.Millisecond)
	if !w.Shows("Casts fire") {
		t.Fatal("the tip did not show after 600 ms")
	}
	w.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 4})
	w.MoveTo(ui.Point{X: 600, Y: 380})
	if w.Shows("Casts fire") {
		t.Fatal("focus from a click kept the tip")
	}
	w.Click("FIRST")
	w.MoveTo(ui.Point{X: 600, Y: 380})
	w.Key(0, ui.KeyTab)
	if !w.Focused("FIRE") || !w.Shows("Casts fire") {
		t.Fatal("keyboard focus did not show the tip")
	}
	w.Dots().Keep()
}

func TestHoverCardStaysWhileThePointerMovesOntoIt(t *testing.T) {
	w := view(t, 640, 400, false, func() {
		pad(40, func() {
			overlay.HoverCard("Aria", overlay.HoverCardOptions{}, func() { say("@aria") }, func() { say("Knight, LV 7") })
		})
	})
	if w.Shows("Knight, LV 7") {
		t.Fatal("the card showed unhovered")
	}
	r := w.Find("@aria")
	w.MoveTo(ui.Point{X: r.X + 4, Y: r.Y + 4})
	w.Frame()
	card := w.Find("Knight, LV 7")
	w.MoveTo(ui.Point{X: card.X + 4, Y: card.Y + 4})
	w.Frame()
	if !w.Shows("Knight, LV 7") {
		t.Fatal("moving onto the card hid it")
	}
	w.MoveTo(ui.Point{X: 600, Y: 380})
	w.Frame()
	w.Frame()
	if w.Shows("Knight, LV 7") {
		t.Fatal("the card stayed after the pointer left")
	}
}

func TestPopconfirmAsksFirst(t *testing.T) {
	yes, no, disabled := 0, 0, sig(false)
	w := view(t, 640, 400, false, func() {
		pad(40, func() {
			overlay.Popconfirm("SELL", "Sell the crown?", func() { yes++ }, overlay.PopconfirmOptions{OnCancel: func() { no++ }}).Disabled(disabled)
		})
	})
	w.Click("SELL")
	w.Click("YES")
	w.Click("SELL")
	w.Click("NO")
	w.Click("SELL")
	w.Key(0, ui.KeyEscape)
	if yes != 1 || no != 2 || w.Shows("Sell the crown?") {
		t.Fatalf("yes %d no %d", yes, no)
	}
	w.Click("SELL")
	disabled.Set(true)
	w.Frame()
	w.Frame()
	if w.Shows("Sell the crown?") {
		t.Fatal("the bubble stayed open as its button turned off")
	}
	w.ClickAt(w.Find("SELL").Center())
	if w.Shows("Sell the crown?") {
		t.Fatal("a disabled popconfirm opened")
	}
}

func TestCoachmarkCountsAndGoesOn(t *testing.T) {
	next, step := 0, sig(2)
	w := view(t, 640, 400, false, func() {
		pad(40, func() {
			b := btn("INVENTORY", func() {})
			overlay.Coachmark(b, "Your items live here.", step.Get, pixel.Fixed(3), func() { next++ })
		})
	})
	if !w.Shows("2/3") || w.Find("Your items live here.").Y <= w.Find("INVENTORY").Y {
		t.Fatalf("texts %q", w.Texts())
	}
	w.Click("NEXT ▶")
	if next != 1 {
		t.Fatal("NEXT did not report")
	}
	w.Dots().Keep()
	uitest.Set(w, step, 3)
	if !w.Shows("3/3") {
		t.Fatalf("the step did not follow: %q", w.Texts())
	}
}

func TestSpotlightDimsAllButTheTarget(t *testing.T) {
	w := view(t, 640, 400, false, func() {
		pad(60, func() {
			b := btn("SHOP", func() {})
			overlay.Spotlight(b, "Buy potions here.", overlay.SpotlightOptions{})
		})
	})
	w.Frame()
	r := w.Find("SHOP")
	if in := count(w, r, pixel.Ink); in > int(r.W*r.H)/16 {
		t.Fatalf("%d Ink dots veil the target", in)
	}
	far := ui.Rect{X: 400, Y: 300, W: 100, H: 60}
	if n := count(w, far, pixel.Ink); n < int(far.W*far.H)/8 {
		t.Fatalf("only %d Ink dots far from the target", n)
	}
	if !w.Shows("Buy potions here.") {
		t.Fatal("no caption")
	}
	w.Dots().Keep()
}

func TestPopoverRefusesNegativeWidth(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a negative width did not panic")
		}
	}()
	view(t, 200, 100, false, func() {
		b := btn("X", func() {})
		overlay.Popover("X", b, sig(false), overlay.PopoverOptions{Width: -1}, func() {})
	})
}

func TestPopconfirmParksFocusAsItTurnsOff(t *testing.T) {
	disabled := sig(false)
	w := view(t, 640, 400, false, func() {
		pad(40, func() {
			overlay.Popconfirm("SELL", "Sell?", func() {}, overlay.PopconfirmOptions{}).Disabled(disabled)
			say("elsewhere")
		})
	})
	w.Click("SELL")
	w.Key(0, ui.KeyTab)
	disabled.Set(true)
	w.Frame()
	if w.Focused("SELL") && !w.Focused("elsewhere") {
		t.Fatal("the focus came back to the button as it turned off")
	}
}
