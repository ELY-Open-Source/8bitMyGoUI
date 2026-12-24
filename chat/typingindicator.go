package chat

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TypingIndicatorOptions struct {
	// Slot inks the dots; zero means Faint.
	Slot pixel.Slot
}

// TypingIndicator bounces three dots in a bubble while name types.
func TypingIndicator(name string, o TypingIndicatorOptions) ui.Element {
	k := pixel.K()
	ink := o.Slot
	if ink == pixel.Ink {
		ink = pixel.Faint
	}
	return display.Bubble(display.BubbleOptions{Tail: pixel.Fixed(display.Left), At: pixel.Fixed(4)}, func() {
		el := ui.Box().Role(ui.RoleStatus).Label(fmt.Sprintf(k.Msg("typing"), name)).Style(style.Width(k.D(17)), style.Height(k.D(7)))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			// Each dot hops in turn, then a rest step.
			hop := g.Step(6) % 4
			for i := range 3 {
				y := 3
				if hop == i+1 {
					y = 0
				}
				g.Rect(i*7, y, 3, 3, ink)
			}
		}, nil)
	}).Style(style.AlignSelf(style.Start))
}
