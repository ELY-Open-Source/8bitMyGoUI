package datetime

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TimerOptions struct {
	// OnDone hears the time run out.
	OnDone func()
}

// Timer counts set down; it flashes at zero.
func Timer(text string, set *ui.Signal[time.Duration], o TimerOptions) ui.Element {
	needs("Timer", text, "set signal", set)
	k, c := pixel.K(), ui.Current()
	valid := ui.NewMemo(func() time.Duration {
		v := set.Get()
		if v < 0 || v >= 100*time.Minute || v%time.Second != 0 {
			panic(fmt.Sprintf("datetime: Timer set %v is not whole seconds under 100 min", v))
		}
		return v
	})
	col := ui.Column().Style(style.Gap(k.D(4))).Role(ui.RoleGroup).Label(text)
	// left is time remaining, paused or running.
	left, running, flash := ui.NewSignal(time.Duration(0)), ui.NewSignal(false), ui.NewSignal(false)
	var ends, rang time.Time
	// ring ends a run whose time is up.
	ring := func(now time.Time) {
		rang = now
		running.Set(false)
		flash.Set(true)
		slog.Debug("8bit: timer done", "label", text)
		if o.OnDone != nil {
			o.OnDone()
		}
	}
	tick := every(time.Second/4, func() bool { return running.Get() || flash.Get() })
	ui.Watch(tick.Get, func(now, _ time.Time) {
		if running.Peek() {
			left.Set(max(0, ends.Sub(now)))
			if left.Peek() == 0 {
				ring(now)
			}
		}
		// It flashes for three seconds after ringing.
		if flash.Peek() && elapsed(now, &rang) >= 3*time.Second {
			flash.Set(false)
		}
	})
	s := ui.NewMemo(func() string {
		v, l := valid.Get(), left.Get()
		if !running.Get() && !flash.Get() && l == 0 {
			l = v
		}
		return clock((l + time.Second - 1).Truncate(time.Second))
	})
	mins := ui.NewSignal(int(valid.Peek() / time.Minute))
	secs := ui.NewSignal(int(valid.Peek() % time.Minute / time.Second))
	ui.Watch(valid.Get, func(v, _ time.Duration) {
		mins.Set(int(v / time.Minute))
		secs.Set(int(v % time.Minute / time.Second))
	})
	return col.Children(func() {
		face := ui.Box().Role(ui.RoleStatus).Label(s)
		face.Style(style.Width(func() float32 { return k.D(pixel.Measure(s.Get()) * 2) }), style.Height(k.D(pixel.LineHeight*2)))
		pixel.Paint(k, face, func(g pixel.Canvas) {
			if !flash.Peek() {
				g.Text(0, 0, s.Peek(), pixel.Ink, 2)
				return
			}
			// Reduced, the ring holds steady in Bad.
			if g.Reduce() || g.Busy(4)%2 == 0 {
				g.Text(0, 0, s.Peek(), pixel.Bad, 2)
			}
		}, func() {
			s.Get()
			flash.Get()
		})
		ui.Row().Style(style.Gap(k.D(4)), style.Align(style.Center)).Children(func() {
			ui.Row().Style(style.Gap(k.D(4)), style.Align(style.Center)).Disabled(running.Get).Children(func() {
				for _, f := range []struct {
					name string
					v    *ui.Signal[int]
					top  int
				}{{k.Msg("minutes"), mins, 99}, {k.Msg("seconds"), secs, 59}} {
					pixel.Text(f.name, pixel.TextOptions{Slot: pixel.Faint})
					input.Stepper(f.name, f.v, input.StepperOptions{Max: f.top}).OnChange(func() {
						left.Set(0)
						set.Set(time.Duration(mins.Peek())*time.Minute + time.Duration(secs.Peek())*time.Second)
						col.SetChanged()
					})
				}
			})
			toggle := func() string {
				if running.Get() {
					return k.Msg("pause")
				}
				return k.Msg("start")
			}
			input.Button(toggle, func() {
				now, was := c.Now(), running.Peek()
				switch {
				case was && !now.Before(ends):
					// Time ran out before this tick: it rang.
					left.Set(0)
					ring(now)
					return
				case was:
					left.Set(ends.Sub(now))
				case left.Peek() > 0:
					ends = now.Add(left.Peek())
				default:
					ends = now.Add(set.Peek())
					left.Set(set.Peek())
				}
				flash.Set(false)
				running.Set(!was)
				slog.Debug("8bit: timer", "label", text, "running", !was)
			}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Primary)})
		})
	})
}
