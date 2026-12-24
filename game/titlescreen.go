package game

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TitleScreenOptions struct {
	// Saved turns CONTINUE on.
	Saved func() bool
}

// TitleScreen shows the logo and PRESS START, then the menu.
func TitleScreen(title string, started *ui.Signal[bool], onChoose func(chosen int), o TitleScreenOptions) ui.Element {
	k := pixel.K()
	need("TitleScreen", title, "non-nil started signal", started)
	need("TitleScreen", title, "non-nil onChoose", onChoose)
	saved := pixel.Flag(o.Saved)
	col := ui.Column().Style(style.Gap(k.D(12)), style.Align(style.Center)).Role(ui.RoleGroup).Label(title)
	// NEW GAME, CONTINUE, OPTIONS, chosen as 0, 1, 2.
	ids := []string{"new", "continue", "options"}
	turn := func(on bool) {
		started.Set(on)
		col.SetChanged()
	}
	return col.Children(func() {
		logo(title)
		pixel.Show(started, func() {
			items := func() []navigation.MenuItem {
				return []navigation.MenuItem{{ID: ids[0], Label: k.Msg("new_game")},
					{ID: ids[1], Label: k.Msg("continue_game"), Disabled: !saved.Get()}, {ID: ids[2], Label: k.Msg("options")}}
			}
			navigation.CommandMenu(title, items, navigation.CommandMenuOptions{AutoFocus: true, OnChoose: func(id string) {
				for i, it := range ids {
					if it == id {
						slog.Debug("8bit: title screen", "title", title, "chosen", i)
						onChoose(i)
					}
				}
				// Escape goes back to PRESS START.
			}, OnCancel: func() {
				slog.Debug("8bit: title screen back", "title", title)
				turn(false)
			}})
		}, func() {
			PressStart(func() { turn(true) })
		})
	})
}

// logo writes the title big, gold over red, shadowed.
func logo(title string) ui.Element {
	k := pixel.K()
	el := ui.Box().Role(ui.RoleText).Label(title)
	sized(k, el, func() int { return 3*pixel.Measure(title) + 2 }, func() int { return 3*pixel.LineHeight + 2 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Text(2, 2, title, pixel.Edge, 3)
		g.TextBlend(0, 0, title, pixel.Warn, pixel.Bad, 3)
	}, func() {})
	return el
}
