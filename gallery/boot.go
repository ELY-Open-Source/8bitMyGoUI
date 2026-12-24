package gallery

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// boot assembles the logo dot by dot, then waits.
func (a *App) boot() {
	k := pixel.K()
	step := pixel.Tick(12)
	first := step.Peek()
	begin := func() {
		slog.Debug("8bit: gallery start")
		a.started.Set(true)
	}
	screen := pixel.Shell(ui.ButtonBase().Label("Press start")).OnClick(begin).AutoFocus().
		Style(s.Width(s.Fill), s.Height(s.Fill))
	pixel.Paint(k, screen, func(g pixel.Canvas) {
		now, reduce := step.Peek(), k.Reduce().Peek()
		shown := min(16, now-first)
		if reduce {
			shown = 16
		}
		w := pixel.Measure(logo) * 4
		x, y := (g.W-w)/2, g.H/2-40
		shadow(g, x, y, logo, pixel.Accent, 4)
		g.Veil(x, y, w+4, 68, pixel.Back, 16-shown)
		if shown == 16 && (reduce || now%12 < 8) {
			start := "PRESS START"
			g.Text((g.W-pixel.Measure(start)*2)/2, y+84, start, pixel.Ink, 2)
		}
		hint := "Enter · Space · Click     回车 · 空格 · 点击"
		g.Text((g.W-pixel.Measure(hint))/2, g.H-28, hint, pixel.Faint, 1)
	}, func() { step.Get() })
	ui.Shortcut(0, ui.KeyEnter, begin)
	ui.Shortcut(0, ui.KeySpace, begin)
}
