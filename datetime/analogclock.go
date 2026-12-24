package datetime

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type AnalogClockOptions struct {
	// Size is the face's width in dots; zero means 48.
	Size int
}

// AnalogClock ticks each second; its hands are Bresenham lines.
func AnalogClock(o AnalogClockOptions) ui.Element {
	k := pixel.K()
	size := pixel.Or("AnalogClock Size", o.Size, 48)
	now := every(time.Second, nil)
	// hand ends at turn (0–1 from twelve) and length r.
	hand := func(cx, cy int, turn float64, r int) (int, int) {
		a := turn * 2 * math.Pi
		return cx + int(math.Round(float64(r)*math.Sin(a))), cy - int(math.Round(float64(r)*math.Cos(a)))
	}
	el := ui.Box().Role(ui.RoleImage).Label(func() string { return now.Get().Format("15:04:05") })
	el.Style(style.Width(k.D(size)), style.Height(k.D(size)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		h, m, s := now.Peek().Clock()
		cx, cy, rad := size/2, size/2, size/2-1
		g.Disc(cx, cy, rad, pixel.Face)
		g.Circle(cx, cy, rad, pixel.Edge)
		for i := range 12 {
			x, y := hand(cx, cy, float64(i)/12, rad-3)
			g.Dot(x, y, pixel.Edge)
		}
		x, y := hand(cx, cy, (float64(h%12)+float64(m)/60)/12, rad/2)
		g.Line(cx, cy, x, y, pixel.Ink)
		x, y = hand(cx, cy, (float64(m)+float64(s)/60)/60, rad-5)
		g.Line(cx, cy, x, y, pixel.Ink)
		x, y = hand(cx, cy, float64(s)/60, rad-4)
		g.Line(cx, cy, x, y, pixel.Accent)
		g.Dot(cx, cy, pixel.Accent)
	}, func() { now.Get() })
	return el
}
