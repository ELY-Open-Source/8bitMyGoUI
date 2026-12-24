package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type StackedBarOptions struct {
	// Width and Height are dots; zeros mean 160 by 80.
	Width, Height int
}

// StackedBar stacks each category's series, one slot per series.
func StackedBar(text string, labels []string, series []Series, o StackedBarOptions) ui.Element {
	checkSeries("StackedBar", text, series)
	if len(labels) == 0 {
		panic("chart: StackedBar has no labels")
	}
	w, h := size("StackedBar", o.Width, o.Height, 160, 80)
	totals := make([]float64, len(labels))
	for _, s := range series {
		if len(s.Values) != len(labels) {
			panic(fmt.Sprintf("chart: series %q has %d values for %d labels", s.Name, len(s.Values), len(labels)))
		}
		for i, v := range s.Values {
			if v < 0 {
				panic(fmt.Sprintf("chart: series %q stacks a negative %v", s.Name, v))
			}
			totals[i] += v
		}
	}
	_, hi := span(totals)
	p := fit(0, hi, w, h, labels)
	return picture(text, w, h, readSeries(labels, series), func(g pixel.Canvas) {
		p.grid(g, labels)
		bw := max(1, p.w/len(labels)*2/3)
		for i := range labels {
			x, base := p.slot(i, len(labels))-bw/2, 0.0
			for j, s := range series {
				lo, top := p.at(base), p.at(base+s.Values[i])
				g.Rect(x, top, bw, lo-top, pick(s.Slot, j))
				base += s.Values[i]
			}
		}
	}, nil)
}
