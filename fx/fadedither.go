package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FadeDitherOptions struct {
	// Slot covers the content; zero means the darkest slot.
	Slot pixel.Slot
}

// FadeDither covers content through Bayer levels, or uncovers it.
func FadeDither[V ui.BoolValue](covered V, o FadeDitherOptions, content func()) ui.Element {
	on := flag("FadeDither", "covered", covered)
	checkContent("FadeDither", content)
	checkSlot("FadeDither", "", o.Slot)
	k, e := pixel.K(), ui.Column()
	m := pixel.Toward(e, on.Get, 12, 8)
	return cover(k, e, func(g pixel.Canvas) {
		g.Veil(0, 0, g.W, g.H, slotOr(o.Slot, dark(k.Palette().Peek())), 2*g.Slide(m))
	}, content)
}
