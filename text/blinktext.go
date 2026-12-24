package text

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BlinkTextOptions struct {
	Slot  pixel.Slot
	Scale int
	// FPS steps a four-step blink, 4–15; zero means 4.
	FPS int
}

// BlinkText blinks; under Reduce Motion it stays shown.
func BlinkText[S ui.StringValue](s S, o BlinkTextOptions) ui.Element {
	k, read, sc := pixel.K(), words("BlinkText", s, o.Slot), scale(o.Scale)
	fps := rate("BlinkText", read, o.FPS, 4)
	return block(k, read, wide(sc, 0), pixel.LineHeight*sc, func(g pixel.Canvas, s string) {
		if g.Step(fps)%4 < 2 {
			g.Text(0, 0, s, o.Slot, sc)
		}
	})
}
