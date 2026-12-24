package feedback

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PulseOptions struct {
	// Slot colors the ring; zero means Accent.
	Slot pixel.Slot
}

// Pulse rings its child with a ring growing in steps.
func Pulse(o PulseOptions, content func()) ui.Element {
	need("Pulse", "content", content)
	within("Pulse", "Slot", int(o.Slot), int(pixel.Slots)-1)
	k := pixel.K()
	slot := o.Slot
	if slot == 0 {
		slot = pixel.Accent
	}
	el := ui.Box().Style(style.AlignSelf(style.Start), style.Padding(k.D(6)))
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		f := g.Step(6) % 6
		x, level := 5-f, 16-f*3
		w, h := g.W-2*x, g.H-2*x
		g.Veil(x, x, w, 1, slot, level)
		g.Veil(x, x+h-1, w, 1, slot, level)
		g.Veil(x, x, 1, h, slot, level)
		g.Veil(x+w-1, x, 1, h, slot, level)
	})
	k.Follow(el, nil)
	return el.Children(content)
}
