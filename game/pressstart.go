package game

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// PressStart blinks PRESS START until pressed.
func PressStart(onPress func()) ui.Element {
	k := pixel.K()
	need("PressStart", "", "non-nil onPress", onPress)
	s := k.Msg("press_start")
	el := pixel.Shell(ui.ButtonBase().Label(s))
	el.OnClick(func() {
		slog.Debug("8bit: press start")
		onPress()
	})
	sized(k, el, func() int { return pixel.Measure(s) + 8 }, func() int { return pixel.LineHeight + 4 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		// It blinks at 1 Hz; reduced, it holds still.
		if g.Step(4)%4 < 2 {
			g.Text(4, 2, s, pixel.Ink, 1)
		}
		g.Finish(g.State(el))
	}, func() {})
	return el
}
