package input

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type RangeSliderOptions struct {
	Min, Max float64
	Width    int
}

// RangeSlider sets low and high with two uncrossing knobs.
func RangeSlider(text string, low, high *ui.Signal[float64], o RangeSliderOptions) ui.Element {
	needs("RangeSlider", text, "low signal", low)
	needs("RangeSlider", text, "high signal", high)
	lo, hi := bounds(o.Min, o.Max)
	w := pixel.Or("RangeSlider Width", o.Width, 96)
	k, r := pixel.K(), rail{lo: lo, hi: hi}
	el := ui.Box().Role(ui.RoleGroup).Label(text).Style(style.Size(k.D(w), style.Length(k.D(12))))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		a, b := knobAt(low.Peek(), lo, hi, g.W-6), knobAt(high.Peek(), lo, hi, g.W-6)
		g.Frame(0, 4, g.W, 4, pixel.Sunken, pixel.Well)
		g.Rect(a+3, 5, b-a, 2, pixel.Accent)
	}, func() {
		if a, b := low.Get(), high.Get(); a > b {
			panic(fmt.Sprintf("input: RangeSlider low %v above high %v", a, b))
		}
	})
	edited := func() {
		slog.Debug("8bit: range slider", "label", text, "low", low.Peek(), "high", high.Peek())
		el.SetChanged()
	}
	return el.Children(func() {
		knob(k, el, text+" low", low, r, w, func(x float64) float64 { return max(lo, min(high.Peek(), x)) }, edited)
		knob(k, el, text+" high", high, r, w, func(x float64) float64 { return max(low.Peek(), min(hi, x)) }, edited)
	})
}

// knob is one draggable end; fence holds its value.
func knob(k pixel.Kit, track ui.Element, name string, v *ui.Signal[float64], r rail, w int, fence func(float64) float64, edited func()) {
	el := sliding(name, v, r).Style(style.Position(style.Absolute), style.Top(k.D(1)), style.Size(k.D(6), style.Length(k.D(10))),
		style.Left(func() float32 { return k.D(knobAt(v.Get(), r.lo, r.hi, w-6)) }))
	set := func(x float64) {
		if x = fence(x); x != v.Peek() {
			v.Set(x)
			edited()
		}
	}
	keys := r.keys(v, set)
	el.OnKey(func(ev ui.KeyEvent) bool { return ev.Key != ui.KeyHome && ev.Key != ui.KeyEnd && keys(ev) })
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button == 0 && (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) {
			t := track.Bounds()
			set(r.lo + float64((ev.Window.X-t.X)/max(1, t.W))*(r.hi-r.lo))
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Frame(0, 0, 6, 10, pixel.Raised, pixel.Face)
		g.Finish(g.State(el))
	}, nil)
}
