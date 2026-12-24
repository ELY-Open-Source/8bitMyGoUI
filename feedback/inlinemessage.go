package feedback

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var (
	bang = pixel.MustSprite(`
		..###..
		.##.##.
		###.###
		###.###
		#######
		###.###
		.#####.
	`)
	tick = pixel.MustSprite(`
		......#
		.....##
		#...##.
		##.##..
		.###...
		..#....
		.......
	`)
)

type InlineMessageOptions struct {
	Kind Kind
}

// InlineMessage is a small ✓ or ! field note.
func InlineMessage(message string, o InlineMessageOptions) ui.Element {
	k := pixel.K()
	slot, _ := o.Kind.look()
	sp := bang
	if o.Kind == Success {
		sp = tick
	}
	return ui.Row().Role(ui.RoleStatus).Label(message).Style(style.Gap(k.D(3)), style.Align(style.Center)).Children(func() {
		mark := ui.Box().Style(size(k, sp.W, sp.H))
		pixel.Paint(k, mark, func(g pixel.Canvas) { g.Sprite(0, 0, sp, 0, slot, 1) }, nil)
		pixel.Text(message, pixel.TextOptions{Slot: slot})
	})
}
