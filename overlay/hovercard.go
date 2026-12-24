package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type HoverCardOptions struct {
	// Width is the card's in dots; zero means 160.
	Width int
}

// HoverCard shows card below trigger while either is hovered.
func HoverCard(text string, o HoverCardOptions, trigger func(), card func()) ui.Element {
	who := named("HoverCard", text)
	need(who, "trigger", trigger)
	need(who, "card", card)
	k := pixel.K()
	w := pixel.Or("HoverCard Width", o.Width, 160)
	c, onCard := ui.Current(), ui.NewSignal(false)
	wrap := ui.Box()
	wrap.Children(trigger)
	held := hint(wrap, 0)
	// A leave waits: the pointer may enter the other part.
	enter := func(in bool) {
		if in {
			onCard.Set(true)
		} else {
			c.Post(func() { onCard.Set(false) })
		}
	}
	pixel.Show(func() bool { return held.Get() || onCard.Get() }, func() {
		in := pixel.Keep()
		ui.AttachTo(wrap, ui.Placement{Side: ui.SideBottom, EdgeMargin: -1}, func(panel ui.Element) {
			in(func() {
				ui.OnCleanup(func() { onCard.Set(false) })
				e := ui.Column().OnHover(enter).Role(ui.RoleGroup).Label(text).Style(s.Width(k.D(w)), s.Padding(k.D(6)))
				frame(e)
				e.Children(card)
			})
		})
	})
	return wrap
}
