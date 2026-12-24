package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DissolveOptions struct {
	// Slot replaces the dots; zero means the darkest slot.
	Slot pixel.Slot
}

// Dissolve switches content's dots to a slot in shuffled order.
func Dissolve[V ui.BoolValue](covered V, o DissolveOptions, content func()) ui.Element {
	on := flag("Dissolve", "covered", covered)
	checkContent("Dissolve", content)
	checkSlot("Dissolve", "", o.Slot)
	k, e := pixel.K(), ui.Column()
	m := pixel.Toward(e, on.Get, 12, 8)
	return cover(k, e, func(g pixel.Canvas) {
		dissolve(g, slotOr(o.Slot, dark(k.Palette().Peek())), g.Slide(m))
	}, content)
}

// dissolve covers dots whose fixed rank, 0–7, is below step.
func dissolve(g pixel.Canvas, s pixel.Slot, step int) {
	on := func(x, y int) bool { return rnd(x+y<<16, 150)%8 < step }
	for y := range g.H {
		for x := 0; x < g.W; x++ {
			if !on(x, y) {
				continue
			}
			end := x + 1
			for end < g.W && on(end, y) {
				end++
			}
			g.HLine(x, y, end-x, s)
			x = end
		}
	}
}
