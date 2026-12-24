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

type StopwatchOptions struct {
	// OnStart, OnStop, OnLap and OnReset hear their buttons.
	OnStart, OnStop, OnLap, OnReset func()
}

// lap is a lap's number and time.
type lap struct {
	n  int
	at time.Duration
}

// tenths prints d as MM:SS.T.
func tenths(d time.Duration) string {
	return fmt.Sprintf("%s.%d", clock(d), int(d/(100*time.Millisecond))%10)
}

// Stopwatch times with START, STOP, LAP, RESET; laps below.
func Stopwatch(text string, o StopwatchOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	col := ui.Column().Style(style.Gap(k.D(4))).Role(ui.RoleGroup).Label(text)
	// banked is time before since, from which it runs.
	var banked time.Duration
	var since time.Time
	running, shown := ui.NewSignal(false), ui.NewSignal(time.Duration(0))
	laps := ui.NewSignalFunc[[]lap](nil, nil)
	read := func(now time.Time) time.Duration {
		if !running.Peek() {
			return banked
		}
		return banked + elapsed(now, &since)
	}
	tick := every(time.Second/10, running.Get)
	ui.Watch(tick.Get, func(now, _ time.Time) { shown.Set(read(now)) })
	said := func(fn func()) {
		slog.Debug("8bit: stopwatch", "label", text, "elapsed", shown.Peek(), "laps", len(laps.Peek()))
		if fn != nil {
			fn()
		}
	}
	// off turns a button off, keeping its focus for later.
	off := func(el ui.Element, fn func() bool) {
		el.Disabled(fn)
		pixel.Park(el, fn)
	}
	small := input.ButtonOptions{Size: input.Small}
	return col.Children(func() {
		pixel.Text(func() string { return tenths(shown.Get()) }, pixel.TextOptions{Slot: pixel.Ink, Scale: 2})
		ui.Row().Style(style.Gap(k.D(4))).Children(func() {
			toggle := func() string {
				if running.Get() {
					return k.Msg("stop")
				}
				return k.Msg("start")
			}
			input.Button(toggle, func() {
				now := c.Now()
				if running.Peek() {
					banked = read(now)
					running.Set(false)
					shown.Set(banked)
					said(o.OnStop)
					return
				}
				since = now
				running.Set(true)
				said(o.OnStart)
			}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Primary)})
			off(input.Button(k.Msg("lap"), func() {
				n := len(laps.Peek())
				shown.Set(read(c.Now()))
				laps.Set(append(laps.Peek()[:n:n], lap{n + 1, shown.Peek()}))
				said(o.OnLap)
			}, small), func() bool { return !running.Get() })
			off(input.Button(k.Msg("reset"), func() {
				banked = 0
				shown.Set(0)
				laps.Set(nil)
				said(o.OnReset)
			}, small), func() bool { return running.Get() || shown.Get() == 0 })
		})
		last := func() []lap {
			all := laps.Get()
			var out []lap
			for i := len(all) - 1; i >= max(0, len(all)-5); i-- {
				out = append(out, all[i])
			}
			return out
		}
		pixel.For(last, func(l lap) int { return l.n }, func(l lap) {
			pixel.Text(fmt.Sprintf("%s %d  %s", k.Msg("lap"), l.n, tenths(l.at)), pixel.TextOptions{Slot: pixel.Faint})
		})
	})
}
