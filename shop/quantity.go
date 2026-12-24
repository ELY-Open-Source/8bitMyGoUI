package shop

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type QuantityOptions struct {
	// Min is the least.
	Min int
	// Max follows; nil or zero means 99.
	Max func() int
}

// Quantity steps − n + within its limits.
func Quantity(text string, value *ui.Signal[int], o QuantityOptions) ui.Element {
	need("Quantity", text, value != nil, "value")
	k, lo := pixel.K(), o.Min
	top := pixel.Flag(o.Max)
	most := ui.NewMemo(func() int { return pixel.Or("Quantity Max", top.Get(), 99) })
	ui.Effect(func() {
		if v, hi := value.Get(), most.Get(); lo < 0 || hi < lo || v < lo || v > hi {
			panic(fmt.Sprintf("shop: Quantity %d outside %d to %d", v, lo, hi))
		}
	})
	// The digits' width, in dots, fits the most.
	nw := ui.NewMemo(func() int { return pixel.Measure(strconv.Itoa(most.Get())) + 6 })
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleStepper).Label(text))
	el.Description(func() string { return strconv.Itoa(value.Get()) })
	el.Style(style.Width(func() float32 { return k.D(28 + nw.Get()) }), style.Height(k.D(pixel.LineHeight)))
	set := func(v int) {
		if v == value.Peek() {
			return
		}
		value.Set(v)
		slog.Debug("8bit: quantity", "label", text, "value", v)
		el.SetChanged()
	}
	// One toward a limit, so nothing overflows.
	step := func(by int) {
		if v := value.Peek(); by > 0 && v < most.Peek() || by < 0 && v > lo {
			set(v + by)
		}
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyEnter, ui.KeySpace:
			// Taken, so clicks come from pointers.
		case ui.KeyLeft, ui.KeyDown:
			step(-1)
		case ui.KeyRight, ui.KeyUp:
			step(1)
		case ui.KeyHome:
			set(lo)
		case ui.KeyEnd:
			set(most.Peek())
		default:
			return false
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		w := nw.Peek()
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 || ev.X >= k.D(28+w) || ev.Y >= k.D(pixel.LineHeight) {
			return
		}
		if x := int(ev.X / k.Dot()); x < 14 {
			step(-1)
		} else if x >= 14+w {
			step(1)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		n, w := value.Peek(), nw.Peek()
		// A side at its limit fades; it goes no further.
		for _, b := range []struct {
			x  int
			sp *pixel.Sprite
			on bool
		}{{0, icon.Minus, n > lo}, {14 + w, icon.Plus, n < most.Peek()}} {
			ink := pixel.Faint
			if b.on {
				ink = pixel.Ink
			}
			g.Frame(b.x, 1, 14, 14, pixel.Raised, pixel.Face)
			g.Sprite(b.x+1, 2, b.sp, 0, ink, 1)
		}
		s := strconv.Itoa(n)
		g.Text(14+(w-pixel.Measure(s))/2, 0, s, pixel.Ink, 1)
		g.Finish(g.State(el))
	}, func() {
		value.Get()
		nw.Get()
		most.Get()
	})
	return el
}
