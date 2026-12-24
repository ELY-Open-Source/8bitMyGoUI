package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type StepSliderOptions struct {
	Min, Max float64
	// Step is zero for a tenth of the range.
	Step  float64
	Width int
}

// StepSlider snaps to steps, with ticks and its value.
func StepSlider(text string, value *ui.Signal[float64], o StepSliderOptions) ui.Element {
	needs("StepSlider", text, "value signal", value)
	lo, hi := bounds(o.Min, o.Max)
	step := o.Step
	if step <= 0 {
		step = (hi - lo) / 10
	}
	w := pixel.Or("StepSlider Width", o.Width, 96)
	k := pixel.K()
	row := ui.Row().Style(style.Gap(k.D(6)), style.Align(style.Center))
	return row.Children(func() {
		el := slide("step slider", text, value, rail{lo: lo, hi: hi, step: step}).Style(style.Size(k.D(w), style.Length(k.D(16))))
		el.OnChange(func() { row.SetChanged() })
		pixel.Paint(k, el, func(g pixel.Canvas) {
			x := knobAt(value.Peek(), lo, hi, w-6)
			groove(g, x+3, 4)
			for v := lo; v <= hi+step/2; v += step {
				g.Dot(knobAt(v, lo, hi, w-6)+3, 13, pixel.Faint)
			}
			g.Frame(x, 1, 6, 10, pixel.Raised, pixel.Face)
			g.Finish(g.State(el))
		}, func() { value.Get() })
		pixel.Text(func() string { return fmtValue(value.Get()) }, pixel.TextOptions{})
	})
}
