package agent

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TokenManaOptions struct {
	// Width is in dots; zero means 120.
	Width int
}

// TokenMana shows a token budget's remainder as MP.
func TokenMana(text string, used, budget func() int, o TokenManaOptions) ui.Element {
	need("TokenMana", text, "used", used)
	need("TokenMana", text, "budget", budget)
	k := pixel.K()
	w := pixel.Or("TokenMana Width", o.Width, 120)
	mp := k.Msg("mp")
	type pool struct {
		left, budget int
		value        string
	}
	now := ui.NewMemo(func() pool {
		used, budget := used(), budget()
		if used < 0 || budget < 1 {
			panic(fmt.Sprintf("agent: TokenMana %d of %d", used, budget))
		}
		left := max(0, budget-used)
		value := tokens(left) + "/" + tokens(budget)
		if need := pixel.MicroWidth(mp) + 4 + pixel.MicroWidth(value); w < need {
			panic(fmt.Sprintf("agent: TokenMana Width %d is under %d", w, need))
		}
		return pool{left, budget, value}
	})
	el := ui.Box().Style(style.Width(k.D(w)), style.Height(k.D(15))).Role(ui.RoleMeter).Label(text).Description(func() string {
		v := now.Get()
		if v.left == 0 {
			return v.value + ", " + k.Msg("out_of_mana")
		}
		return v.value
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		v := now.Peek()
		ink := pixel.Ink
		if v.left == 0 {
			ink = pixel.Bad
		}
		g.Micro(0, 0, mp, pixel.Ink, 1)
		g.Micro(w-pixel.MicroWidth(v.value), 0, v.value, ink, 1)
		gauge(g, 0, 7, w, float64(v.left)/float64(v.budget), pixel.Info)
		// Ticks mark tenths; an empty well wears a Bad veil.
		for i := 1; i < 10; i++ {
			g.VLine(2+i*(w-4)/10, 9, 4, pixel.Edge)
		}
		if v.left == 0 {
			g.Checker(2, 9, w-4, 4, pixel.Bad)
		}
	}, func() { now.Get() })
	return el
}
