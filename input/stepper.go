package input

import (
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type StepperOptions struct {
	Min, Max int
	// Step is zero for 1.
	Step int
}

// Stepper is ◀ value ▶; held arrows repeat, keys step.
func Stepper(text string, value *ui.Signal[int], o StepperOptions) ui.Element {
	needs("Stepper", text, "value signal", value)
	if o.Max < o.Min {
		panic(fmt.Sprintf("input: Stepper range %d to %d is empty", o.Min, o.Max))
	}
	step := pixel.Or("Stepper Step", o.Step, 1)
	w := max(pixel.Measure(strconv.Itoa(o.Min)), pixel.Measure(strconv.Itoa(o.Max))) + 8
	k, row := pixel.K(), ui.Row()
	clamp := func(v int) int { return max(o.Min, min(o.Max, v)) }
	// The app's own value is held in range too.
	ui.Watch(value.Get, func(v, _ int) {
		if in := clamp(v); in != v {
			value.Set(in)
		}
	})
	move := func(n int) {
		v := clamp(value.Peek() + n*step)
		if v == value.Peek() {
			return
		}
		value.Set(v)
		slog.Debug("8bit: stepper", "label", text, "value", v)
		row.SetChanged()
	}
	return row.Style(style.Gap(k.D(2)), style.Align(style.Center)).Children(func() {
		held(k, tinyLeft, func(n int) { move(-n) })
		shown := ui.NewMemo(func() string { return strconv.Itoa(value.Get()) })
		now := func() float64 { return float64(value.Get()) }
		el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleStepper).Label(text).Value(shown).
			Range(float64(o.Min), float64(o.Max), now))
		el.Style(style.Size(k.D(w), style.Length(k.D(pixel.LineHeight+4))))
		el.OnKey(func(ev ui.KeyEvent) bool {
			switch {
			case ev.Mods != 0:
				return false
			case ev.Key == ui.KeyLeft || ev.Key == ui.KeyDown:
				move(-1)
			case ev.Key == ui.KeyRight || ev.Key == ui.KeyUp:
				move(1)
			default:
				return false
			}
			return true
		})
		pixel.Paint(k, el, func(g pixel.Canvas) {
			g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
			g.Text((g.W-pixel.Measure(shown.Peek()))/2, 2, shown.Peek(), pixel.Ink, 1)
			g.Finish(g.State(el))
		}, func() { shown.Get() })
		held(k, tinyRight, move)
	})
}

// held is an arrow: one step, then ten a second.
func held(k pixel.Kit, sp *pixel.Sprite, step func(n int)) {
	c, since, n := ui.Current(), ui.NewSignal(time.Time{}), 0
	const wait, every = 400 * time.Millisecond, 100 * time.Millisecond
	el := ui.Box().Role(ui.RoleNone).Style(style.Size(k.D(12), style.Length(k.D(pixel.LineHeight+4))))
	el.OnPress(func(down bool) {
		if !down {
			since.Set(time.Time{})
			return
		}
		since.Set(c.Now())
		n = 1
		step(1)
	})
	due := pixel.At(func(now time.Time) time.Time {
		from := since.Get()
		if from.IsZero() {
			return now
		}
		return from.Add(wait + every*(1+max(0, (now.Sub(from)-wait)/every)))
	})
	ui.Watch(due.Get, func(now, _ time.Time) {
		if since.Peek().IsZero() {
			return
		}
		// A clock stepping back adds none and takes none.
		if want := 1 + int(max(0, (now.Sub(since.Peek())-wait)/every)); want > n {
			more := want - n
			n = want
			step(more)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		look, dy := pixel.Raised, 0
		if !since.Peek().IsZero() {
			look, dy = pixel.Sunken, 1
		}
		g.Frame(0, 0, g.W, g.H, look, pixel.Face)
		g.Sprite((g.W-sp.W)/2, (g.H-sp.H)/2+dy, sp, 0, pixel.Ink, 1)
		if g.State(el).Disabled {
			g.Checker(0, 0, g.W, g.H, pixel.Face)
		}
	}, func() { since.Get() })
}
