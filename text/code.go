package text

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CodeOptions struct {
	Slot pixel.Slot
}

// Code is an inline chip on Well, bordered in Edge.
func Code[S ui.StringValue](s S, o CodeOptions) ui.Element {
	k, read := pixel.K(), words("Code", s, o.Slot)
	return block(k, read, wide(1, 6), pixel.LineHeight+2, func(g pixel.Canvas, s string) {
		g.Frame(0, 0, g.W, g.H, pixel.Flat, pixel.Well)
		g.Text(3, 1, s, o.Slot, 1)
	})
}
