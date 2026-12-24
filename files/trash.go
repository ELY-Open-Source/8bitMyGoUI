package files

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var (
	binEmpty = pixel.MustSprite(`
		................
		......eeee......
		..eeeeelleeeee..
		..elllllllllle..
		..eeeeeeeeeeee..
		...essssssssse..
		...eslslslslse..
		...eslslslslse..
		...eslslslslse..
		...eslslslslse..
		...eslslslslse..
		...eslslslslse..
		...eslslslslse..
		...essssssssse..
		....eeeeeeeee...
		................`)
	// Crumpled paper peeks out from under the lid.
	binFull = pixel.MustSprite(`
		......ee........
		.....elle.ee....
		..eeeeleeeelee..
		..elllllllllle..
		..eeeeeeeeeeee..
		...essssssssse..
		...eslslslslse..
		...eslslslslse..
		...eslslslslse..
		...eslslslslse..
		...eslslslslse..
		...eslslslslse..
		...eslslslslse..
		...essssssssse..
		....eeeeeeeee...
		................`)
)

// Trash is a bin with its count; EMPTY clears it.
func Trash(text string, count func() int, onEmpty func()) ui.Element {
	need("Trash", text, "count", count)
	need("Trash", text, "onEmpty", onEmpty)
	k := pixel.K()
	n := ui.NewMemo(func() int {
		v := count()
		if v < 0 {
			panic(fmt.Sprintf("files: Trash count %d", v))
		}
		return v
	})
	n.Peek()
	empty := ui.NewMemo(func() bool { return n.Get() == 0 })
	root := ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Role(ui.RoleGroup).Label(text)
	root.Children(func() {
		bin := ui.Box().Style(s.Width(k.D(32)), s.Height(k.D(32)))
		pixel.Paint(k, bin, func(g pixel.Canvas) {
			art := binEmpty
			if !empty.Peek() {
				art = binFull
			}
			g.Sprite(0, 0, art, 0, pixel.Ink, 2)
		}, func() { empty.Get() })
		ui.Column().Style(s.Gap(k.D(3))).Children(func() {
			pixel.Text(func() string {
				if empty.Get() {
					return k.Msg("empty")
				}
				return fmt.Sprintf(k.Msg("in_bin"), n.Get())
			}, pixel.TextOptions{})
			b := input.Button(k.Msg("empty_trash"), func() {
				slog.Debug("8bit: trash emptied", "label", text, "count", n.Peek())
				onEmpty()
			}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Danger)})
			b.Disabled(empty)
			pixel.Park(b, empty.Get)
		})
	})
	return root
}
