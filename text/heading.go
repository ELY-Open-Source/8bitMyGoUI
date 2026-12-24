package text

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type HeadingOptions struct {
	// Level 1–3 draws at ×3, ×2, ×1; zero means 1.
	Level int
	Slot  pixel.Slot
}

// Heading is a title with a 1-dot Shade shadow.
func Heading[S ui.StringValue](s S, o HeadingOptions) ui.Element {
	read := words("Heading", s, o.Slot)
	level := pixel.Or("Heading Level", o.Level, 1)
	if level > 3 {
		panic(fmt.Sprintf("text: Heading Level %d outside 1–3", level))
	}
	k, sc := pixel.K(), 4-level
	return block(k, read, wide(sc, 1), pixel.LineHeight*sc+1, func(g pixel.Canvas, s string) {
		g.Text(1, 1, s, pixel.Shade, sc)
		g.Text(0, 0, s, o.Slot, sc)
	})
}
