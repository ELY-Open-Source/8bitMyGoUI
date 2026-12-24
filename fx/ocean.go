package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type OceanOptions struct {
	// Width and Height are dots; zeros mean 160 by 64.
	Width, Height int
	Label         string
}

// Ocean rolls wave crests toward you by cycling their slots.
func Ocean(o OceanOptions) ui.Element {
	k := pixel.K()
	w, h := size("Ocean", o.Width, o.Height, 160, 64)
	return paint(k, box(k, o.Label, w, h), nil, func(g pixel.Canvas) { ocean(g, k.Palette().Peek(), g.Step(6)) })
}

// ocean's crest rows grow sparser and longer downward.
func ocean(g pixel.Canvas, pal *pixel.Palette, step int) {
	g.Rect(0, 0, g.W, g.H, pixel.Info)
	g.Dither(0, 0, g.W, 2, pixel.Info, light(pal), 6)
	// Crest row j shows the band turned back each step.
	band := pixel.Cycle([]pixel.Slot{pixel.Info, pixel.Info, pixel.AccentLit, light(pal)}, -step)
	for y, j := 3, 0; y < g.H; j++ {
		if s := band[j%len(band)]; s != pixel.Info {
			for i := range max(1, g.W/12) {
				g.HLine(rnd(i, 120+j)%g.W, y, 2+j/2, s)
			}
		}
		y += 2 + j/2
	}
}
