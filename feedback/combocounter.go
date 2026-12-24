package feedback

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ComboCounterOptions struct{}

// ComboCounter shows ×n COMBO!, popping bigger as n rises.
func ComboCounter(count func() int, o ComboCounterOptions) ui.Element {
	need("ComboCounter", "count", count)
	k, n := pixel.K(), ui.NewMemo(count)
	at := cued(n.Get, rose)
	step := run(func() time.Time { return at.Get() }, 10, 2)
	tag := k.Msg("combo")
	times := func() string { return "×" + strconv.Itoa(n.Get()) }
	width := func() float32 { return k.D(pixel.Measure(times())*3 + 6 + pixel.Measure(tag)*2 + 2) }
	return ui.Box().Children(func() {
		pixel.Show(func() bool { return n.Get() > 0 }, func() {
			el := ui.Box().Role(ui.RoleStatus).Label(func() string { return times() + " " + tag }).
				Style(style.Width(width), style.Height(k.D(3*pixel.LineHeight+2)))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				s := "×" + strconv.Itoa(n.Peek())
				x := pixel.Measure(s)*3 + 6
				word := func(dx, dy int, ink pixel.Slot) {
					g.Text(1+dx, 1+dy, s, ink, 3)
					g.Text(x+dx, pixel.LineHeight+dy, tag, ink, 2)
				}
				word(1, 1, pixel.Shade)
				if !g.Reduce() && step.Peek() < 2 {
					for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
						word(d[0], d[1], pixel.Warn)
					}
				}
				word(0, 0, pixel.Warn)
			}, func() {
				n.Get()
				step.Get()
			})
		})
	})
}
