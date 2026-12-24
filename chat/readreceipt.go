package chat

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ReadReceiptOptions struct {
	// Scale is 1–4; zero means 1.
	Scale int
}

var check = pixel.MustSprite(`
....#
...##
#.##.
###..
.#...
`)

// ReadReceipt shows one check once sent, two once read.
func ReadReceipt[V ui.BoolValue](read V, o ReadReceiptOptions) ui.Element {
	need("ReadReceipt", "", "read", read)
	k := pixel.K()
	sc := pixel.Or("ReadReceipt Scale", o.Scale, 1)
	if sc > 4 {
		panic(fmt.Sprintf("chat: ReadReceipt Scale %d outside 1–4", sc))
	}
	seen := pixel.Bool(read)
	label := func() string {
		if seen.Get() {
			return k.Msg("seen")
		}
		return k.Msg("sent")
	}
	width := func() float32 {
		if seen.Get() {
			return k.D((check.W + 3) * sc)
		}
		return k.D(check.W * sc)
	}
	el := ui.Box().Role(ui.RoleImage).Label(ui.NewMemo(label)).Style(style.Width(width), style.Height(k.D(check.H*sc)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		if !seen.Peek() {
			g.Sprite(0, 0, check, 0, pixel.Faint, sc)
			return
		}
		g.Sprite(0, 0, check, 0, pixel.Info, sc)
		g.Sprite(3*sc, 0, check, 0, pixel.Info, sc)
	}, func() { seen.Get() })
	return el
}
