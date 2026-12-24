package tabletop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PlayingCardOptions struct {
	// Back shows the card face down.
	Back func() bool
}

// PlayingCard is a card: rank and suit, or its back.
func PlayingCard(cd func() Card, o PlayingCardOptions) ui.Element {
	if cd == nil {
		panic("tabletop: PlayingCard requires non-nil card")
	}
	k, back := pixel.K(), pixel.Flag(o.Back)
	shown := follow(func() Card {
		c := cd()
		c.check("PlayingCard")
		return c
	})
	name := func() string {
		if back.Get() {
			return k.Msg("card_back")
		}
		return shown.Get().name(k)
	}
	el := ui.Box().Style(s.Width(k.D(cardW)), s.Height(k.D(cardH))).Role(ui.RoleImage).Label(name)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		drawCard(g, 0, 0, shown.Peek(), back.Peek())
	}, func() {
		shown.Get()
		back.Get()
	})
	return el
}
