package desk

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// cover fills the window; keys, clicks, long moves end it.
func cover(k pixel.Kit, text string, open *ui.Signal[bool], onClose func(), moves bool, said *ui.Memo[string], draw func(g pixel.Canvas), reads func()) {
	shown := pixel.Dismissed(open, onClose)
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		// Posted: the press that wakes reaches nothing below.
		wake := func() { ui.Current().Post(func() { shown.Set(false) }) }
		pixel.Paint(k, back, draw, reads)
		// The first move marks the spot; eight dots away wakes.
		var from ui.Point
		seen := false
		// Any button and the wheel end it, as keys do.
		back.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				wake()
			}
		})
		back.OnScroll(func(ui.ScrollEvent) bool {
			wake()
			return false
		})
		if moves {
			back.OnPointerMove(func(x, y float32) {
				at := ui.Point{X: x / k.Dot(), Y: y / k.Dot()}
				if !seen {
					from, seen = at, true
				}
				if dx, dy := at.X-from.X, at.Y-from.Y; dx*dx+dy*dy > 64 {
					wake()
				}
			})
		}
		panel.Focusable().FocusRing(false).Label(text).OnKey(func(ev ui.KeyEvent) bool {
			wake()
			return ev.Key != ui.KeyUnknown // Alt stays the menu bar's
		})
		if said != nil {
			panel.Description(said)
		}
	})
}
