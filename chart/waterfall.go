package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type WaterfallOptions struct {
	// Width and Height are dots; zeros mean 160 by 80.
	Width, Height int
}

// Waterfall walks a running total: Good up, Bad down.
func Waterfall(text string, labels []string, deltas []float64, o WaterfallOptions) ui.Element {
	if len(labels) != len(deltas) || len(deltas) == 0 {
		panic(fmt.Sprintf("chart: Waterfall has %d labels for %d steps", len(labels), len(deltas)))
	}
	w, h := size("Waterfall", o.Width, o.Height, 160, 80)
	totals := make([]float64, len(deltas)+1)
	for i, d := range deltas {
		totals[i+1] = totals[i] + d
	}
	lo, hi := span(totals)
	p := fit(lo, hi, w, h, labels)
	return picture(text, w, h, read(labels, deltas), func(g pixel.Canvas) {
		p.grid(g, labels)
		bw := max(1, p.w/len(deltas)*2/3)
		for i, d := range deltas {
			a, b := p.at(totals[i]), p.at(totals[i+1])
			ink := pixel.Good
			if d < 0 {
				ink = pixel.Bad
			}
			x := p.slot(i, len(deltas)) - bw/2
			g.Rect(x, min(a, b), bw, max(1, abs(a-b)), ink)
			if i+1 < len(deltas) {
				g.Checker(x+bw, b, p.slot(i+1, len(deltas))-bw/2-x-bw, 1, pixel.Edge)
			}
		}
	}, nil)
}
