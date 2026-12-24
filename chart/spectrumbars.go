package chart

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SpectrumBarsOptions struct {
	// Segments is each bar's height in blocks; zero means 10.
	Segments int
}

// peaks are the falling dots, when drawn last, whether falling.
type peaks struct {
	at     []float64
	last   time.Time
	moving bool
}

// fall drops peaks a bar a second; reduced, they rest.
func (pk *peaks) fall(levels []float64, now time.Time, reduce bool) {
	if len(pk.at) != len(levels) {
		pk.at = slices.Clone(levels)
	}
	now = now.Truncate(time.Second / 15)
	by := max(0, now.Sub(pk.last).Seconds())
	switch {
	case pk.last.IsZero() || reduce:
		by = 1
	case !pk.moving:
		// Resting peaks start falling now, not at the last drawing.
		by = 0
	}
	pk.last, pk.moving = now, false
	for i, l := range levels {
		pk.at[i] = max(l, pk.at[i]-by)
		pk.moving = pk.moving || pk.at[i] > l
	}
}

// SpectrumBars lights segmented bars; peak dots fall behind them.
func SpectrumBars[V ui.ListValue[float64]](text string, levels V, o SpectrumBarsOptions) ui.Element {
	given("SpectrumBars", text, "levels", levels)
	n := pixel.Or("SpectrumBars Segments", o.Segments, 10)
	read := list[float64](levels)
	drawn := ui.NewMemoFunc(func() []float64 {
		all := read()
		for _, l := range all {
			if !(l >= 0 && l <= 1) {
				panic(fmt.Sprintf("chart: SpectrumBars level %v outside 0–1", l))
			}
		}
		return all
	}, nil)
	var pk peaks
	told := func() string { return nums(drawn.Get()) }
	return picture(text, 0, n*3, told, func(g pixel.Canvas) {
		levels := drawn.Peek()
		if pk.fall(levels, g.Now(), g.Reduce()); pk.moving {
			g.Busy(15)
		}
		for i, l := range levels {
			lit := int(l*float64(n) + 0.5)
			for s := range n {
				y := (n - 1 - s) * 3
				ink := pixel.Good
				switch {
				case s >= n*8/10:
					ink = pixel.Bad
				case s >= n*6/10:
					ink = pixel.Warn
				}
				if s < lit {
					g.Rect(i*6, y, 5, 2, ink)
				} else {
					g.Checker(i*6, y, 5, 2, pixel.Shade)
				}
			}
			if top := int(pk.at[i]*float64(n) + 0.5); top > 0 {
				g.Rect(i*6, (n-top)*3, 5, 1, pixel.Ink)
			}
		}
	}, func() { drawn.Get() }).Style(wide(func() int { return len(drawn.Get()) * 6 }))
}
