package input

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ToggleOptions struct {
	// Size is read once.
	Size Size
	// Icon follows; nil shows none.
	Icon func() *pixel.Sprite
	// Label names it for assistive technology; zero uses text.
	Label string
}

// Toggle is a button that stays sunken while on.
func Toggle[L ui.StringValue](text L, on *ui.Signal[bool], o ToggleOptions) ui.Element {
	read := words("Toggle", text)
	name := ui.NewMemo(func() string { return label(o.Label, read.Get()) })
	needs("Toggle", name.Peek(), "on signal", on)
	k, icon := pixel.K(), pixel.Flag(o.Icon)
	h, pad, top, sc := o.Size.metrics()
	lead := ui.NewMemo(func() int {
		art := icon.Get()
		switch {
		case art == nil:
			return 0
		case read.Get() != "":
			return art.W + 3
		}
		return art.W
	})
	el := pixel.Shell(ui.ToggleBase(on).Label(name))
	el.Style(style.Width(func() float32 { return k.D(pixel.Measure(read.Get())*sc + lead.Get() + 2*pad) }), style.Height(k.D(h)))
	el.OnChange(func() { slog.Debug("8bit: toggle", "label", name.Peek(), "on", on.Peek()) })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st := g.State(el)
		ink, dy := face(g, Normal, st, on.Peek())
		if art := icon.Peek(); art != nil {
			g.Sprite(pad, (h-art.H)/2+dy, art, 0, ink, 1)
		}
		g.Text(pad+lead.Peek(), top+dy, read.Peek(), ink, sc)
		g.Finish(st)
	}, func() {
		on.Get()
		icon.Get()
		lead.Get()
		read.Get()
	})
	return el
}
