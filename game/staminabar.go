package game

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type StaminaBarOptions struct {
	// Segments are the bar's blocks; zero means 10.
	Segments int
}

// StaminaBar blocks stamina out; the part-full block dithers.
func StaminaBar[V ui.FloatValue](text string, value V, o StaminaBarOptions) ui.Element {
	k := pixel.K()
	read := gauge("StaminaBar", text, value)
	n := pixel.Or("StaminaBar Segments", o.Segments, 10)
	top := headH(text)
	w := max(n*6, tagW(text))
	el := ui.Box().Role(ui.RoleMeter).Label(text).Description(func() string { return strconv.Itoa(int(read.Get()*100)) + "%" })
	sized(k, el, func() int { return w }, func() int { return top + 6 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		tag(g, 0, 0, text, pixel.Ink)
		full := read.Peek() * float64(n)
		for i := range n {
			x := i * 6
			switch part := full - float64(i); {
			case part >= 1:
				g.Rect(x, top, 5, 6, pixel.Good)
			case part > 0:
				g.Rect(x, top, 5, 6, pixel.Well)
				g.Veil(x, top, 5, 6, pixel.Good, max(1, int(part*16)))
			default:
				g.Checker(x, top, 5, 6, pixel.Shade)
			}
		}
	}, func() { read.Get() })
	return el
}
