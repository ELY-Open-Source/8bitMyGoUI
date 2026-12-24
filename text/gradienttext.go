package text

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type GradientTextOptions struct {
	// Top is zero for AccentLit; Bottom is zero for Accent.
	Top, Bottom pixel.Slot
	Scale       int
}

// GradientText dithers glyph dots from Top down to Bottom.
func GradientText[S ui.StringValue](s S, o GradientTextOptions) ui.Element {
	k, read, sc := pixel.K(), words("GradientText", s, o.Top, o.Bottom), scale(o.Scale)
	top, bottom := slotOr(o.Top, pixel.AccentLit), slotOr(o.Bottom, pixel.Accent)
	return block(k, read, wide(sc, 0), pixel.LineHeight*sc, func(g pixel.Canvas, s string) {
		g.TextBlend(0, 0, s, top, bottom, sc)
	})
}
