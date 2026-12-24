package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ScreenShakeOptions struct {
	// Cue follows and shakes the content as it changes.
	Cue func() int
	// Amount is the widest jolt in dots; zero means 3.
	Amount int
}

// quakes are the jolts, a step each, in Amount thirds.
var quakes = [...][2]int{{3, -2}, {-3, 2}, {2, 3}, {-3, -2}, {2, 1}, {-1, -2}, {1, 1}, {-1, 0}, {0, 0}}

// joltTime is a step at 15 fps.
const joltTime = time.Second / 15

// ScreenShake jolts its content both ways, settling as it goes.
func ScreenShake(o ScreenShakeOptions, content func()) ui.Element {
	checkContent("ScreenShake", content)
	a := pixel.Or("ScreenShake Amount", o.Amount, 3)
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
	now := pixel.At(func(now time.Time) time.Time {
		at := start.Get()
		n := joltAt(at, now)
		if n == len(quakes)-1 {
			return time.Time{}
		}
		return at.Add(time.Duration(n+1) * joltTime)
	})
	return ui.Box().Style(s.Padding(func() s.Edges {
		q := quakes[joltAt(start.Get(), now.Get())]
		dx, dy := q[0]*a/3, q[1]*a/3
		return s.Pad(k.D(a+dy), k.D(a-dx), k.D(a-dy), k.D(a+dx))
	})).Children(content)
}

// joltAt is the jolt now, for a shake from start.
func joltAt(start, now time.Time) int {
	last := len(quakes) - 1
	if start.IsZero() {
		return last
	}
	return int(min(max(0, now.Sub(start))/joltTime, time.Duration(last)))
}
