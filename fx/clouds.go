package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CloudsOptions struct {
	// Width and Height are dots; zeros mean 160 by 96.
	Width, Height int
	Label         string
}

// Clouds drift by: far ones slowly, near ones faster.
func Clouds(o CloudsOptions) ui.Element {
	k := pixel.K()
	w, h := size("Clouds", o.Width, o.Height, 160, 96)
	return paint(k, box(k, o.Label, w, h), nil, func(g pixel.Canvas) { clouds(g, g.Step(8)) })
}

// clouds drifts two layers across the top third of g.
func clouds(g pixel.Canvas, step int) {
	for layer, sp := range []*pixel.Sprite{smallCloud, bigCloud} {
		// Far clouds shift a dot each four steps; near, two.
		shift, span := step/(4>>layer), g.W+sp.W
		for i := range max(1, g.W/(120-20*layer)) {
			x := wrap(rnd(i, 10+layer)-shift, span) - sp.W
			y := rnd(i, 12+layer)%max(1, g.H/3) + 4*layer
			g.Sprite(x, y, sp, 0, pixel.Ink, 1)
		}
	}
}
