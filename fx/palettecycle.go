package fx

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PaletteCycleOptions struct {
	// FPS is 4–15 steps a second; zero means 8.
	FPS int
	// Slot inks the sprite's # dots.
	Slot  pixel.Slot
	Scale int
	Label string
}

// PaletteCycle draws sp, rotating band's slots one place a step.
func PaletteCycle(sp func() *pixel.Sprite, band []pixel.Slot, o PaletteCycleOptions) ui.Element {
	art := drawing("PaletteCycle", o.Label, sp)
	k, fps, sc := pixel.K(), pixel.Or("PaletteCycle FPS", o.FPS, 8), scale("PaletteCycle", o.Scale, 1)
	if len(band) < 2 {
		panic(fmt.Sprintf("fx: PaletteCycle band %v needs two slots", band))
	}
	for i, s := range band {
		if s >= pixel.Slots || slices.Index(band, s) != i {
			panic(fmt.Sprintf("fx: %s invalid band %d (distinct slots, 0 to 15)", who("PaletteCycle", o.Label), band))
		}
	}
	if fps < 4 || fps > 15 {
		panic(fmt.Sprintf("fx: %s invalid fps %d (4 to 15)", who("PaletteCycle", o.Label), fps))
	}
	checkSlot("PaletteCycle", o.Label, o.Slot)
	return plain(k, frame(k, o.Label, art, 0, sc), func() { art.Get() }, func(g pixel.Canvas) {
		g.Cycled(band, g.Step(fps)).Sprite(0, 0, art.Peek(), 0, o.Slot, sc)
	})
}
