package shop

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type WalletOptions struct {
	// Digits pads each balance; zero fits the number.
	Digits int
}

// Wallet shows gold and gem balances that roll on change.
func Wallet(gold, gems func() int, o WalletOptions) ui.Element {
	need("Wallet", "", gold != nil, "gold")
	need("Wallet", "", gems != nil, "gems")
	k := pixel.K()
	_, gw := coin(k, Gold)
	_, mw := coin(k, Gems)
	said := ui.NewMemo(func() string {
		g, m := amount("Wallet gold", gold()), amount("Wallet gems", gems())
		return g + " " + gw + ", " + m + " " + mw
	})
	// Checked before an odometer can meet a negative.
	ui.Effect(func() { said.Get() })
	root := ui.Column().Role(ui.RoleGroup).Label(k.Msg("wallet")).Description(said)
	root.Style(style.Gap(k.D(2)))
	return root.Children(func() {
		for _, row := range []struct {
			cur Currency
			n   func() int
		}{{Gold, gold}, {Gems, gems}} {
			sp, _ := coin(k, row.cur)
			line := ui.Row()
			line.Style(style.Gap(k.D(4)), style.Align(style.Center))
			line.Children(func() {
				art := ui.Box().Style(style.Width(k.D(12)), style.Height(k.D(12)))
				pixel.Paint(k, art, func(g pixel.Canvas) { g.Sprite(0, 0, sp, 0, pixel.Ink, 1) }, nil)
				text.Odometer(row.n, text.OdometerOptions{Digits: o.Digits})
			})
		}
	})
}
