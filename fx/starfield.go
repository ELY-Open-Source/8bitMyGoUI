package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type StarfieldOptions struct {
	// Width and Height are dots; zeros mean 160 by 96.
	Width, Height int
	Label         string
}

// Starfield scrolls three layers of stars, near ones fastest.
func Starfield(o StarfieldOptions) ui.Element {
	k := pixel.K()
	w, h := size("Starfield", o.Width, o.Height, 160, 96)
	return paint(k, box(k, o.Label, w, h), nil, func(g pixel.Canvas) { starfield(g, k.Palette().Peek(), g.Step(12)) })
}

// starfield moves layer l one dot every 4>>l steps.
func starfield(g pixel.Canvas, pal *pixel.Palette, step int) {
	g.Rect(0, 0, g.W, g.H, dark(pal))
	for l, s := range []pixel.Slot{pixel.Faint, pixel.AccentLit, light(pal)} {
		shift := step / (4 >> l)
		for i := range g.W * g.H / (120 + 80*l) {
			x, y := wrap(rnd(i, 20+l)-shift, g.W), rnd(i, 23+l)%g.H
			switch t := wrap(step+rnd(i, 26), 12); {
			case l == 2 && t < 2:
				g.Rect(x-1, y, 3, 1, s)
				g.Rect(x, y-1, 1, 3, s)
			case t != 6:
				g.Dot(x, y, s)
			}
		}
	}
}
