package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FaderOptions struct {
	Min, Max float64
	// Height is the travel in dots; zero means 64.
	Height int
}

// Fader is a vertical slider with a cap and ticks.
func Fader(text string, value *ui.Signal[float64], o FaderOptions) ui.Element {
	needs("Fader", text, "value signal", value)
	lo, hi := bounds(o.Min, o.Max)
	h := pixel.Or("Fader Height", o.Height, 64)
	k := pixel.K()
	el := slide("fader", text, value, rail{lo: lo, hi: hi, vertical: true}).Style(style.Size(k.D(16), style.Length(k.D(h))))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for t := 0; t <= 4; t++ {
			y := 3 + t*(g.H-7)/4
			g.HLine(0, y, 3, pixel.Faint)
			g.HLine(13, y, 3, pixel.Faint)
		}
		g.Frame(6, 0, 4, g.H, pixel.Sunken, pixel.Well)
		y := g.H - 7 - knobAt(value.Peek(), lo, hi, g.H-7)
		g.Rect(7, y+3, 2, g.H-y-4, pixel.Accent)
		g.Frame(2, y, 12, 7, pixel.Raised, pixel.Face)
		g.HLine(4, y+3, 8, pixel.Edge)
		g.Finish(g.State(el))
	}, func() { value.Get() })
	return el
}
