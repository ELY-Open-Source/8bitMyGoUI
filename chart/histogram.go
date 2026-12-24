package chart

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type HistogramOptions struct {
	// Bins is roughly how many, zero for 8; edges round.
	Bins int
	// Width and Height are dots; zeros mean 160 by 80.
	Width, Height int
	Slot          pixel.Slot
}

// Histogram counts values into bins, side by side.
func Histogram[V ui.ListValue[float64]](text string, values V, o HistogramOptions) ui.Element {
	given("Histogram", text, "values", values)
	checkSlot("Histogram", text, o.Slot)
	n := pixel.Or("Histogram Bins", o.Bins, 8)
	w, h := size("Histogram", o.Width, o.Height, 160, 80)
	all, ink := list[float64](values), pick(o.Slot, 0)
	drawn := ui.NewMemoFunc(func() bins { return binned(all(), n, w, h) }, nil)
	told := func() string { return read(drawn.Get().labels, drawn.Get().counts) }
	return picture(text, w, h, told, func(g pixel.Canvas) {
		b := drawn.Peek()
		b.grid(g, b.labels)
		for i, v := range b.counts {
			x0, x1 := b.x+i*b.w/len(b.counts), b.x+(i+1)*b.w/len(b.counts)
			g.Rect(x0, b.at(v), x1-x0-1, b.at(0)-b.at(v), ink)
		}
	}, func() { drawn.Get() })
}

// bins are counts by least value, fitted in a plot.
type bins struct {
	plot
	labels []string
	counts []float64
}

// binned counts values into about n bins.
func binned(values []float64, n, w, h int) bins {
	if len(values) == 0 {
		panic("chart: Histogram has no values")
	}
	lo, hi := span(values)
	// A lone value gets a bin sized to itself.
	run := hi - lo
	if run == 0 {
		run = max(math.Abs(lo), 1)
	}
	step := nice(run / float64(n))
	from := math.Floor(lo/step) * step
	many := int((hi-from)/step) + 1
	counts, labels := make([]float64, many), make([]string, many)
	for _, v := range values {
		counts[int((v-from)/step)]++
	}
	for i := range many {
		labels[i] = tick(from+float64(i)*step, step)
	}
	_, top := span(counts)
	return bins{fit(0, top, w, h, labels), labels, counts}
}
