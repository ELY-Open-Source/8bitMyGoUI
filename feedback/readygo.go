package feedback

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ReadyGoOptions struct {
	// Cue follows and starts the count as it changes.
	Cue func() int
	// OnDone runs once, as GO! shows.
	OnDone func()
}

// ReadyGo counts 3, 2, 1, GO! in big digits.
func ReadyGo(o ReadyGoOptions) ui.Element {
	k := pixel.K()
	cue := pixel.Flag(o.Cue)
	// said is whether this count's Done came.
	said := false
	at := cued(cue.Get, func(now, was int) bool {
		said = false
		return changed(now, was)
	})
	step := run(func() time.Time { return at.Get() }, 10, 40)
	ui.Watch(step.Get, func(n, _ int) {
		// Done comes once, even when time jumps past GO!.
		if n >= 30 && !at.Peek().IsZero() && !said {
			said = true
			slog.Debug("8bit: ready go")
			if o.OnDone != nil {
				o.OnDone()
			}
		}
	})
	sec := ui.NewMemo(func() int { return step.Get() / 10 })
	word := ui.NewMemo(func() string { return [...]string{"3", "2", "1", k.Msg("go"), ""}[sec.Get()] })
	return ui.Box().Children(func() {
		pixel.Show(func() bool { return sec.Get() < 4 }, func() {
			el := ui.Box().Role(ui.RoleStatus).Label(word).Style(size(k, 120, 4*pixel.LineHeight))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				s, ink := word.Peek(), pixel.Warn
				if sec.Peek() == 3 {
					ink = pixel.Good
				}
				w := pixel.Measure(s) * 4
				g.Text((g.W-w)/2+2, 2, s, pixel.Shade, 4)
				g.Text((g.W-w)/2, 0, s, ink, 4)
			}, func() { word.Get() })
		})
	})
}
