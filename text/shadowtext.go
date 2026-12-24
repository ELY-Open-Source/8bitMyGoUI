package text

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ShadowTextOptions struct {
	Slot  pixel.Slot
	Scale int
}

// ShadowText drops a 1-dot Shade shadow behind s.
func ShadowText[S ui.StringValue](s S, o ShadowTextOptions) ui.Element {
	k, read, sc := pixel.K(), words("ShadowText", s, o.Slot), scale(o.Scale)
	return block(k, read, wide(sc, 1), pixel.LineHeight*sc+1, func(g pixel.Canvas, s string) {
		g.Text(1, 1, s, pixel.Shade, sc)
		g.Text(0, 0, s, o.Slot, sc)
	})
}
