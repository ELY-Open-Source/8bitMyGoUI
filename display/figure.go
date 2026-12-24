package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FigureOptions struct {
	// Slot inks the caption; zero means Faint.
	Slot pixel.Slot
}

// Figure shows content over a centered caption.
func Figure[C ui.StringValue](caption C, o FigureOptions, content func()) ui.Element {
	text := words("Figure", "caption", caption)
	name := who("Figure", text.Peek())
	if content == nil {
		panic(missing(name, "content"))
	}
	ink := slotOr(name, o.Slot, pixel.Faint)
	el := ui.Column().Role(ui.RoleGroup).Label(text).Style(s.Gap(pixel.K().D(3)), s.Align(s.Center))
	return el.Children(func() {
		content()
		pixel.Text(text, pixel.TextOptions{Slot: ink})
	})
}
