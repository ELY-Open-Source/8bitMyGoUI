package input

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type KnobOptions struct {
	// Min and Max are zero for 0 to 1.
	Min, Max float64
	// Step snaps the value; zero means none.
	Step float64
}

// Knob turns through 16 angles by vertical drag or arrows.
func Knob(text string, value *ui.Signal[float64], o KnobOptions) ui.Element {
	needs("Knob", text, "value signal", value)
	lo, hi := bounds(o.Min, o.Max)
	k, r := pixel.K(), rail{lo: lo, hi: hi, step: o.Step}
	el := sliding(text, value, r).Style(style.Size(k.D(24), style.Length(k.D(24))))
	set := r.setter("knob", text, el, value)
	el.OnKey(r.keys(value, set))
	// raw is the unrounded value a drag carries.
	var raw float64
	var last float32
	el.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Button != 0:
		case ev.Kind == ui.PointerPress:
			raw, last = value.Peek(), ev.Window.Y
		case ev.Kind == ui.PointerMove:
			raw = max(lo, min(hi, raw-float64((ev.Window.Y-last)/k.Dot())*(hi-lo)/64))
			last = ev.Window.Y
			set(raw)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Disc(12, 12, 11, pixel.Edge)
		g.Disc(12, 12, 10, pixel.Shade)
		g.Disc(11, 11, 9, pixel.Face)
		a := (-135 + 18*math.Round((value.Peek()-lo)/(hi-lo)*15)) * math.Pi / 180
		x, y := 12+int(math.Round(7*math.Sin(a))), 12-int(math.Round(7*math.Cos(a)))
		g.Line(12, 12, x, y, pixel.Accent)
		g.Dot(x, y, pixel.Ink)
		g.Finish(g.State(el))
	}, func() { value.Get() })
	return el
}
