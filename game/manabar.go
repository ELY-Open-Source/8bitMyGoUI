package game

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ManaBarOptions struct {
	// Width is in dots; zero means 96.
	Width int
	// Tick marks every Tick points; zero means 10.
	Tick int
}

// ManaBar shows mp of full, ticked every few points.
func ManaBar(text string, mp, full func() int, o ManaBarOptions) ui.Element {
	k := pixel.K()
	read := vitals("ManaBar mp", text, mp, full)
	w := pixel.Or("ManaBar Width", o.Width, 96)
	ui.Effect(func() {
		most := read.Get().most
		fits("ManaBar", w, text, ratio(most, most))
	})
	step := pixel.Or("ManaBar Tick", o.Tick, 10)
	top := headH(text)
	el := ui.Box().Role(ui.RoleMeter).Label(text).Description(func() string { return ratio(read.Get().v, read.Get().most) })
	sized(k, el, func() int { return w }, func() int { return top + 8 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		now := read.Peek()
		mp, full := now.v, now.most
		head(g, w, text, ratio(mp, full))
		meter(g, 0, top, w, 8, float64(mp)/float64(full), pixel.Info)
		// Ticks under two dots apart are left out.
		if float64(step)/float64(full)*float64(w-4) < 2 {
			return
		}
		for v := step; v < full; v += step {
			g.VLine(2+min(w-5, int(float64(v)/float64(full)*float64(w-4))), top+2, 4, pixel.Edge)
			if v > full-step {
				break
			}
		}
	}, func() { read.Get() })
	return el
}
