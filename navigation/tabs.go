// Package navigation moves the player between screens and places.
package navigation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Tabs are folder tabs; the chosen one joins its panel.
func Tabs[V ui.ListValue[input.Option]](text string, labels V, selected *ui.Signal[string], panel func()) ui.Element {
	return tabs("Tabs", text, labels, selected, false, panel)
}

// tabs lays tabs beside a panel; side means left.
func tabs[V ui.ListValue[input.Option]](name, text string, labels V, selected *ui.Signal[string], side bool, panel func()) ui.Element {
	needs(name, text, selected != nil, "non-nil selected signal")
	needs(name, text, panel != nil, "non-nil panel")
	k, all := pixel.K(), listed(name, text, labels, optionID)
	th := pixel.LineHeight + 6
	tw := ui.NewMemo(func() int {
		w := 0
		for _, l := range all.Get() {
			w = max(w, pixel.Measure(l.Label)+12)
		}
		return w
	})
	// span is the chosen tab's place and extent.
	span := func() (at, size int) {
		for _, l := range all.Get() {
			size = th
			if !side {
				size = pixel.Measure(l.Label) + 12
			}
			if l.ID == selected.Get() {
				return at, size
			}
			at += size
		}
		return 0, 0
	}
	outer := ui.Column()
	if side {
		outer = ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch))
	}
	outer.Children(func() {
		strip := ui.RadioGroup(func() {
			each(all.Get, optionID, func(id string, it *ui.Memo[option]) {
				title := ui.NewMemo(func() string { return it.Get().Label })
				el := choice("tabs", text, id, selected, &outer, title.Get).Role(ui.RoleTab)
				on := ui.NewMemo(func() bool { return selected.Get() == id })
				el.Style(style.Height(k.D(th)), style.Width(func() float32 {
					if side {
						return k.D(tw.Get())
					}
					return k.D(pixel.Measure(title.Get()) + 12)
				}))
				pixel.Paint(k, el, func(g pixel.Canvas) { folder(g, title.Peek(), on.Peek(), side, g.State(el)) }, func() {
					title.Get()
					on.Get()
				})
			})
		}).Role(ui.RoleTabList).Label(text)
		if side {
			strip.Style(style.Gap(0), style.Width(func() float32 { return k.D(tw.Get()) }))
		} else {
			strip.Style(style.Direction(style.Horizontal), style.Gap(0), style.Align(style.Center))
		}
		body := ui.Column().Style(style.Padding(k.D(8)), style.Gap(k.D(4)))
		if side {
			body.Style(style.Grow(1))
		}
		pixel.Paint(k, body, func(g pixel.Canvas) {
			if g.W < 3 || g.H < 3 {
				return
			}
			g.Frame(0, 0, g.W, g.H, pixel.Raised, pixel.Face)
			// The chosen tab opens into the panel.
			switch at, size := span(); {
			case size == 0:
			case side:
				g.Rect(0, at+1, 2, size-2, pixel.Face)
			default:
				g.Rect(at+1, 0, size-2, 2, pixel.Face)
			}
		}, func() {
			all.Get()
			selected.Get()
		})
		body.Children(panel)
	})
	return outer
}

// folder draws a tab: the chosen one stands taller, open-ended.
func folder(g pixel.Canvas, l string, on, side bool, st pixel.State) {
	fill, ink, in := pixel.Shade, pixel.Faint, 2
	if on {
		fill, ink, in = pixel.Face, pixel.Ink, 0
	} else if st.Hover {
		fill = pixel.Lit
	}
	if side {
		g.VLine(in, 1, g.H-2, pixel.Edge)
		g.HLine(in+1, 0, g.W-in-1, pixel.Edge)
		g.HLine(in+1, g.H-1, g.W-in-1, pixel.Edge)
		g.Rect(in+1, 1, g.W-in-1, g.H-2, fill)
		g.Text(in+6, 3, l, ink, 1)
		if !on {
			g.VLine(g.W-1, 0, g.H, pixel.Edge)
		}
	} else {
		g.HLine(1, in, g.W-2, pixel.Edge)
		g.VLine(0, in+1, g.H-in-1, pixel.Edge)
		g.VLine(g.W-1, in+1, g.H-in-1, pixel.Edge)
		g.Rect(1, in+1, g.W-2, g.H-in-1, fill)
		g.Text(6, in+3, l, ink, 1)
		if !on {
			g.HLine(0, g.H-1, g.W, pixel.Edge)
		}
	}
	g.Finish(st)
}
