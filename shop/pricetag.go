package shop

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PriceTagOptions struct {
	// Was is the price before a sale; zero means none.
	Was      int
	Currency Currency
}

// PriceTag is a coin and amount; sales strike the old.
func PriceTag(price int, o PriceTagOptions) ui.Element {
	k := pixel.K()
	sp, word := coin(k, o.Currency)
	now, was := amount("PriceTag", price), amount("PriceTag Was", o.Was)
	if o.Was != 0 && o.Was <= price {
		panic(fmt.Sprintf("shop: PriceTag sale from %d to %d raises it", o.Was, price))
	}
	say, w, wasW := now+" "+word, 14+pixel.Measure(now), 0
	if o.Was > 0 {
		say += ", " + fmt.Sprintf(k.Msg("was"), was)
		wasW = pixel.Measure(was) + 6
	}
	el := ui.Box().Role(ui.RoleText).Label(say)
	el.Style(style.Width(k.D(w+wasW)), style.Height(k.D(pixel.LineHeight)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Sprite(0, 2, sp, 0, pixel.Ink, 1)
		ink := pixel.Ink
		// On sale the old price is struck, the new red.
		if wasW > 0 {
			g.Text(14, 0, was, pixel.Faint, 1)
			g.HLine(13, pixel.LineHeight/2, wasW-4, pixel.Bad)
			ink = pixel.Bad
		}
		g.Text(14+wasW, 0, now, ink, 1)
	}, nil)
	return el
}
