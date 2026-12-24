package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SnowOptions struct {
	// Width and Height are dots; zeros mean 160 by 96.
	Width, Height int
	Label         string
}

// Snow drifts flakes down, swaying; near ones are big, quick.
func Snow(o SnowOptions) ui.Element {
	k := pixel.K()
	w, h := size("Snow", o.Width, o.Height, 160, 96)
	return paint(k, box(k, o.Label, w, h), nil, func(g pixel.Canvas) { snow(g, k.Palette().Peek(), g.Step(8)) })
}

func snow(g pixel.Canvas, pal *pixel.Palette, step int) {
	s := light(pal)
	for i := range g.W * g.H / 110 {
		near := rnd(i, 40)%3 == 0
		speed := 1
		if near {
			speed = 2
		}
		y := wrap(rnd(i, 41)+step*speed, g.H+4) - 2
		x := wrap(rnd(i, 42)+sway(step+rnd(i, 43), 16, 2), g.W)
		if near {
			g.Rect(x, y, 2, 2, s)
		} else {
			g.Dot(x, y, s)
		}
	}
}
