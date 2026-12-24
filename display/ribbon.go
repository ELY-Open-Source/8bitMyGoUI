package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type RibbonOptions struct {
	// Slot is the band; zero means Accent.
	Slot pixel.Slot
}

const tail = 12

// Ribbon is a title banner with notched, folded tails.
func Ribbon[T ui.StringValue](title T, o RibbonOptions) ui.Element {
	text := words("Ribbon", "title", title)
	k, band := pixel.K(), slotOr(who("Ribbon", text.Peek()), o.Slot, pixel.Accent)
	const h = pixel.LineHeight + 4
	width := func(title string) int { return pixel.Measure(title) + 2*tail + 8 }
	el := ui.Box().Role(ui.RoleText).Label(text)
	el.Style(s.Width(func() float32 { return k.D(width(text.Get())) }), s.Height(k.D(h+4)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		title := text.Peek()
		w := width(title)
		for j := range h {
			cut := h/2 - abs(j-h/2)
			for _, x0 := range []int{cut, w - tail} {
				n := tail - cut
				g.HLine(x0, 4+j, n, band)
				g.Veil(x0, 4+j, n, 1, pixel.Shade, 8)
				if j == 0 || j == h-1 {
					g.HLine(x0, 4+j, n, pixel.Edge)
				}
			}
		}
		g.Rect(tail-3, h+1, 3, 3, pixel.Edge)
		g.Rect(w-tail, h+1, 3, 3, pixel.Edge)
		g.Frame(tail-3, 0, w-2*tail+6, h, pixel.Flat, band)
		g.HLine(tail-2, 1, w-2*tail+4, pixel.AccentLit)
		g.Text((w-pixel.Measure(title))/2, 2, title, pixel.AccentInk, 1)
	}, func() { text.Get() })
	return el
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
