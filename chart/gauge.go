package chart

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type GaugeOptions struct {
	// Min and Max bound the dial; zeros mean 0–100.
	Min, Max float64
	// Size is the dial's width in dots; zero means 64.
	Size int
}

// Gauge needles a half dial and prints the value.
func Gauge[V ui.FloatValue](text string, value V, o GaugeOptions) ui.Element {
	given("Gauge", text, "value", value)
	lo, hi := o.Min, o.Max
	if lo == 0 && hi == 0 {
		hi = 100
	}
	read := pixel.Num(value)
	at := ui.NewMemo(func() float64 {
		v := read.Get()
		span([]float64{o.Min, o.Max, v})
		if !(lo < hi && v >= lo && v <= hi) {
			panic(fmt.Sprintf("chart: Gauge value %v outside %v–%v", v, lo, hi))
		}
		return v
	})
	n := pixel.Or("Gauge Size", o.Size, 64)
	told := func() string { return num(at.Get()) }
	return picture(text, n, n/2+10, told, func(g pixel.Canvas) {
		shown, t := num(at.Peek()), (at.Peek()-lo)/(hi-lo)
		c, rad := n/2, n/2-1
		// The dial runs from nine o'clock, over twelve, to three.
		sector(g, c, c, rad-5, rad, 0.75, 1, pixel.Good)
		sector(g, c, c, rad-5, rad, 0, 0.125, pixel.Warn)
		sector(g, c, c, rad-5, rad, 0.125, 0.25, pixel.Bad)
		a := math.Pi * (1 - t)
		g.Line(c, c, c+int(math.Round(float64(rad-3)*math.Cos(a))), c-int(math.Round(float64(rad-3)*math.Sin(a))), pixel.Ink)
		g.Disc(c, c, 2, pixel.Edge)
		tiny(g, c-tinyW(shown)/2+1, c+5, shown, pixel.Ink)
	}, func() { at.Get() }).Role(ui.RoleMeter)
}
