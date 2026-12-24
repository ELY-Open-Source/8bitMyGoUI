package input

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SelectOptions struct {
	// Width is in dots; zero fits the longest option.
	Width int
}

// Select picks one option from a popup list.
func Select[V ui.ListValue[Option]](text string, value *ui.Signal[string], options V, o SelectOptions) ui.Element {
	needs("Select", text, "value signal", value)
	k, in, all, open := pixel.K(), pixel.Keep(), listed("Select", text, options), ui.NewSignal(false)
	fixed := pixel.Or("Select Width", o.Width, 0)
	shown := ui.NewMemo(func() string { return labelOf(all.Get(), value.Get()) })
	sel := ui.SelectBaseOpen(value, open)
	el := pixel.Shell(sel.Trigger.Label(text).Value(shown))
	el.Style(style.Width(func() float32 {
		if fixed > 0 {
			return k.D(fixed)
		}
		return k.D(widest(all.Get()) + 22)
	}), style.Height(k.D(pixel.LineHeight+4)))
	el.OnChange(func() { slog.Debug("8bit: select", "label", text, "value", value.Peek()) })
	shut := shutter(el, open)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st := g.State(el)
		off := st.Disabled || k.Inert().Peek()
		shut(off)
		ink, dy := face(g, Normal, st, open.Peek() && !off)
		g.Text(6, 2+dy, shown.Peek(), ink, 1)
		g.Sprite(g.W-10, (g.H-tinyDown.H)/2+dy, tinyDown, 0, ink, 1)
		g.Finish(st)
	}, func() {
		open.Get()
		shown.Get()
	})
	sel.Popup(func(panel ui.Element) {
		in(func() {
			menu(panel, func() {
				each(all, func(id string, label *ui.Memo[string]) {
					item := sel.Item(id).Label(label)
					row(item, label, item.Focused, func() bool { return value.Get() == id })
				})
			})
		})
		// Unset, MyGo leaves 4 DIPs, off the dots.
	}, ui.Placement{})
	return el
}

// shutter closes open as el paints off, parking its focus.
func shutter(el ui.Element, open *ui.Signal[bool]) func(off bool) {
	c, held := ui.Current(), false
	return func(off bool) {
		switch {
		case off && open.Peek():
			c.Post(func() {
				if open.Peek() {
					held = c.FocusInOverlay()
					open.Set(false)
				}
			})
		case !off && held:
			held = false
			c.Post(func() {
				// Focus comes back unless something else took it.
				if !c.Root().FocusWithin() && !c.FocusInOverlay() {
					el.Focus()
				}
			})
		}
	}
}

// menu frames a popup panel as a game window.
func menu(panel ui.Element, fn func()) {
	k := pixel.K()
	panel.Style(style.Padding(k.D(3)))
	pixel.Paint(k, panel, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Face) }, nil)
	panel.Children(func() { ui.Column().Style(style.Align(style.Stretch)).Children(fn) })
}

// row draws an option; a hand marks the lit one.
func row(item ui.Element, text *ui.Memo[string], lit, chosen func() bool) {
	k, bright, on := pixel.K(), ui.NewMemo(lit), ui.NewMemo(chosen)
	item.Style(style.Height(k.D(pixel.LineHeight)), style.MinWidth(func() float32 { return k.D(pixel.Measure(text.Get()) + 16) }))
	pixel.Paint(k, item, func(g pixel.Canvas) {
		ink := pixel.Ink
		if on.Peek() {
			ink = pixel.Accent
		}
		if bright.Peek() {
			g.Rect(0, 0, g.W, g.H, pixel.Lit)
			g.Sprite(1, (g.H-pixel.Hand.H)/2, pixel.Hand, 0, pixel.Edge, 1)
		}
		g.Text(13, 0, text.Peek(), ink, 1)
	}, func() {
		text.Get()
		bright.Get()
		on.Get()
	})
}
