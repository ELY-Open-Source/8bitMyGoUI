package overlay_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestPopconfirmGivesPopupFocusBackAfterAVeil(t *testing.T) {
	inert := sig(false)
	w := view(t, 400, 300, false, func() {
		pixel.Scope(pixel.Settings{Inert: inert.Get}, func() {
			overlay.Popconfirm("DELETE", "Sure?", func() {}, overlay.PopconfirmOptions{})
		})
		say("Elsewhere")
	})
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyEnter)
	w.Key(0, ui.KeyTab)
	// Focus in the popup, not the root that holds everything.
	if !w.Focused("NO") || w.Focused("Elsewhere") {
		t.Fatalf("focus is not in the popup: %q", w.Texts())
	}
	inert.Set(true)
	w.Frame()
	inert.Set(false)
	w.Frame()
	w.Frame()
	w.Key(0, ui.KeyEnter)
	if !w.HasText("Sure?") {
		t.Fatal("the button did not get its focus back after the veil")
	}
}

func TestSheetPullStopsUnderAVeil(t *testing.T) {
	open, inert := sig(true), sig(false)
	w := view(t, 400, 400, false, func() {
		pixel.Scope(pixel.Settings{Inert: inert.Get}, func() {
			overlay.Sheet("Bag", open, overlay.SheetOptions{}, func() { say("Potion") })
		})
	})
	w.Advance(1e9)
	r := w.Find("Bag")
	w.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 10}, 0)
	w.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + 60})
	inert.Set(true)
	w.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + 200})
	w.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + 200})
	if !open.Peek() {
		t.Fatal("a pull under the veil closed the sheet")
	}
}

func TestPauseMenuPicksNothingAsAVeilFalls(t *testing.T) {
	paused, inert, chose := sig(true), sig(false), ""
	w := view(t, 640, 400, false, func() {
		pixel.Scope(pixel.Settings{Inert: inert.Get}, func() {
			overlay.PauseMenu(paused, overlay.PauseMenuOptions{OnAction: func(id string) { chose = id }})
		})
	})
	inert.Set(true)
	w.Key(0, ui.KeyEnter)
	if chose != "" {
		t.Fatalf("Enter as the veil fell chose %q", chose)
	}
}
