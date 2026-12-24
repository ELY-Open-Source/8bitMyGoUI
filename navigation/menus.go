package navigation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type MenuItem struct {
	ID    string
	Label string
	// Icon and Keys, a shortcut's name, sit beside the label.
	Icon     *pixel.Sprite
	Keys     string
	Disabled bool
	// Separator is a rule, not an item.
	Separator bool
}

func menuID(it MenuItem) string { return it.ID }

// popup makes m's menu of items; in enters the settings.
func popup(k pixel.Kit, in func(func()), m *ui.MenuParts, open *ui.Signal[bool], all func() []MenuItem,
	choose func(MenuItem), keys func(ui.KeyEvent) bool) {
	m.Popup(func(panel ui.Element) {
		in(func() {
			if keys != nil {
				panel.OnKey(keys)
			}
			// Clicks on a rule or the edge close it too.
			panel.OnClick(func() { open.Set(false) })
			panel.Style(style.Padding(k.D(3)))
			pixel.Paint(k, panel, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Face) }, nil)
			first := true
			panel.Children(func() {
				ui.Column().Style(style.Align(style.Stretch)).Children(func() {
					each(all, menuID, func(id string, it *ui.Memo[MenuItem]) {
						if it.Peek().Separator {
							rule := ui.Box().Style(style.Height(k.D(5)))
							pixel.Paint(k, rule, func(g pixel.Canvas) { g.HLine(2, 2, g.W-4, pixel.Shade) }, nil)
							return
						}
						el := item(k, m, it)
						el.OnClick(func() { choose(it.Peek()) })
						// The first item that can be chosen starts lit.
						if first && !it.Peek().Disabled {
							first = false
							el.AutoFocus()
						}
					})
				})
			})
		})
	}, ui.Placement{})
}

// item is one drawn menu item; focus lights it.
func item(k pixel.Kit, m *ui.MenuParts, it *ui.Memo[MenuItem]) ui.Element {
	el := m.Item().Label(ui.NewMemo(func() string { return it.Get().Label }))
	el.Disabled(ui.NewMemo(func() bool { return it.Get().Disabled }))
	el.Style(style.Height(k.D(pixel.LineHeight)), style.MinWidth(func() float32 { return k.D(menuWidth(it.Get())) }))
	pixel.Shell(el)
	ui.Effect(func() {
		why := ""
		if it.Get().Disabled {
			why = k.Msg("disabled")
		}
		el.Description(why)
	})
	pixel.Paint(k, el, func(g pixel.Canvas) { menuRow(g, it.Peek(), el.Focused()) }, func() {
		it.Get()
		el.Focused()
	})
	return el
}

// shutter closes open as el paints off, parking its focus.
func shutter(k pixel.Kit, el ui.Element, open *ui.Signal[bool]) func(off bool) {
	c, held := ui.Current(), false
	ui.Effect(func() {
		k.Inert().Get()
		open.Get()
		el.FocusVisible()
		el.Repaint()
	})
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

// shutOver shuts from DrawOver, leaving el's own Draw.
func shutOver(k pixel.Kit, el ui.Element, open *ui.Signal[bool], mark bool) {
	shut := shutter(k, el, open)
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		st := g.State(el)
		shut(st.Disabled || k.Inert().Peek())
		if mark && st.Focus {
			g.FocusMark(0, 0, g.W, g.H)
		}
	})
}

// menuWidth is a row's room for icon, label and keys.
func menuWidth(it MenuItem) int {
	w := 26 + pixel.Measure(it.Label)
	if it.Keys != "" {
		w += 12 + keysWidth(it.Keys)
	}
	return w
}

// keysWidth measures keys in micro when the font has them.
func keysWidth(s string) int {
	if pixel.MicroOK(s) {
		return pixel.MicroWidth(s)
	}
	return pixel.Measure(s)
}

// menuRow draws an item; a hand marks the lit one.
func menuRow(g pixel.Canvas, it MenuItem, lit bool) {
	ink := pixel.Ink
	if it.Disabled {
		ink = pixel.Faint
	}
	if lit {
		g.Rect(0, 0, g.W, g.H, pixel.Lit)
		g.Sprite(0, (g.H-pixel.Hand.H)/2, pixel.Hand, 0, pixel.Edge, 1)
	}
	if it.Icon != nil {
		g.Sprite(12, (g.H-it.Icon.H)/2, it.Icon, 0, ink, 1)
	}
	g.Text(26, 0, it.Label, ink, 1)
	switch {
	case it.Keys == "":
	case pixel.MicroOK(it.Keys):
		g.Micro(g.W-pixel.MicroWidth(it.Keys)-2, 6, it.Keys, pixel.Faint, 1)
	default:
		g.Text(g.W-pixel.Measure(it.Keys)-2, 0, it.Keys, pixel.Faint, 1)
	}
}
