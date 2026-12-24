package navigation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type NavItem struct {
	ID    string
	Icon  *pixel.Sprite
	Label string
}

func navID(it NavItem) string { return it.ID }

// NavRail is an icon rail, named on hover or focus.
func NavRail[V ui.ListValue[NavItem]](text string, items V, selected *ui.Signal[string]) ui.Element {
	needs("NavRail", text, selected != nil, "non-nil selected signal")
	k, all := pixel.K(), listed("NavRail", text, items, navID)
	var root ui.Element
	root = ui.RadioGroup(func() {
		each(all.Get, navID, func(id string, it *ui.Memo[NavItem]) {
			el := choice("nav rail", text, id, selected, &root, func() string { return it.Get().Label })
			on := ui.NewMemo(func() bool { return selected.Get() == id })
			el.Style(style.Width(k.D(22)), style.Height(k.D(22)))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				st, ink := g.State(el), pixel.Ink
				switch {
				case on.Peek():
					g.Frame(0, 0, g.W, g.H, pixel.Notched, pixel.Accent)
					ink = pixel.AccentInk
				case st.Hover:
					g.Frame(0, 0, g.W, g.H, pixel.Notched, pixel.Lit)
				}
				if art := it.Peek().Icon; art != nil {
					g.Sprite(5, 5, art, 0, ink, 1)
				}
				g.Finish(st)
			}, func() {
				on.Get()
				it.Get()
			})
			over := ui.NewSignal(false)
			el.OnHover(over.Set)
			named := ui.NewMemo(func() bool { return over.Get() || el.FocusVisible() })
			pixel.Show(named, func() { tip(k, el, it) })
		})
	})
	root.Label(text).Style(style.AlignSelf(style.Start), style.Gap(k.D(2)), style.Padding(k.D(3)))
	pixel.Paint(k, root, func(g pixel.Canvas) {
		g.Rect(0, 0, g.W, g.H, pixel.Face)
		g.VLine(g.W-1, 0, g.H, pixel.Edge)
	}, nil)
	return root
}

// tip names an item to its right, letting presses by.
func tip(k pixel.Kit, el ui.Element, it *ui.Memo[NavItem]) {
	pixel.Overlay(func() {
		at := el.Bounds()
		box := ui.Box().PassThrough(true).Style(style.Position(style.Absolute), style.Left(at.X+at.W+k.D(4)), style.Top(at.Y+(at.H-k.D(pixel.LineHeight+2))/2),
			style.Width(func() float32 { return k.D(pixel.Measure(it.Get().Label) + 8) }), style.Height(k.D(pixel.LineHeight+2)))
		pixel.Paint(k, box, func(g pixel.Canvas) {
			g.Frame(0, 0, g.W, g.H, pixel.Notched, pixel.Ink)
			g.Text(4, 1, it.Peek().Label, pixel.Back, 1)
		}, func() { it.Get() })
	})
}
