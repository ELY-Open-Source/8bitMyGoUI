package game

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ExpBarOptions struct {
	// Width is in dots; zero means 96.
	Width int
}

// gain is a level and its xp toward next.
type gain struct{ level, xp, next int }

// ExpBar shows xp toward next and the level; ups flash.
func ExpBar(text string, level, xp, next func() int, o ExpBarOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	need("ExpBar", text, "non-nil level", level)
	need("ExpBar", text, "non-nil xp", xp)
	need("ExpBar", text, "non-nil next", next)
	w := pixel.Or("ExpBar Width", o.Width, 96)
	lv := func(n int) string { return fmt.Sprintf(k.Msg("level"), n) }
	read := ui.NewMemo(func() gain {
		now := gain{level(), xp(), next()}
		if now.level < 1 {
			panic(fmt.Sprintf("game: ExpBar level %d", now.level))
		}
		amount("ExpBar xp", now.xp, now.next)
		fits("ExpBar", w, lv(now.level), ratio(now.next, now.next))
		return now
	})
	up := read.Peek()
	var at time.Time
	el := ui.Box().Role(ui.RoleMeter).Label(text).Description(func() string {
		now := read.Get()
		return lv(now.level) + " " + ratio(now.xp, now.next)
	})
	top := headH(lv(up.level))
	sized(k, el, func() int { return w }, func() int { return top + 8 })
	ui.Watch(read.Get, func(now, _ gain) {
		// It fills as xp reaches next or the level rises.
		if now.level > up.level || now.level == up.level && now.xp == now.next && up.xp < now.next {
			at = c.Now()
		}
		up = now
		el.Repaint()
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		now := read.Peek()
		head(g, w, lv(now.level), ratio(now.xp, now.next))
		// A fill flashes 0.6 s; reduced, it jumps past.
		flash := !g.Reduce() && !at.IsZero() && since(g, at, 10, 6) < 6
		switch {
		case !flash:
			meter(g, 0, top, w, 8, float64(now.xp)/float64(now.next), pixel.Warn)
		case g.Busy(10)%2 == 0:
			meter(g, 0, top, w, 8, 1, pixel.Lit)
		default:
			meter(g, 0, top, w, 8, 1, pixel.Warn)
		}
	}, func() { read.Get() })
	return el
}
