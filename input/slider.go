package input

import (
	"fmt"
	"log/slog"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SliderOptions struct {
	// Min and Max are zero for 0 to 1.
	Min, Max float64
	// Width is the track in dots; zero means 96.
	Width int
}

// Slider sets value by drag, arrows, Home and End.
func Slider(text string, value *ui.Signal[float64], o SliderOptions) ui.Element {
	needs("Slider", text, "value signal", value)
	lo, hi := bounds(o.Min, o.Max)
	w := pixel.Or("Slider Width", o.Width, 96)
	k := pixel.K()
	el := slide("slider", text, value, rail{lo: lo, hi: hi}).Style(style.Size(k.D(w), style.Length(k.D(12))))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		x := knobAt(value.Peek(), lo, hi, g.W-6)
		groove(g, x+3, 4)
		g.Frame(x, 1, 6, 10, pixel.Raised, pixel.Face)
		g.Finish(g.State(el))
	}, func() { value.Get() })
	return el
}

// RailOptions shape a SlideBase.
type RailOptions struct {
	// Zeros mean 0 to 1; a zero Step glides.
	Min, Max, Step float64
	Vertical       bool
}

// SlideBase is an undrawn slider: pointer and keys set value.
func SlideBase(text string, value *ui.Signal[float64], o RailOptions) ui.Element {
	needs("SlideBase", text, "value signal", value)
	lo, hi := bounds(o.Min, o.Max)
	return slide("", text, value, rail{lo: lo, hi: hi, step: o.Step, vertical: o.Vertical})
}

// rail maps a slide's pointer and keys to a value.
type rail struct {
	lo, hi, step float64
	vertical     bool
}

// sliding is a focusable slider that tells its value.
func sliding(text string, value *ui.Signal[float64], r rail) ui.Element {
	if r.step < 0 {
		panic(fmt.Sprintf("input: Step %v is negative", r.step))
	}
	el := ui.Box().Focusable().Role(ui.RoleSlider).Label(text).Range(r.lo, r.hi, value)
	el.Value(func() string { return fmtValue(value.Get()) })
	if r.vertical {
		el.Orientation(ui.Vertical)
	}
	return pixel.Shell(el)
}

// slide is a track; pointer and keys set value.
func slide(kind, text string, value *ui.Signal[float64], r rail) ui.Element {
	el := sliding(text, value, r)
	set := r.setter(kind, text, el, value)
	el.OnKey(r.keys(value, set))
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 || ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove {
			return
		}
		b := el.LayoutBounds()
		frac := float64(ev.X / max(1, b.W))
		if r.vertical {
			frac = 1 - float64(ev.Y/max(1, b.H))
		}
		set(r.lo + frac*(r.hi-r.lo))
	})
	return el
}

// setter makes a user's edit, logged unless kind is empty.
func (r rail) setter(kind, text string, el ui.Element, value *ui.Signal[float64]) func(float64) {
	return func(x float64) {
		if x = r.snap(x); x == value.Peek() {
			return
		}
		value.Set(x)
		if kind != "" {
			slog.Debug("8bit: "+kind, "label", text, "value", x)
		}
		el.SetChanged()
	}
}

// snap rounds x to steps and keeps it in range.
func (r rail) snap(x float64) float64 {
	top := r.hi
	if r.step > 0 {
		top = r.lo + math.Floor((r.hi-r.lo)/r.step+1e-9)*r.step
		x = r.lo + math.Round((x-r.lo)/r.step)*r.step
	}
	return max(r.lo, min(top, x))
}

// keys step value by arrows; Home and End jump.
func (r rail) keys(value *ui.Signal[float64], set func(float64)) func(ui.KeyEvent) bool {
	step := r.step
	if step == 0 {
		step = (r.hi - r.lo) / 20
	}
	return func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyLeft, ui.KeyDown:
			set(value.Peek() - step)
		case ui.KeyRight, ui.KeyUp:
			set(value.Peek() + step)
		case ui.KeyHome:
			set(r.lo)
		case ui.KeyEnd:
			set(r.hi)
		default:
			return false
		}
		return true
	}
}

// bounds are lo and hi; zeros mean 0 to 1.
func bounds(lo, hi float64) (float64, float64) {
	if lo == 0 && hi == 0 {
		return 0, 1
	}
	if hi <= lo {
		panic(fmt.Sprintf("input: range %v to %v is empty", lo, hi))
	}
	return lo, hi
}

// knobAt is the knob's offset for v along span dots.
func knobAt(v, lo, hi float64, span int) int {
	return int(math.Round((v - lo) / (hi - lo) * float64(span)))
}

// groove is the Well track, filled with Accent to x.
func groove(g pixel.Canvas, x, y int) {
	g.Frame(0, y, g.W, 4, pixel.Sunken, pixel.Well)
	g.Rect(1, y+1, x-1, 2, pixel.Accent)
}
