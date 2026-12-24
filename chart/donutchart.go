package chart

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DonutChartOptions struct {
	// Size is the ring's width in dots; zero means 64.
	Size int
}

// DonutChart is a pie with a hole holding the total.
func DonutChart(text string, slices []Slice, o DonutChartOptions) ui.Element {
	checkSlices("DonutChart", text, slices)
	n := pixel.Or("DonutChart Size", o.Size, 64)
	total, cuts := shares(slices)
	sum := num(total)
	return picture(text, n, n, readSlices(slices), func(g pixel.Canvas) {
		c, rad := n/2, n/2-1
		for i, s := range slices {
			sector(g, c, c, rad/2, rad, cuts[i], cuts[i+1], pick(s.Slot, i))
		}
		g.Circle(c, c, rad, pixel.Edge)
		g.Circle(c, c, rad/2, pixel.Edge)
		tiny(g, c-tinyW(sum)/2+1, c-2, sum, pixel.Ink)
	}, nil)
}
