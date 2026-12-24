package agent

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CostCoinsOptions struct {
	// Symbol leads the amount; zero means "$".
	Symbol string
}

// CostCoins stacks cost as gold dollars, silver dimes, bronze cents.
func CostCoins(text string, cents func() int, o CostCoinsOptions) ui.Element {
	need("CostCoins", text, "cents", cents)
	k := pixel.K()
	sym := o.Symbol
	if sym == "" {
		sym = "$"
	}
	type pile struct {
		cents        int
		amount       string
		counts, cols [3]int
		stacks, w    int
	}
	now := ui.NewMemo(func() pile {
		cents := cents()
		if cents < 0 {
			panic(fmt.Sprintf("agent: CostCoins of %d cents", cents))
		}
		v := pile{cents: cents, amount: fmt.Sprintf("%s%d.%02d", sym, cents/100, cents%100), counts: [3]int{cents / 100, cents / 10 % 10, cents % 10}, stacks: 8}
		for i, n := range v.counts {
			v.cols[i] = max(14, pixel.MicroWidth(strconv.Itoa(n))+2)
			v.stacks += v.cols[i]
		}
		v.w = max(v.stacks, pixel.Measure(v.amount))
		return v
	})
	e := sized(k, ui.Box(), func() int { return now.Get().w }, func() int { return 66 }).Role(ui.RoleImage).Label(text).
		Description(func() string { return now.Get().amount })
	// A change drops each stack's top coin in.
	shot := pixel.Cued(e, func() int { return now.Get().cents }, 12, 3)
	pixel.Paint(k, e, func(g pixel.Canvas) {
		v := now.Peek()
		drop := []int{-6, -3, -1, 0}[g.Shot(shot)]
		x := (v.w - v.stacks) / 2
		for i, n := range v.counts {
			cx := x + (v.cols[i]-12)/2
			g.HLine(cx, 42, 12, pixel.Shade)
			top := min(n, 10)
			for j := range top {
				y := 38 - 3*j
				if j == top-1 {
					y += drop
				}
				coin(g, cx, y, i)
			}
			s := strconv.Itoa(n)
			g.Micro(x+(v.cols[i]-pixel.MicroWidth(s))/2, 45, s, pixel.Ink, 1)
			x += v.cols[i] + 4
		}
		g.Text((v.w-pixel.Measure(v.amount))/2, 50, v.amount, pixel.Ink, 1)
	}, func() { now.Get() })
	return e
}

// coin draws one edge-on: 0 gold, 1 silver, 2 bronze.
func coin(g pixel.Canvas, x, y, metal int) {
	fill := pixel.Warn
	if metal == 1 {
		fill = pixel.Face
	}
	g.HLine(x+1, y, 10, pixel.Edge)
	g.Rect(x, y+1, 12, 2, pixel.Edge)
	g.Rect(x+1, y+1, 10, 2, fill)
	if metal == 2 {
		g.Checker(x+1, y+1, 10, 2, pixel.Bad)
	}
	g.Dot(x+2, y+1, pixel.Lit)
	g.HLine(x+1, y+3, 10, pixel.Edge)
}
