package account

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// AccountSwitcher shows slots P1 to P4; empty names are free.
func AccountSwitcher(text string, names [4]string, current *ui.Signal[int]) ui.Element {
	need("AccountSwitcher", text, "current signal", current)
	k := pixel.K()
	watchChoice("AccountSwitcher", func() (int, int) { return current.Get(), len(names) })
	root := ui.Row().Style(style.Gap(k.D(4))).FocusGroup(ui.Horizontal).Role(ui.RoleRadioGroup).Label(text)
	root.Children(func() {
		for i, n := range names {
			say := n
			if n == "" {
				say = k.Msg("free_slot")
			}
			tag := fmt.Sprintf("P%d", i+1)
			label := func() string {
				if i == current.Get() {
					return tag + ", " + say + ", " + k.Msg("in_use")
				}
				return tag + ", " + say
			}
			card := pixel.Shell(ui.ButtonBase().Role(ui.RoleRadio).Label(label))
			card.Style(style.Width(k.D(64)), style.Height(k.D(62)))
			card.OnClick(func() {
				if current.Peek() == i {
					return
				}
				current.Set(i)
				slog.Debug("8bit: account switcher", "label", text, "slot", i+1)
				root.SetChanged()
			})
			color := players[i]
			pixel.Paint(k, card, func(g pixel.Canvas) {
				edge := pixel.Shade
				if current.Peek() == i {
					edge = color
				}
				g.Frame(0, 0, 64, 62, pixel.Raised, pixel.Face)
				g.Rect(0, 0, 64, 2, edge)
				g.Rect(0, 60, 64, 2, edge)
				g.Rect(2, 2, 60, 10, color)
				g.Micro(32-pixel.MicroWidth(tag)/2, 4, tag, pixel.AccentInk, 1)
				if n == "" {
					g.Checker(16, 14, 32, 32, pixel.Shade)
				} else {
					display.Face(g, 16, 14, n, 2)
				}
				name := pixel.Wrap(say, 60, 1)[0]
				g.Text(32-pixel.Measure(name)/2, 47, name, pixel.Ink, 1)
				g.Finish(g.State(card))
			}, func() { current.Get() })
		}
	})
	return root
}
