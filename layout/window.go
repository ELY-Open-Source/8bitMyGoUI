package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

const tabH = pixel.LineHeight + 2

type WindowOptions struct {
	// Title follows and shows in a tab above the body.
	Title func() string
	// Padding is inside the bevel; zero means 6.
	Padding int
}

// Window is a beveled window with an optional title tab.
func Window(o WindowOptions, children func()) ui.Element {
	k, title := pixel.K(), pixel.Flag(o.Title)
	given("Window", title.Peek(), "children", children)
	pad := 3 + pixel.Or("Window Padding", o.Padding, 6)
	// tab is what the title adds above the frame.
	tab := func(title string) int {
		if title == "" {
			return 0
		}
		return tabH - 1
	}
	el := ui.Column()
	if o.Title != nil {
		el.Role(ui.RoleGroup).Label(title)
	}
	el.Style(s.Padding(func() s.Edges { return s.Pad(k.D(tab(title.Get())+pad), k.D(pad), k.D(pad), k.D(pad)) }))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		title := title.Peek()
		top := tab(title)
		if g.W < 12 || g.H < top+6 {
			return
		}
		g.Frame(0, top, g.W, g.H-top, pixel.Window, pixel.Face)
		if title == "" {
			return
		}
		w := min(pixel.Measure(title)+12, g.W-8)
		g.Frame(4, 0, w, tabH, pixel.Raised, pixel.Face)
		g.Rect(5, tabH-2, w-2, 4, pixel.Face)
		g.Clip(4, 0, w-2, tabH, func() { g.Text(10, 1, title, pixel.Ink, 1) })
	}, func() { title.Get() })
	return el.Children(children)
}
