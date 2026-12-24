package feedback

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BusyOverlayOptions struct{}

// BusyOverlay veils busy content, whose controls then take no input.
func BusyOverlay[V ui.BoolValue](busy V, o BusyOverlayOptions, content func()) ui.Element {
	need("BusyOverlay", "busy", busy)
	need("BusyOverlay", "content", content)
	k, on := pixel.K(), pixel.Bool(busy)
	return ui.Box().Children(func() {
		body := ui.Box()
		had := false
		// Asked before the content turns off and drops it.
		ui.Watch(on.Get, func(now, _ bool) { had = now && body.FocusWithin() })
		body.Disabled(on).Children(func() { pixel.Scope(pixel.Settings{Inert: on.Get}, content) })
		pixel.Show(on, func() {
			veil := ui.Box().Focusable().FocusRing(false).Role(ui.RoleProgress).Label(k.Msg("wait")).
				Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0))
			if had {
				veil.Focus()
			}
			pixel.Paint(k, veil, func(g pixel.Canvas) {
				g.Checker(0, 0, g.W, g.H, pixel.Back)
				// The spinner doubles in size where it fits.
				sc := max(1, min(2, min(g.W, g.H)/14))
				beads(g, (g.W-12*sc)/2, (g.H-12*sc)/2, sc)
				if veil.FocusVisible() {
					g.FocusMark(0, 0, g.W, g.H)
				}
			}, nil)
		})
	})
}
