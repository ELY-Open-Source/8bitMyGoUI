package fx

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SunMoonOptions struct {
	// Width and Height are dots; zeros mean 160 by 96.
	Width, Height int
	// Label follows; nil leaves the picture out for screen readers.
	Label func() string
}

// SunMoon arcs the sun by day, the moon by night.
func SunMoon(hour func() int, o SunMoonOptions) ui.Element {
	if hour == nil {
		panic(fmt.Sprintf("fx: %s requires non-nil hour", who("SunMoon", pixel.Flag(o.Label).Peek())))
	}
	at := ui.NewMemo(func() int {
		h := hour()
		checkHour("SunMoon", h)
		return h
	})
	k := pixel.K()
	w, h := size("SunMoon", o.Width, o.Height, 160, 96)
	return paint(k, box(k, o.Label, w, h), func() { at.Get() }, func(g pixel.Canvas) {
		sunMoon(g, k.Palette().Peek(), at.Peek(), g.Step(4))
	})
}

// arc centers the body: low at the ends, high midway.
func arc(w, h, hour int) (int, int) {
	t := wrap(hour-6, 12)
	horizon, top := h*3/4, 10
	x := 10 + (w-20)*(2*t+1)/24
	return x, horizon - (horizon-top)*(2*t+1)*(23-2*t)/143
}

// sunMoon draws a sun with turning rays, or cratered moon.
func sunMoon(g pixel.Canvas, pal *pixel.Palette, hour, step int) {
	x, y := arc(g.W, g.H, hour)
	if hour < 6 || hour >= 18 {
		g.Disc(x, y, 5, light(pal))
		g.Dot(x-2, y-1, pixel.Faint)
		g.Rect(x+1, y+1, 2, 1, pixel.Faint)
		g.Dot(x+2, y-3, pixel.Faint)
		return
	}
	// Rays turn an eighth each step: straight, then slanted.
	for i := range 4 {
		dx, dy := [4]int{1, 0, -1, 0}[i], [4]int{0, 1, 0, -1}[i]
		if step%2 == 1 {
			dx, dy = [4]int{1, 1, -1, -1}[i], [4]int{1, -1, 1, -1}[i]
		}
		g.Line(x+7*dx, y+7*dy, x+8*dx, y+8*dy, pixel.Warn)
	}
	g.Disc(x, y, 5, pixel.Warn)
	g.Rect(x-2, y-2, 2, 2, light(pal))
}
