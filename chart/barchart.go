package chart

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BarChartOptions struct {
	// Width and Height are dots; zeros mean 160 by 80.
	Width, Height int
	// Slot fills the bars; zero means Accent.
	Slot pixel.Slot
}

// BarChart stands bars on micro-font axes; hover reads a value.
func BarChart(text string, labels []string, values []float64, o BarChartOptions) ui.Element {
	checkSlot("BarChart", text, o.Slot)
	if len(labels) != len(values) || len(values) == 0 {
		panic(fmt.Sprintf("chart: BarChart has %d labels for %d values", len(labels), len(values)))
	}
	w, h := size("BarChart", o.Width, o.Height, 160, 80)
	lo, hi := span(values)
	p := fit(min(0, lo), max(0, hi), w, h, labels)
	k, ink, at := pixel.K(), pick(o.Slot, 0), ui.NewSignal(spot{})
	var e ui.Element
	e = picture(text, w, h, read(labels, values), func(g pixel.Canvas) {
		p.grid(g, labels)
		share := p.w / len(values)
		bw, zero := max(1, share*2/3), p.at(0)
		for i, v := range values {
			x, top := p.slot(i, len(values))-bw/2, p.at(v)
			g.Rect(x, min(top, zero), bw, max(1, abs(zero-top)), ink)
		}
		x, y, over := at.Peek().dot(e, k)
		if dx := x - p.x; over && dx >= 0 && dx < p.w && y < p.y+p.h {
			i := dx * len(values) / p.w
			readout(g, p.slot(i, len(values)), p.at(values[i]), num(values[i]), w)
		}
	}, func() { at.Get() })
	return hover(e, at)
}

// readout boxes s above x, y, kept inside w dots.
func readout(g pixel.Canvas, x, y int, s string, w int) {
	bw := tinyW(s) + 4
	bx, by := max(0, min(w-bw, x-bw/2)), max(0, y-11)
	g.Frame(bx, by, bw, 9, pixel.Flat, pixel.Lit)
	tiny(g, bx+2, by+2, s, pixel.Ink)
}

// read lists values for assistive technology: "A 3, B 5".
func read(labels []string, values []float64) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = labels[i] + " " + num(v)
	}
	return strings.Join(parts, ", ")
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
