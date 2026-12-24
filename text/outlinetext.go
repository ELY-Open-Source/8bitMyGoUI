package text

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type OutlineTextOptions struct {
	// Slot is the fill; zero means Lit.
	Slot  pixel.Slot
	Scale int
}

// OutlineText rings every glyph dot of s with Edge.
func OutlineText[S ui.StringValue](s S, o OutlineTextOptions) ui.Element {
	k, read, sc := pixel.K(), words("OutlineText", s, o.Slot), scale(o.Scale)
	fill := slotOr(o.Slot, pixel.Lit)
	return block(k, read, wide(sc, 2), pixel.LineHeight*sc+2, func(g pixel.Canvas, s string) {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				g.Text(1+dx, 1+dy, s, pixel.Edge, sc)
			}
		}
		g.Text(1, 1, s, fill, sc)
	})
}
