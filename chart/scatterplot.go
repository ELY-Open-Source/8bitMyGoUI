package chart

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ScatterPlotOptions struct {
	// Width and Height are dots; zeros mean 160 by 80.
	Width, Height int
	Slot          pixel.Slot
}

// ScatterPlot puts each point as a 2×2 square.
func ScatterPlot(text string, points []Point, o ScatterPlotOptions) ui.Element {
	checkSlot("ScatterPlot", text, o.Slot)
	w, h := size("ScatterPlot", o.Width, o.Height, 160, 80)
	f := fitPoints(points, w, h, 2)
	ink := pick(o.Slot, 0)
	return picture(text, w, h, where(points, false), func(g pixel.Canvas) {
		f.grid(g)
		for _, p := range points {
			g.Rect(f.ax(p.X), f.at(p.Y)-1, 2, 2, ink)
		}
	}, nil)
}
