package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FieldsetOptions struct{}

// Fieldset frames a group of fields under a legend.
func Fieldset(legend string, o FieldsetOptions, content func()) ui.Element {
	needs("Fieldset", legend, "content", content)
	k, lw := pixel.K(), pixel.Measure(legend)
	el := ui.Column().Role(ui.RoleGroup).Label(legend)
	el.Style(style.Padding(k.D(pixel.LineHeight), k.D(8), k.D(8), k.D(8)), style.Gap(k.D(6)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		top := pixel.LineHeight / 2
		g.Frame(0, top, g.W, g.H-top, pixel.Double, pixel.Face)
		g.Rect(6, top-1, lw+6, 4, pixel.Face)
		g.Text(9, 0, legend, pixel.Accent, 1)
	}, nil)
	return el.Children(content)
}
