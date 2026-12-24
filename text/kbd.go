package text

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type KbdOptions struct {
	// Pressed follows; nil is up.
	Pressed func() bool
}

// Kbd is a keycap with depth; Pressed sinks it.
func Kbd[L ui.StringValue](label L, o KbdOptions) ui.Element {
	k, read, pressed := pixel.K(), words("Kbd", label), pixel.Flag(o.Pressed)
	face := pixel.LineHeight + 2
	return block(k, read, wide(1, 10), face+3, func(g pixel.Canvas, s string) {
		top := 0
		if pressed.Peek() {
			top = 2
		}
		g.Frame(0, 2, g.W, face+1, pixel.Flat, pixel.Shade)
		g.Frame(0, top, g.W, face, pixel.Raised, pixel.Face)
		g.Text(5, top+1, s, pixel.Ink, 1)
	}, func() { pressed.Get() })
}
