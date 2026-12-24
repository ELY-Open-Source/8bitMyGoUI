package feedback

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type MeterOptions struct {
	// Min and Max are zero for 0 to 1.
	Min, Max float64
	// Warning and Critical are levels; zero means none.
	Warning, Critical float64
	// Width is in dots; zero means 120.
	Width int
}

// Meter shows a level in Good, Warn or Bad.
func Meter[V ui.FloatValue](text string, value V, o MeterOptions) ui.Element {
	need(who("Meter", text), "value", value)
	k, v := pixel.K(), pixel.Num(value)
	lo, hi := o.Min, o.Max
	if lo == 0 && hi == 0 {
		hi = 1
	}
	if hi <= lo {
		panic("feedback: Meter range is empty")
	}
	w := pixel.Or("Meter Width", o.Width, 120)
	at := func(v float64) int { return 2 + int(max(0, min(1, (v-lo)/(hi-lo)))*float64(w-4)) }
	el := ui.Box().Role(ui.RoleMeter).Label(text).Description(func() string { return fmtNum(v.Get()) }).Style(size(k, w, 10))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		now := v.Peek()
		g.Frame(0, 0, w, 10, pixel.Sunken, pixel.Well)
		g.Rect(2, 2, at(now)-2, 6, level(now, o.Warning, o.Critical))
		for _, mark := range []float64{o.Warning, o.Critical} {
			if mark != 0 {
				g.VLine(at(mark), 1, 8, pixel.Edge)
			}
		}
	}, func() { v.Get() })
	return el
}
