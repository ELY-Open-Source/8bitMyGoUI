package feedback

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type AchievementOptions struct {
	// Cue follows and shows the card as it changes.
	Cue func() int
	// Width is in dots; zero means 200.
	Width int
}

// Achievement slides a trophy card in, holds it, then out.
func Achievement(title string, o AchievementOptions) ui.Element {
	k := pixel.K()
	w := pixel.Or("Achievement Width", o.Width, 200)
	at := cued(pixel.Flag(o.Cue).Get, changed)
	// Ten steps a second; in by 5, gone by 40.
	step := run(func() time.Time { return at.Get() }, 10, 40)
	return ui.Box().Children(func() {
		pixel.Show(func() bool { return step.Get() < 40 }, func() {
			head := k.Msg("achievement")
			el := ui.Box().Role(ui.RoleStatus).Label(head + " " + title).Style(size(k, w, 40))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				n, out := step.Peek(), 0
				switch {
				case g.Reduce():
				case n < 5:
					out = 5 - n
				case n >= 35:
					out = n - 34
				}
				x := out * w / 5
				g.Clip(0, 0, g.W, g.H, func() {
					g.Frame(x, 0, w, 40, pixel.Window, pixel.Face)
					g.Sprite(x+6, 8, icon.Trophy, 0, pixel.Warn, 2)
					g.Text(x+36, 4, head, pixel.Faint, 1)
					g.Text(x+36, 20, title, pixel.Ink, 1)
				})
			}, func() { step.Get() })
		})
	})
}
