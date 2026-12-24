package text

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type MarqueeOptions struct {
	// Width is the window in dots; zero means 120.
	Width int
	Slot  pixel.Slot
}

// scroll is the dots a marquee ran; last −1 rests.
type scroll struct{ offset, last int }

// to runs on to step; a clock stepping back holds.
func (m *scroll) to(step int) {
	if m.last >= 0 {
		m.offset += max(0, step-m.last)
	}
	m.last = step
}

// Marquee scrolls s a dot a step; hover pauses it.
func Marquee[S ui.StringValue](s S, o MarqueeOptions) ui.Element {
	k, read := pixel.K(), words("Marquee", s, o.Slot)
	w := pixel.Or("Marquee Width", o.Width, 120)
	c, ran := ui.Current(), scroll{last: -1}
	var el ui.Element
	el = block(k, read, func(string) int { return w }, pixel.LineHeight, func(g pixel.Canvas, s string) {
		if g.Reduce() || g.State(el).Hover {
			ran.last = -1
		} else {
			ran.to(g.Step(15))
		}
		period := w + pixel.Measure(s)
		x := -(ran.offset % period)
		if g.Reduce() {
			x = 0
		}
		g.Clip(0, 0, w, pixel.LineHeight, func() {
			g.Text(x, 0, s, o.Slot, 1)
			g.Text(x+period, 0, s, o.Slot, 1)
		})
	})
	// Out of view nothing paints, yet the text runs on.
	run := func(still bool) {
		if ran.to(frame(c.Now(), 15)); still {
			ran.last = -1
		}
	}
	ui.Watch(func() bool {
		// The run begins once the text lands.
		read.Get()
		return k.Reduce().Get()
	}, func(still, _ bool) { run(still) })
	el.OnHover(func(in bool) {
		if !in {
			run(k.Reduce().Peek())
		}
	})
	return el
}
