package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type KeyValueOptions struct {
	// Slot inks the value; zero means Ink.
	Slot pixel.Slot
}

// KeyValue joins key and value with a dotted leader.
func KeyValue[K, V ui.StringValue](key K, value V, o KeyValueOptions) ui.Element {
	left := words("KeyValue", "key", key)
	name := who("KeyValue", left.Peek())
	right, ink := words(name, "value", value), slotOr(name, o.Slot, pixel.Ink)
	k := pixel.K()
	el := ui.Box().Role(ui.RoleText).Label(func() string { return left.Get() + " " + right.Get() })
	el.Style(s.Width(s.Fill), s.Height(k.D(pixel.LineHeight)), s.MinWidth(func() float32 {
		return k.D(pixel.Measure(left.Get()) + pixel.Measure(right.Get()) + 8)
	}))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		key, value := left.Peek(), right.Peek()
		kw, vw := pixel.Measure(key), pixel.Measure(value)
		g.Text(0, 0, key, pixel.Faint, 1)
		g.Checker(kw+3, pixel.LineHeight-5, g.W-kw-vw-6, 1, pixel.Faint)
		g.Text(g.W-vw, 0, value, ink, 1)
	}, func() {
		left.Get()
		right.Get()
	})
	return el
}
