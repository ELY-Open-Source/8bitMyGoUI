package chart

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PieChartOptions struct {
	// Size is the pie's width in dots; zero means 64.
	Size int
}

// PieChart rasterizes one sector per slice, dot by dot.
func PieChart(text string, slices []Slice, o PieChartOptions) ui.Element {
	checkSlices("PieChart", text, slices)
	n := pixel.Or("PieChart Size", o.Size, 64)
	_, cuts := shares(slices)
	return picture(text, n, n, readSlices(slices), func(g pixel.Canvas) {
		c, rad := n/2, n/2-1
		for i, s := range slices {
			sector(g, c, c, 0, rad, cuts[i], cuts[i+1], pick(s.Slot, i))
		}
		g.Circle(c, c, rad, pixel.Edge)
	}, nil)
}
