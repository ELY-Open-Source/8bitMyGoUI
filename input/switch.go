package input

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SwitchOptions struct {
	// Label names it for assistive technology; zero uses text.
	Label string
}

// Switch is a lever on an OFF/ON plate.
func Switch[L ui.StringValue](text L, on *ui.Signal[bool], o SwitchOptions) ui.Element {
	read := words("Switch", text)
	name := ui.NewMemo(func() string { return label(o.Label, read.Get()) })
	needs("Switch", name.Peek(), "on signal", on)
	k := pixel.K()
	el := pixel.Shell(ui.SwitchBase(on).Label(name)).Style(line(k, 32, read))
	el.OnChange(func() { slog.Debug("8bit: switch", "label", read.Peek(), "on", on.Peek()) })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st := g.State(el)
		g.Frame(0, 1, 27, 14, pixel.Raised, pixel.Shade)
		g.Micro(3, 2, "OFF", pixel.Faint, 1)
		g.Micro(17, 2, "ON", pixel.Faint, 1)
		x, lx, lit := 6, 3, "OFF"
		if on.Peek() {
			x, lx, lit = 19, 17, "ON"
		}
		g.Micro(lx, 2, lit, pixel.Ink, 1)
		g.Rect(x, 8, 3, 5, pixel.Edge)
		g.Rect(x-1, 8, 5, 3, pixel.Edge)
		g.Rect(x, 9, 3, 1, pixel.Lit)
		ink := pixel.Ink
		if st.Disabled {
			ink = pixel.Faint
		}
		g.Text(32, 0, read.Peek(), ink, 1)
		g.Finish(st)
	}, func() {
		on.Get()
		read.Get()
	})
	return el
}
