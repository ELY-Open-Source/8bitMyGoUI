package input

import (
	"log/slog"
	"math"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type NumberInputOptions struct {
	Min, Max float64
	// Step is zero for 1.
	Step  float64
	Width int
	// OnSubmit hears Enter.
	OnSubmit func(text string)
}

// NumberInput edits value as text; bad text reddens the edge.
func NumberInput(label string, value *ui.Signal[float64], o NumberInputOptions) (root, editor ui.Element) {
	needs("NumberInput", label, "value signal", value)
	lo, hi := bounds(o.Min, o.Max)
	step := o.Step
	if step <= 0 {
		step = 1
	}
	k := pixel.K()
	// seen is the value text stands for.
	seen := value.Peek()
	text := ui.NewSignal(fmtValue(seen))
	parse := func(t string) (float64, bool) {
		v, err := strconv.ParseFloat(t, 64)
		return v, err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) && v >= lo && v <= hi
	}
	show := func() {
		seen = value.Peek()
		text.Set(fmtValue(seen))
	}
	report := func() {
		slog.Debug("8bit: number input", "label", label, "value", value.Peek())
		root.SetChanged()
		// OnChange may have put another value there.
		if value.Peek() != seen {
			show()
		}
	}
	set := func(v float64) {
		v = max(lo, min(hi, v))
		changed := v != value.Peek()
		value.Set(v)
		show()
		if changed {
			report()
		}
	}
	up, down := func() { set(value.Peek() + step) }, func() { set(value.Peek() - step) }
	bad := func() bool {
		_, ok := parse(text.Get())
		return !ok
	}
	root, editor = field(text, pixel.EditorOptions{Label: label, OnSubmit: o.OnSubmit}, o.Width, bad, nil, func() {
		ui.Column().Children(func() {
			arrowBox(k, tinyUp, up)
			arrowBox(k, tinyDown, down)
		})
	})
	editor.OnChange(func() {
		if v, ok := parse(text.Peek()); ok && v != value.Peek() {
			value.Set(v)
			seen = v
			report()
		}
	})
	editor.OnKey(func(ev ui.KeyEvent) bool {
		switch {
		case ev.Mods != 0:
			return false
		case ev.Key == ui.KeyUp:
			up()
		case ev.Key == ui.KeyDown:
			down()
		default:
			return false
		}
		return true
	})
	type state struct {
		value   float64
		focused bool
	}
	ui.Watch(func() state { return state{value.Get(), editor.Focused()} }, func(now, _ state) {
		if _, ok := parse(text.Peek()); now.value != seen || !now.focused && ok {
			show()
		}
	})
	return root, editor
}

// arrowBox is a half-height step button the pointer presses.
func arrowBox(k pixel.Kit, sp *pixel.Sprite, onClick func()) {
	el := ui.Box().Role(ui.RoleNone).OnClick(onClick).Style(style.Size(k.D(10), style.Length(k.D(pixel.LineHeight/2))))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		dy := 0
		if g.State(el).Press {
			dy = 1
		}
		g.Sprite((g.W-sp.W)/2, (g.H-sp.H)/2+dy, sp, 0, pixel.Faint, 1)
	}, nil)
}
