package desk

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LockScreenOptions struct {
	// OnClose hears a key or click opening it.
	OnClose func()
}

// LockScreen covers the window: time, date, PRESS ANY KEY.
func LockScreen(text string, open *ui.Signal[bool], o LockScreenOptions) {
	k := pixel.K()
	need(open != nil, "LockScreen", text, "non-nil open signal")
	now := minute(open.Get)
	clock := ui.NewMemo(func() string { return now.Get().Format("15:04") })
	date := ui.NewMemo(func() string {
		t := now.Get()
		days, months := strings.Fields(k.Msg("days")), strings.Fields(k.Msg("months"))
		return fmt.Sprintf(k.Msg("day_date"), days[t.Weekday()], t.Day(), months[t.Month()-1], int(t.Month()))
	})
	press := k.Msg("press_any_key")
	said := ui.NewMemo(func() string { return clock.Get() + ", " + date.Get() + ", " + press })
	unlocked := func() {
		slog.Debug("8bit: lock screen unlocked", "label", text)
		if o.OnClose != nil {
			o.OnClose()
		}
	}
	cover(k, text, open, unlocked, false, said, func(g pixel.Canvas) {
		g.Rect(0, 0, g.W, g.H, pixel.Well)
		cy := g.H/2 - 40
		c, d := clock.Peek(), date.Peek()
		g.Text((g.W-4*pixel.Measure(c))/2, cy, c, pixel.Ink, 4)
		g.Text((g.W-pixel.Measure(d))/2, cy+4*pixel.LineHeight+4, d, pixel.Faint, 1)
		// The prompt blinks on 4 fps steps; reduced, it holds.
		if g.Step(4)%4 < 2 {
			g.Text((g.W-pixel.Measure(press))/2, g.H-3*pixel.LineHeight, press, pixel.Accent, 1)
		}
	}, func() {
		clock.Get()
		date.Get()
	})
}
