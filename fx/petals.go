package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PetalsOptions struct {
	// Width and Height are dots; zeros mean 160 by 96.
	Width, Height int
	Label         string
}

// Petals fall on a breeze, turning as they go.
func Petals(o PetalsOptions) ui.Element {
	k := pixel.K()
	w, h := size("Petals", o.Width, o.Height, 160, 96)
	return paint(k, box(k, o.Label, w, h), nil, func(g pixel.Canvas) { petals(g, g.Step(8)) })
}

// petals fall a row a step, drifting left every three.
func petals(g pixel.Canvas, step int) {
	for i := range g.W * g.H / 260 {
		y := wrap(rnd(i, 50)+step, g.H+6) - 3
		x := wrap(rnd(i, 51)-step/3+sway(step+rnd(i, 52), 24, 3), g.W+4) - 2
		g.Sprite(x, y, petal, step/2+i, pixel.Ink, 1)
	}
}
