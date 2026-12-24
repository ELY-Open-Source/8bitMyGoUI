package display

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SpriteOptions struct {
	Slot  pixel.Slot
	Scale int
	// FPS plays the frames at 4–15; zero shows the first.
	FPS    int
	Mirror bool
	Label  string
}

// Sprite plays a multi-slot sprite, mirrored when asked.
func Sprite(sp *pixel.Sprite, o SpriteOptions) ui.Element {
	name := who("Sprite", o.Label)
	if sp == nil {
		panic(missing(name, "sp"))
	}
	k, sc, ink := pixel.K(), scale(o.Scale), slotOr(name, o.Slot, pixel.Ink)
	fps := pixel.Or("Sprite FPS", o.FPS, 0)
	if fps != 0 && (fps < 4 || fps > 15) {
		panic(fmt.Sprintf("display: %s invalid fps %d (4 to 15)", name, fps))
	}
	if o.Mirror {
		sp = sp.Mirror()
	}
	return art(k, o.Label, k.D(sp.W*sc), k.D(sp.H*sc), func(g pixel.Canvas) {
		frame := 0
		if fps > 0 {
			frame = g.Step(fps)
		}
		g.Sprite(0, 0, sp, frame, ink, sc)
	}, nil)
}
