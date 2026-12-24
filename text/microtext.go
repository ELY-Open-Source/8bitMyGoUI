package text

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type MicroTextOptions struct {
	Slot  pixel.Slot
	Scale int
}

// MicroText draws s upper-cased in micro font; unknown runes panic.
func MicroText[S ui.StringValue](s S, o MicroTextOptions) ui.Element {
	k, read, sc := pixel.K(), words("MicroText", s, o.Slot), scale(o.Scale)
	width := func(s string) int { return pixel.MicroWidth(strings.ToUpper(s)) * sc }
	return block(k, read, width, pixel.MicroHeight*sc, func(g pixel.Canvas, s string) {
		g.Micro(0, 0, strings.ToUpper(s), o.Slot, sc)
	})
}
