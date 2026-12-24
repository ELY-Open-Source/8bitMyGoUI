package game

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TimerHUDOptions struct{}

// TimerHUD shows TIME in seconds; under 30 it blinks red.
func TimerHUD(left func() time.Duration, o TimerHUDOptions) ui.Element {
	k := pixel.K()
	need("TimerHUD", "", "non-nil left", left)
	read := ui.NewMemo(func() time.Duration {
		d := left()
		if d < 0 {
			panic(fmt.Sprintf("game: TimerHUD %v left", d))
		}
		return d
	})
	read.Peek()
	name := k.Msg("time")
	n := ui.NewMemo(func() string { return fmt.Sprintf("%03d", int(math.Ceil(read.Get().Seconds()))) })
	hurry := ui.NewMemo(func() bool { return read.Get() < 30*time.Second })
	top := tagH(name) + 2
	el := ui.Box().Role(ui.RoleText).Label(func() string { return name + " " + n.Get() })
	sized(k, el, func() int { return max(tagW(name), 2*pixel.Measure(n.Get())) }, func() int { return top + 2*pixel.LineHeight })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		tag(g, 0, 0, name, pixel.Faint)
		ink := pixel.Ink
		if hurry.Peek() {
			ink = pixel.Bad
			// It blinks at 2 Hz; reduced, it holds steady.
			if !g.Reduce() && g.Busy(4)%2 == 1 {
				return
			}
		}
		g.Text(0, top-2, n.Peek(), ink, 2)
	}, func() {
		n.Get()
		hurry.Get()
	})
	return el
}
