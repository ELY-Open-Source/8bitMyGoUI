package display

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BadgeOptions struct {
	// Text replaces the count.
	Text string
	// Slot is the fill; zero means Bad.
	Slot pixel.Slot
}

// Badge shows n, capped at 99+, or text.
func Badge(n func() int, o BadgeOptions) ui.Element {
	name := who("Badge", o.Text)
	if n == nil {
		panic(missing(name, "n"))
	}
	k, fill := pixel.K(), slotOr(name, o.Slot, pixel.Bad)
	text := ui.NewMemo(func() string {
		switch n := n(); {
		case o.Text != "":
			return o.Text
		case n > 99:
			return "99+"
		default:
			return itoa(n)
		}
	})
	size := func(s string) (w, h int) {
		if !pixel.MicroOK(s) {
			return pixel.Measure(s) + 6, pixel.LineHeight + 1
		}
		return max(pixel.MicroWidth(s)+6, 9), 9
	}
	width := func() float32 { w, _ := size(text.Get()); return k.D(w) }
	height := func() float32 { _, h := size(text.Get()); return k.D(h) }
	return art(k, text, width, height, func(g pixel.Canvas) {
		s := text.Peek()
		w, h := size(s)
		g.Frame(0, 0, w, h, pixel.Notched, fill)
		if !pixel.MicroOK(s) {
			g.Text(3, 0, s, pixel.AccentInk, 1)
			return
		}
		g.Micro((w-pixel.MicroWidth(s))/2, 2, s, pixel.AccentInk, 1)
	}, nil)
}
