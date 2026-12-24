package display

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type IconOptions struct {
	Slot  pixel.Slot
	Scale int
	// Label names the icon; empty hides it.
	Label string
}

// Icon draws a sprite at ×1–×4 in an ink slot.
func Icon(sp *pixel.Sprite, o IconOptions) ui.Element {
	name := who("Icon", o.Label)
	if sp == nil {
		panic(missing(name, "sp"))
	}
	k, sc, ink := pixel.K(), scale(o.Scale), slotOr(name, o.Slot, pixel.Ink)
	return art(k, o.Label, k.D(sp.W*sc), k.D(sp.H*sc), func(g pixel.Canvas) { g.Sprite(0, 0, sp, 0, ink, sc) }, nil)
}
