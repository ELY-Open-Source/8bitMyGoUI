package game

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LootPopupOptions struct {
	Disabled func() bool
	// OnClose hears OK, Escape or a click outside.
	OnClose func()
}

// LootPopup announces YOU GOT: an item, rising, until OK.
func LootPopup(it func() data.Item, open *ui.Signal[bool], o LootPopupOptions) {
	k := pixel.K()
	need("LootPopup", "", "non-nil it", it)
	need("LootPopup", "", "non-nil open signal", open)
	item := ui.NewMemo(func() data.Item {
		now := it()
		if now.Sprite == nil {
			panic(fmt.Sprintf("game: LootPopup item %q has no sprite", now.Name))
		}
		return now
	})
	item.Peek()
	title := func() string { return fmt.Sprintf(k.Msg("you_got"), item.Get().String()) }
	// The width is fixed as the popup is made.
	w := max(140, pixel.Measure(ui.Untrack(title))+24)
	closed := func() {
		if o.OnClose != nil {
			o.OnClose()
		}
	}
	overlay.Dialog(title, open, overlay.DialogOptions{
		Actions: []overlay.Action{{ID: "ok", Label: k.Msg("ok")}}, Width: w, Disabled: o.Disabled,
		OnAction: func(string) { closed() }, OnClose: closed,
	}, func() {
		c := ui.Current()
		el := ui.Box().Role(ui.RoleImage).Label(func() string { return item.Get().String() })
		sized(k, el, func() int { return w - 24 }, func() int { return 3*item.Get().Sprite.H + 12 })
		// The item rises 8 dots; reduced, it starts up.
		shown := c.Now()
		pixel.Paint(k, el, func(g pixel.Canvas) {
			sp, rise := item.Peek().Sprite, 8
			if !g.Reduce() {
				rise = since(g, shown, 15, 8)
			}
			x := (g.W - 3*sp.W) / 2
			g.Sprite(x, g.H-3*sp.H-rise-2, sp, 0, pixel.Ink, 3)
			if rise == 8 {
				for _, d := range [][2]int{{-4, 2}, {3 * sp.W, 4}, {-2, 3 * sp.H / 2}, {3*sp.W + 2, 3 * sp.H / 2}} {
					g.Rect(x+d[0], d[1], 2, 2, pixel.Warn)
				}
			}
		}, func() { item.Get() })
	})
}
