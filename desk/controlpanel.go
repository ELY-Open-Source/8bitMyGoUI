package desk

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Applet is a setting in the control panel.
type Applet struct {
	ID, Name string
	Icon     *pixel.Sprite
}

const appletW, appletH = 66, 46

// ControlPanel is a settings grid; Enter or a click opens.
func ControlPanel[V ui.ListValue[Applet]](text string, applets V, onOpen func(id string)) ui.Element {
	k := pixel.K()
	need(onOpen != nil, "ControlPanel", text, "non-nil onOpen")
	all := listed("ControlPanel", text, applets, func(a Applet) string { return a.ID }, func(list []Applet) {
		if len(list) == 0 {
			panic("desk: ControlPanel has no applets")
		}
		for i, a := range list {
			sprite("ControlPanel", a.Icon)
			if a.Name == "" {
				panic(fmt.Sprintf("desk: ControlPanel applet %d has no name", i))
			}
		}
	})
	cur := ui.NewSignal(0)
	ui.Watch(func() int { return len(all.Get()) }, func(n, _ int) { cur.Set(min(cur.Peek(), n-1)) })
	cells := func() pixel.Cells {
		n := len(all.Get())
		return pixel.Cells{Cols: max(1, min(n, 4)), N: n, W: appletW, H: appletH}
	}
	return ui.Box().Children(func() {
		el := pixel.Pad(text, cells, cur, func(i int) {
			a := all.Peek()[i]
			slog.Debug("8bit: control panel opened", "label", text, "applet", a.Name)
			onOpen(a.ID)
		})
		el.Description(ui.NewMemo(func() string {
			list := all.Get()
			return list[max(0, min(cur.Get(), len(list)-1))].Name
		}))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			st := g.State(el)
			list := all.Peek()
			cols := min(len(list), 4)
			for i, a := range list {
				x, y := i%cols*appletW, i/cols*appletH
				if i == cur.Peek() && st.Focus {
					g.Cursor(x, y, appletW, appletH)
				}
				tile(g, x, y, appletW, a.Icon, pixel.Wrap(a.Name, appletW-4, 1), false)
			}
			g.Finish(st)
		}, func() {
			cur.Get()
			all.Get()
		})
	})
}
