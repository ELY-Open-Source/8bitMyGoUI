package feedback

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LevelUpOptions struct{}

// LevelUp slides in LEVEL UP! with sparkles when level rises.
func LevelUp(value func() int, o LevelUpOptions) ui.Element {
	need("LevelUp", "level", value)
	k, lv := pixel.K(), ui.NewMemo(value)
	at := cued(lv.Get, rose)
	// Ten steps a second: six slide in, twenty stay.
	step := run(func() time.Time { return at.Get() }, 10, 26)
	title := ui.NewMemo(func() string { return k.Msg("level_up") + " LV " + strconv.Itoa(lv.Get()) })
	wide := func() int { return pixel.Measure(title.Get())*2 + 24 }
	return ui.Box().Children(func() {
		pixel.Show(func() bool { return step.Get() < 26 }, func() {
			el := ui.Box().Role(ui.RoleStatus).Label(title).
				Style(style.Width(func() float32 { return k.D(wide()) }), style.Height(k.D(40)))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				slide := 5 - min(step.Peek(), 5)
				if g.Reduce() {
					slide = 0
				}
				s := title.Peek()
				w := pixel.Measure(s)*2 + 24
				x := -slide * w / 5
				g.Clip(0, 0, g.W, g.H, func() {
					g.Frame(x, 4, w, 32, pixel.Window, pixel.Accent)
					g.Text(x+13, 5, s, pixel.Shade, 2)
					g.Text(x+12, 4, s, pixel.AccentInk, 2)
				})
				if slide > 0 {
					return
				}
				for i, at := range [][2]int{{2, 0}, {w - 14, 2}, {w / 2, 28}, {8, 26}} {
					if (g.Step(8)+i)%3 != 0 {
						g.Sprite(at[0], at[1], icon.Sparkle, 0, pixel.Warn, 1)
					}
				}
			}, func() {
				title.Get()
				step.Get()
			})
		})
	})
}
