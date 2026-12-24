package feedback

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ShakeOptions struct {
	// Cue follows and shakes the child as it changes.
	Cue func() int
}

// shakes are the child's offsets in dots, a step each.
var shakes = [...]int{2, -2, 2, -2, 1, -1, 0}

// Shake jolts its child side to side briefly.
func Shake(o ShakeOptions, content func()) ui.Element {
	need("Shake", "content", content)
	c, k, cue := ui.Current(), pixel.K(), pixel.Flag(o.Cue)
	// A zero start is a shake not cued, or spent.
	start, first := ui.NewSignal(time.Time{}), true
	type state struct {
		cue    int
		reduce bool
	}
	ui.Watch(func() state { return state{cue.Get(), k.Reduce().Get()} }, func(now, was state) {
		switch {
		case now.reduce:
			start.Set(time.Time{})
		case !first && now.cue != was.cue:
			start.Set(c.Now())
		}
		first = false
	})
	step := run(func() time.Time { return start.Get() }, 15, len(shakes)-1)
	return ui.Box().Style(style.Padding(func() style.Edges {
		dx := shakes[step.Get()]
		return style.Pad(0, k.D(2-dx), 0, k.D(2+dx))
	})).Children(content)
}
