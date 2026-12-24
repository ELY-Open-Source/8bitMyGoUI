package game

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type EndingCardOptions struct {
	// Width and Height are dots; zeros mean 200 by 80.
	Width, Height int
	// Cue fades it in again each time it changes.
	Cue func() int
}

// EndingCard dithers THE END in, step by step.
func EndingCard(o EndingCardOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	w, h := pixel.Or("EndingCard Width", o.Width, 200), pixel.Or("EndingCard Height", o.Height, 80)
	s := k.Msg("the_end")
	if w < 3*pixel.Measure(s) || h < 3*pixel.LineHeight {
		panic(fmt.Sprintf("game: EndingCard %d×%d is too small for %q", w, h, s))
	}
	el := ui.Box().Role(ui.RoleText).Label(s)
	sized(k, el, func() int { return w }, func() int { return h })
	var at time.Time
	cue := pixel.Flag(o.Cue)
	ui.Watch(cue.Get, func(int, int) {
		at = c.Now()
		el.Repaint()
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		level := 16
		// It fades in over 2 s; reduced, at once.
		if !g.Reduce() {
			level = since(g, at, 8, 16)
		}
		g.Rect(0, 0, w, h, pixel.Ink)
		g.TextVeil((w-3*pixel.Measure(s))/2, (h-3*pixel.LineHeight)/2, s, pixel.Back, level, 3)
	}, func() {})
	return el
}
