package feedback

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type SuccessStateOptions struct {
	// Stars pop in one by one; zero means 3.
	Stars int
}

// SuccessState is STAGE CLEAR! with stars popping in steps.
func SuccessState(message string, o SuccessStateOptions) ui.Element {
	k := pixel.K()
	n := pixel.Or("SuccessState Stars", o.Stars, 3)
	start := ui.Current().Now()
	// Stars come four a second; Reduce Motion shows them all.
	count := func(now time.Time) int { return min(n+1, max(0, int(now.Sub(start)*4/time.Second))) }
	now := pixel.At(func(now time.Time) time.Time {
		if k.Reduce().Get() || count(now) > n {
			return time.Time{}
		}
		return start.Add(time.Duration(count(now)+1) * time.Second / 4)
	})
	shown := ui.NewMemo(func() int {
		if k.Reduce().Get() {
			return n + 1
		}
		return count(now.Get())
	})
	col := ui.Column().Role(ui.RoleStatus).Label(k.Msg("stage_clear")).Style(style.Gap(k.D(8)), style.Padding(k.D(16)), style.Align(style.Center))
	return col.Children(func() {
		text.ShadowText(k.Msg("stage_clear"), text.ShadowTextOptions{Slot: pixel.Good, Scale: 3})
		w := icon.Star.W*2 + 4
		row := ui.Box().Style(size(k, n*w, icon.Star.H*2+4))
		pixel.Paint(k, row, func(g pixel.Canvas) {
			s := shown.Peek()
			for i := range min(s, n) {
				if i == s-1 {
					for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
						g.Sprite(i*w+2+d[0], 2+d[1], icon.Star, 0, pixel.Lit, 2)
					}
				}
				g.Sprite(i*w+2, 2, icon.Star, 0, pixel.Warn, 2)
			}
		}, func() { shown.Get() })
		pixel.Text(message, pixel.TextOptions{})
	})
}
