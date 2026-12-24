package feedback

import (
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type ErrorStateOptions struct {
	// OnContinue hears CONTINUE.
	OnContinue func()
}

// ErrorState is GAME OVER, a CONTINUE? countdown, and CONTINUE.
func ErrorState(message string, o ErrorStateOptions) ui.Element {
	k := pixel.K()
	left := countdown(9)
	col := ui.Column().Role(ui.RoleGroup).Label(k.Msg("game_over")).Style(style.Gap(k.D(8)), style.Padding(k.D(16)), style.Align(style.Center))
	return col.Children(func() {
		text.ShadowText(k.Msg("game_over"), text.ShadowTextOptions{Slot: pixel.Bad, Scale: 3})
		pixel.Text(message, pixel.TextOptions{Slot: pixel.Faint, Wrap: true, MaxLines: 6}).Style(style.Width(k.D(min(pixel.Measure(message), 280))))
		display.Icon(icon.Skull, display.IconOptions{Scale: 3})
		count := func() string { return k.Msg("continue") + " " + strconv.Itoa(left.Get()) }
		text.ShadowText(count, text.ShadowTextOptions{Slot: pixel.Accent, Scale: 2})
		input.Button(k.Msg("continue_game"), func() {
			slog.Debug("8bit: continue", "left", left.Peek())
			if o.OnContinue != nil {
				o.OnContinue()
			}
		}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)})
	})
}
