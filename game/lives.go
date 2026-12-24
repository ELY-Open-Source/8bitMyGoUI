package game

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LivesOptions struct {
	// Sprite is the life icon; nil means Hero.
	Sprite *pixel.Sprite
}

// Lives shows a life icon and ×count.
func Lives(text string, n func() int, o LivesOptions) ui.Element {
	k := pixel.K()
	need("Lives", text, "non-nil n", n)
	sp := o.Sprite
	if sp == nil {
		sp = Hero
	}
	count := ui.NewMemo(func() string {
		v := n()
		if v < 0 {
			panic(fmt.Sprintf("game: Lives %d", v))
		}
		return "×" + strconv.Itoa(v)
	})
	count.Peek()
	el := ui.Box().Role(ui.RoleImage).Label(text).Description(count)
	sized(k, el, func() int { return sp.W + 2 + pixel.Measure(count.Get()) }, func() int { return max(sp.H, pixel.LineHeight) })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Sprite(0, (g.H-sp.H)/2, sp, 0, pixel.Ink, 1)
		g.Text(sp.W+2, (g.H-pixel.LineHeight)/2, count.Peek(), pixel.Ink, 1)
	}, func() { count.Get() })
	return el
}
