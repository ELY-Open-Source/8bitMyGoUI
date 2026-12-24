package tabletop

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// stepAt counts frames since start, done once landed.
func stepAt(start, now time.Time, fps, done int) int {
	if start.IsZero() {
		return done
	}
	// A clock stepping back holds at zero.
	return int(min(max(0, now.Sub(start))/(time.Second/time.Duration(fps)), time.Duration(done)))
}

// spin is the frame of a toss a cue starts.
func spin(k pixel.Kit, cue func() int, fps, done int) *ui.Memo[int] {
	c, start := ui.Current(), ui.NewSignal(time.Time{})
	first := true
	ui.Watch(pixel.Flag(cue).Get, func(_, _ int) {
		if !first && !k.Reduce().Peek() {
			start.Set(c.Now())
		}
		first = false
	})
	// Reduce Motion lands it, so nothing resumes later.
	ui.Watch(k.Reduce().Get, func(on, _ bool) {
		if on {
			start.Set(time.Time{})
		}
	})
	now := pixel.At(func(now time.Time) time.Time {
		s := start.Get()
		n := stepAt(s, now, fps, done)
		if n >= done {
			return now
		}
		return s.Add(time.Duration(n+1) * (time.Second / time.Duration(fps)))
	})
	return ui.NewMemo(func() int {
		s, t := start.Get(), now.Get()
		return stepAt(s, t, fps, done)
	})
}
