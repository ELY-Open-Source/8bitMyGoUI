package shop

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Ware is something for sale.
type Ware struct {
	Name string
	// Sprite is at most 16 dots square.
	Sprite *pixel.Sprite
	Price  int
	// Was is the price before a sale; zero means none.
	Was      int
	Currency Currency
}

type ShopItemOptions struct {
	// Short says the wallet cannot pay; BUY turns off.
	Short func() bool
}

// ShopItem is a ware's sprite, name, price and BUY.
func ShopItem(w Ware, onBuy func(), o ShopItemOptions) ui.Element {
	need("ShopItem", w.Name, onBuy != nil, "onBuy")
	k := pixel.K()
	if w.Name == "" || w.Sprite == nil || w.Sprite.W > 16 || w.Sprite.H > 16 {
		panic(fmt.Sprintf("shop: ShopItem %q needs a sprite of 16 dots at most", w.Name))
	}
	short := pixel.Flag(o.Short)
	// The line is kept, so shelves of cards stay even.
	line := ui.NewMemo(func() string {
		if short.Get() {
			return k.Msg("not_enough")
		}
		return ""
	})
	return layout.Panel(layout.PanelOptions{Style: pixel.Raised}, func() {
		col := ui.Column()
		col.Style(style.Width(k.D(96)), style.Gap(k.D(3)), style.Align(style.Center))
		col.Children(func() {
			art := ui.Box().Style(style.Width(k.D(32)), style.Height(k.D(32)))
			pixel.Paint(k, art, func(g pixel.Canvas) {
				g.Sprite(16-w.Sprite.W, 16-w.Sprite.H, w.Sprite, 0, pixel.Ink, 2)
			}, nil)
			name := pixel.Wrap(w.Name, 92, 1)[0]
			title := ui.Box().Role(ui.RoleText).Label(w.Name)
			title.Style(style.Width(style.Fill), style.Height(k.D(pixel.LineHeight)))
			pixel.Paint(k, title, func(g pixel.Canvas) {
				g.Text((g.W-pixel.Measure(name))/2, 0, name, pixel.Ink, 1)
			}, nil)
			PriceTag(w.Price, PriceTagOptions{Was: w.Was, Currency: w.Currency})
			buy := input.Button(k.Msg("buy"), func() {
				slog.Debug("8bit: shop buy", "ware", w.Name)
				onBuy()
			}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary), Size: input.Small, Label: k.Msg("buy") + " " + w.Name}).Disabled(short)
			pixel.Park(buy, short.Get)
			note := ui.Box().Role(ui.RoleText).Label(line)
			note.Style(style.Width(func() float32 { return k.D(pixel.Measure(line.Get())) }), style.Height(k.D(pixel.LineHeight)))
			pixel.Paint(k, note, func(g pixel.Canvas) {
				g.Text(0, 0, line.Peek(), pixel.Bad, 1)
			}, func() { line.Get() })
		})
	})
}
