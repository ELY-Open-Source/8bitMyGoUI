package feedback

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

var openChest = pixel.MustSprite(`
	..eeeeeeeeeeee..
	.esssssssssssse.
	.elllllllllllle.
	..eeeeeeeeeeee..
	................
	eeeeeeeeeeeeeeee
	ewwwwwwwwwwwwwwe
	ewwwwwwwwwwwwwwe
	eeeeeeeyyeeeeeee
	essssssyysssssse
	esssssssssssssse
	eeeeeeeeeeeeeeee
`)

type EmptyStateOptions struct {
	// Action labels a button; OnAction hears it.
	Action   string
	OnAction func()
}

// EmptyState shows NO ITEMS over an empty chest.
func EmptyState(message string, o EmptyStateOptions) ui.Element {
	k := pixel.K()
	col := ui.Column().Role(ui.RoleStatus).Label(k.Msg("empty")).Style(style.Gap(k.D(6)), style.Padding(k.D(12)), style.Align(style.Center))
	return col.Children(func() {
		display.Sprite(openChest, display.SpriteOptions{Scale: 2})
		text.ShadowText(k.Msg("empty"), text.ShadowTextOptions{Slot: pixel.Faint, Scale: 2})
		pixel.Text(message, pixel.TextOptions{Slot: pixel.Faint})
		if o.Action != "" {
			input.Button(o.Action, func() {
				if o.OnAction != nil {
					o.OnAction()
				}
			}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)})
		}
	})
}
