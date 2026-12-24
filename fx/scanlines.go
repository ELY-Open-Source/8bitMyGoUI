package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ScanlinesOptions struct {
	// Slot shades the rows; zero means Shade.
	Slot pixel.Slot
}

// Scanlines shades every other row of content at half strength.
func Scanlines(o ScanlinesOptions, content func()) ui.Element {
	checkContent("Scanlines", content)
	checkSlot("Scanlines", "", o.Slot)
	return cover(pixel.K(), ui.Column(), func(g pixel.Canvas) {
		for y := 1; y < g.H; y += 2 {
			g.Checker(0, y, g.W, 1, slotOr(o.Slot, pixel.Shade))
		}
	}, content)
}
