package game

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// GameOver dithers GAME OVER in, above CONTINUE and QUIT.
func GameOver(onContinue, onQuit func()) ui.Element {
	k, c := pixel.K(), ui.Current()
	need("GameOver", "", "non-nil onContinue", onContinue)
	need("GameOver", "", "non-nil onQuit", onQuit)
	s := k.Msg("game_over")
	col := ui.Column().Style(style.Gap(k.D(10)), style.Align(style.Center)).Role(ui.RoleGroup).Label(s)
	return col.Children(func() {
		e := ui.Box().Role(ui.RoleText).Label(s)
		sized(k, e, func() int { return 3 * pixel.Measure(s) }, func() int { return 3 * pixel.LineHeight })
		// It starts as it appears, dithering in for 2 s.
		shown := c.Now()
		pixel.Paint(k, e, func(g pixel.Canvas) {
			level := 16
			if !g.Reduce() {
				level = since(g, shown, 8, 16)
			}
			g.TextVeil(0, 0, s, pixel.Bad, level, 3)
		}, func() {})
		items := []navigation.MenuItem{{ID: "continue", Label: k.Msg("continue_game")}, {ID: "quit", Label: k.Msg("quit")}}
		navigation.CommandMenu(s, items, navigation.CommandMenuOptions{AutoFocus: true, OnChoose: func(id string) {
			again := id == "continue"
			slog.Debug("8bit: game over", "continue", again)
			if again {
				onContinue()
				return
			}
			onQuit()
		}})
	})
}
