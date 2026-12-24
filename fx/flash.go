package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FlashOptions struct {
	// Cue follows and flashes each time it changes.
	Cue func() int
	// Slot fills the flash; zero means Lit.
	Slot pixel.Slot
}

// Flash fills content with a slot one step, then half.
func Flash(o FlashOptions, content func()) ui.Element {
	checkContent("Flash", content)
	checkSlot("Flash", "", o.Slot)
	s, e := slotOr(o.Slot, pixel.Lit), ui.Column()
	// Reduce Motion never flashes.
	m := pixel.Cued(e, pixel.Flag(o.Cue).Get, 10, 2)
	return cover(pixel.K(), e, func(g pixel.Canvas) {
		switch g.Shot(m) {
		case 0:
			g.Rect(0, 0, g.W, g.H, s)
		case 1:
			g.Veil(0, 0, g.W, g.H, s, 8)
		}
	}, content)
}
