package project

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PomodoroOptions struct {
	// Work and Rest; zeros mean 25 and 5 minutes.
	Work, Rest time.Duration
	// OnRang hears a phase run out.
	OnRang func()
}

// pomo is the phase and its time, banked while paused.
type pomo struct {
	resting bool
	left    time.Duration
	since   time.Time
}

// The tomato is awake at work and asleep at rest.
var tomato = pixel.MustSprite(`
		................
		.......gg.......
		....gg.gg.gg....
		.....gggggg.....
		...errgggggre...
		..errrrggrrrre..
		.errlrrrrrrrrre.
		.erllrrrrrrrrre.
		erlrrkrrrrkrrrre
		errrrkrrrrkrrrre
		errrrrrrrrrrrrre
		errrrrrkkrrrrrre
		.errrrrrrrrrrre.
		.errrrrrrrrrrre.
		..eerrrrrrrree..
		....eeeeeeee....

		................
		.......gg.......
		....gg.gg.gg....
		.....gggggg.....
		...errgggggre...
		..errrrggrrrre..
		.errlrrrrrrrrre.
		.erllrrrrrrrrre.
		erlrrrrrrrrrrrre
		errrkkrrrkkrrrre
		errrrrrrrrrrrrre
		errrrrrkkrrrrrre
		.errrrrrrrrrrre.
		.errrrrrrrrrrre.
		..eerrrrrrrree..
		....eeeeeeee....`)

// Pomodoro times work, then rest, beside a tomato.
func Pomodoro(text string, o PomodoroOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	work, rest := o.Work, o.Rest
	if work == 0 {
		work = 25 * time.Minute
	}
	if rest == 0 {
		rest = 5 * time.Minute
	}
	if work < time.Second || rest < time.Second || work > day || rest > day {
		panic(fmt.Sprintf("project: Pomodoro work %v, rest %v", work, rest))
	}
	st := ui.NewSignal(pomo{left: work})
	// remain is the phase's time left at now.
	remain := func(p pomo, now time.Time) time.Duration {
		if p.since.IsZero() {
			return p.left
		}
		// A clock stepping back holds the time.
		return p.left - max(0, now.Sub(p.since))
	}
	// Ask for the moment the seconds turn.
	tick := pixel.At(func(now time.Time) time.Time {
		p := st.Get()
		left := remain(p, now)
		if p.since.IsZero() || left <= 0 {
			return time.Time{}
		}
		return now.Add(left - (left-1)/time.Second*time.Second)
	})
	// The phase rings; the next waits for START.
	ui.Watch(func() bool { return remain(st.Get(), tick.Get()) <= 0 }, func(due, _ bool) {
		if !due {
			return
		}
		p := pomo{resting: !st.Peek().resting, left: work}
		if p.resting {
			p.left = rest
		}
		st.Set(p)
		slog.Debug("8bit: pomodoro rang", "label", text, "resting", p.resting)
		if o.OnRang != nil {
			o.OnRang()
		}
	})
	running := ui.NewMemo(func() bool { return !st.Get().since.IsZero() })
	phase := ui.NewMemo(func() string {
		if st.Get().resting {
			return k.Msg("rest")
		}
		return k.Msg("focus")
	})
	row := ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Role(ui.RoleGroup).Label(text)
	return row.Children(func() {
		face := ui.Box().Style(s.Width(k.D(32)), s.Height(k.D(32))).Role(ui.RoleImage).Label(phase)
		pixel.Paint(k, face, func(g pixel.Canvas) {
			// Running, it hops a dot each second, unless reduced.
			dy := 0
			if running.Peek() && g.Step(4)%4 == 0 {
				dy = 1
			}
			frame := 0
			if st.Peek().resting {
				frame = 1
			}
			g.Sprite(0, 1-dy, tomato, frame, pixel.Ink, 2)
		}, func() { st.Get() })
		ui.Column().Style(s.Gap(k.D(2))).Children(func() {
			pixel.Text(phase, pixel.TextOptions{Slot: pixel.Faint})
			// Seconds round up, so 00:00 shows only at the end.
			pixel.Text(func() string { return hms(max(0, remain(st.Get(), tick.Get())) + time.Second - 1) }, pixel.TextOptions{Scale: 2})
			ui.Row().Style(s.Gap(k.D(4))).Children(func() {
				label := func() string {
					if running.Get() {
						return k.Msg("pause")
					}
					return k.Msg("start")
				}
				input.Button(label, func() {
					p, now := st.Peek(), c.Now()
					if p.since.IsZero() {
						p.since = now
					} else {
						p.left, p.since = remain(p, now), time.Time{}
					}
					st.Set(p)
					slog.Debug("8bit: pomodoro", "label", text, "running", !p.since.IsZero())
					row.SetChanged()
				}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Primary)})
				input.Button(k.Msg("reset"), func() {
					st.Set(pomo{left: work})
					slog.Debug("8bit: pomodoro reset", "label", text)
					row.SetChanged()
				}, input.ButtonOptions{Size: input.Small})
			})
		})
	})
}
