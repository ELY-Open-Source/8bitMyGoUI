package game

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Fighter is a portrait in the turn order.
type Fighter struct {
	Name     string
	Portrait *pixel.Sprite
	Foe      bool
}

type TurnOrderOptions struct{}

// TurnOrder rows portraits in order, the active raised.
func TurnOrder[V ui.ListValue[Fighter]](text string, order V, active func() int, o TurnOrderOptions) ui.Element {
	k := pixel.K()
	need("TurnOrder", text, "non-nil active", active)
	all := followed(reader[Fighter]("TurnOrder", text, order), func(list []Fighter) {
		for _, f := range list {
			if f.Portrait == nil {
				panic(fmt.Sprintf("game: fighter %q has no portrait", f.Name))
			}
		}
	})
	at := ui.NewMemo(func() int {
		a, n := active(), len(all.Get())
		if a < 0 || a >= n {
			panic(fmt.Sprintf("game: TurnOrder active %d of %d", a, n))
		}
		return a
	})
	at.Peek()
	// Assistive technology hears who acts, from the active one on.
	el := ui.Box().Role(ui.RoleImage).Label(text).Description(func() string {
		list, a := all.Get(), at.Get()
		names := make([]string, len(list))
		for i := range list {
			names[i] = list[(a+i)%len(list)].Name
		}
		return strings.Join(names, ", ")
	})
	sized(k, el, func() int { return len(all.Get()) * 19 }, func() int { return 22 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		active := at.Peek()
		for i, f := range all.Peek() {
			x, y, edge := i*19, 5, pixel.Good
			if f.Foe {
				edge = pixel.Bad
			}
			if i == active {
				y, edge = 0, pixel.Accent
			}
			g.Rect(x, y, 18, 17, edge)
			g.Rect(x+1, y+1, 16, 15, pixel.Well)
			g.Sprite(x+3, y+3, f.Portrait, 0, pixel.Ink, 1)
		}
	}, func() {
		all.Get()
		at.Get()
	})
	return el
}
