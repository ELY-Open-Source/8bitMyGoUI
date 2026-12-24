package datetime

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CountdownOptions struct {
	// OnDone hears time run out, once a deadline.
	OnDone func()
}

// Countdown shows time left to deadline, Bad near the end.
func Countdown(text string, deadline func() time.Time, o CountdownOptions) ui.Element {
	needs("Countdown", text, "deadline", deadline)
	k := pixel.K()
	// Seconds round up: zero shows only at the end.
	up := func(left time.Duration) time.Duration { return (left + time.Second - 1).Truncate(time.Second) }
	now := pixel.At(func(now time.Time) time.Time {
		to := deadline()
		if left := to.Sub(now); left > 0 {
			return to.Add(-up(left) + time.Second)
		}
		return now
	})
	left := ui.NewMemo(func() time.Duration { return max(0, deadline().Sub(now.Get())) })
	// counting is the deadline counted to, and whether it passed.
	type counting struct {
		to   time.Time
		zero bool
	}
	var last counting
	over := false
	ui.Watch(func() counting { return counting{deadline(), left.Get() == 0} }, func(v, _ counting) {
		if !last.to.Equal(v.to) {
			over = false
		}
		last = v
		if v.zero && !over {
			over = true
			slog.Debug("8bit: countdown done", "label", text)
			if o.OnDone != nil {
				o.OnDone()
			}
		}
	})
	s := ui.NewMemo(func() string { return clock(up(left.Get())) })
	el := ui.Box().Role(ui.RoleStatus).Label(text).Description(s)
	el.Style(style.Width(func() float32 { return k.D(pixel.Measure(s.Get()) * 2) }), style.Height(k.D(pixel.LineHeight*2)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		ink := pixel.Ink
		if left.Peek() < 10*time.Second {
			ink = pixel.Bad
		}
		g.Text(0, 0, s.Peek(), ink, 2)
	}, func() {
		s.Get()
		left.Get()
	})
	return el
}
