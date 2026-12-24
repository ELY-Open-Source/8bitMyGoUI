package game

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CoinCounterOptions struct {
	// Scale is 1–4; zero means 1.
	Scale int
}

// CoinCounter spins a coin beside a count that ticks up.
func CoinCounter(text string, coins func() int, o CoinCounterOptions) ui.Element {
	k := pixel.K()
	need("CoinCounter", text, "non-nil coins", coins)
	read := ui.NewMemo(func() int {
		n := coins()
		if n < 0 {
			panic(fmt.Sprintf("game: CoinCounter %d", n))
		}
		return n
	})
	read.Peek()
	sc := pixel.Or("CoinCounter Scale", o.Scale, 1)
	return ui.Row().Style(style.Gap(k.D(2*sc)), style.Align(style.Center)).Role(ui.RoleGroup).Label(text).Children(func() {
		display.Sprite(coin, display.SpriteOptions{Scale: sc, FPS: 8})
		feedback.CountUp(read.Get, feedback.CountUpOptions{Scale: sc})
	})
}
