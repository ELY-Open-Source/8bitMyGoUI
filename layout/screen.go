package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ScreenOptions struct {
	// Vignette follows: it dithers Shade into the edges.
	Vignette func() bool
	Padding  int
}

// Screen fills the window with Back; children form a column.
func Screen(o ScreenOptions, children func()) ui.Element {
	given("Screen", "", "children", children)
	k, dark := pixel.K(), pixel.Flag(o.Vignette)
	pad := pixel.Or("Screen Padding", o.Padding, 0)
	el := ui.Column().Style(filled, s.Padding(k.D(pad)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Rect(0, 0, g.W, g.H, pixel.Back)
		if dark.Peek() {
			vignette(g)
		}
	}, func() { dark.Get() })
	return el.Children(children)
}

// vignette darkens four bands toward the edges.
func vignette(g pixel.Canvas) {
	band := max(2, min(g.W, g.H)/32)
	for i := range 4 {
		in, lv := i*band, 8-2*i
		g.Veil(in, in, g.W-2*in, band, pixel.Shade, lv)
		g.Veil(in, g.H-in-band, g.W-2*in, band, pixel.Shade, lv)
		g.Veil(in, in+band, band, g.H-2*in-2*band, pixel.Shade, lv)
		g.Veil(g.W-in-band, in+band, band, g.H-2*in-2*band, pixel.Shade, lv)
	}
}
