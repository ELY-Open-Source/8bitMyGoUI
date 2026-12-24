package game

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type HeartsOptions struct {
	// PerRow wraps the hearts; zero means 10.
	PerRow int
}

// Hearts shows hp of full hearts, in quarters.
func Hearts(text string, hp, full func() float64, o HeartsOptions) ui.Element {
	k := pixel.K()
	need("Hearts", text, "non-nil hp", hp)
	need("Hearts", text, "non-nil full", full)
	per := pixel.Or("Hearts PerRow", o.PerRow, 10)
	read := ui.NewMemo(func() [2]float64 {
		hp, full := hp(), full()
		if full < 1 || full != math.Trunc(full) || !(hp >= 0 && hp <= full) || hp*4 != math.Trunc(hp*4) {
			panic(fmt.Sprintf("game: Hearts %v of %v; hearts are whole, health in quarters", hp, full))
		}
		return [2]float64{hp, full}
	})
	read.Peek()
	el := ui.Box().Role(ui.RoleMeter).Label(text).Description(func() string {
		now := read.Get()
		return strconv.FormatFloat(now[0], 'f', -1, 64) + "/" + strconv.Itoa(int(now[1]))
	})
	sized(k, el, func() int { return min(int(read.Get()[1]), per)*11 + 1 },
		func() int { return (int(read.Get()[1])+per-1)/per*10 + 2 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		hp, n := read.Peek()[0], int(read.Peek()[1])
		for i := range n {
			x, y := i%per*11, i/per*10
			// Quarters fill from the bottom left, clockwise.
			q := min(4, max(0, int(hp*4)-4*i))
			for j, part := range [][2]int{{0, 6}, {0, 0}, {6, 0}, {6, 6}} {
				if j < q {
					g.Clip(x+part[0], y+part[1], 6, 6, func() { g.Sprite(x, y, icon.Heart, 0, pixel.Bad, 1) })
				}
			}
			g.Sprite(x, y, icon.HeartEmpty, 0, pixel.Edge, 1)
		}
	}, func() { read.Get() })
	return el
}
