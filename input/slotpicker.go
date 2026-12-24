package input

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// SlotPicker spins a looping reel; the centered option is chosen.
func SlotPicker[V ui.ListValue[Option]](text string, value *ui.Signal[string], options V) ui.Element {
	needs("SlotPicker", text, "value signal", value)
	k, all := pixel.K(), listed("SlotPicker", text, options)
	at := ui.NewMemo(func() int {
		i := place(all.Get(), value.Get())
		if i < 0 {
			panic(fmt.Sprintf("input: SlotPicker value %q outside %d options", value.Get(), len(all.Get())))
		}
		return i
	})
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleSlider).Label(text))
	el.Description(func() string { return all.Get()[at.Get()].Label })
	el.Style(style.Width(func() float32 { return k.D(widest(all.Get()) + 28) }), style.Height(k.D(3*pixel.LineHeight+4)))
	spin := func(d int) {
		list := all.Peek()
		n := len(list)
		to := list[((at.Peek()+d)%n+n)%n]
		if to.ID == value.Peek() {
			return
		}
		value.Set(to.ID)
		slog.Debug("8bit: slot picker", "label", text, "value", to.Label)
		el.SetChanged()
	}
	// A drag's and the wheel's leftover DIPs.
	var drag, wheel, last float32
	held, high := false, k.D(pixel.LineHeight)
	el.OnScroll(func(ev ui.ScrollEvent) bool {
		wheel += ev.DY
		spin(turn(&wheel, high))
		return true
	})
	el.OnKey(func(ev ui.KeyEvent) bool {
		switch {
		case ev.Mods != 0:
			return false
		case ev.Key == ui.KeyDown:
			spin(1)
		case ev.Key == ui.KeyUp:
			spin(-1)
		default:
			return false
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0:
			held, last = true, ev.Y
		case ev.Kind == ui.PointerMove && held:
			drag, last = drag+ev.Y-last, ev.Y
			spin(-turn(&drag, high))
		case ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel:
			held, drag = false, 0
		}
		el.Repaint()
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, list := g.State(el), all.Peek()
		if st.Disabled || k.Inert().Peek() {
			wheel = 0
		}
		n, off := len(list), int(drag/k.Dot())
		g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
		g.Clip(2, 2, g.W-4, g.H-4, func() {
			for i := -2; i <= 2; i++ {
				ink := pixel.Faint
				if i == 0 {
					ink = pixel.Ink
				}
				opt := list[((at.Peek()+i)%n+n)%n].Label
				g.Text((g.W-pixel.Measure(opt))/2, 2+pixel.LineHeight*(1+i)+off, opt, ink, 1)
			}
		})
		g.Veil(2, 2, g.W-4, 6, pixel.Shade, 4)
		g.Veil(2, g.H-8, g.W-4, 6, pixel.Shade, 4)
		mid := 2 + pixel.LineHeight + (pixel.LineHeight-tinyRight.H)/2
		g.Sprite(3, mid, tinyRight, 0, pixel.Accent, 1)
		g.Sprite(g.W-6, mid, tinyLeft, 0, pixel.Accent, 1)
		g.Finish(st)
	}, func() {
		all.Get()
		at.Get()
	})
	return el
}

// turn takes the whole rows out of left.
func turn(left *float32, row float32) int {
	n := int(*left / row)
	*left -= float32(n) * row
	return n
}
