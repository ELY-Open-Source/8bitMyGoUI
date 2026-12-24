package chat

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SystemMessageOptions struct {
	// Slot inks the line; zero means Faint.
	Slot pixel.Slot
}

// diamond flanks a system message.
var diamond = pixel.MustSprite(`
.#.
###
.#.
`)

// SystemMessage centers a notice, such as PLAYER 2 HAS JOINED.
func SystemMessage(text string, o SystemMessageOptions) ui.Element {
	k := pixel.K()
	ink := o.Slot
	if ink == pixel.Ink {
		ink = pixel.Faint
	}
	w := tagW(text) + 16
	el := ui.Box().Role(ui.RoleText).Label(text).Style(style.AlignSelf(style.Center), style.Width(k.D(w)), style.Height(k.D(pixel.LineHeight)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		y := (pixel.LineHeight - diamond.H) / 2
		g.Sprite(0, y, diamond, 0, pixel.Accent, 1)
		tag(g, 8, 0, text, ink)
		g.Sprite(w-diamond.W, y, diamond, 0, pixel.Accent, 1)
	}, nil)
	return el
}
