package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SwatchOptions struct {
	// Columns is zero for 4.
	Columns int
}

// Swatch shows the active palette's sixteen slots with names.
func Swatch(o SwatchOptions) ui.Element {
	k, cols := pixel.K(), pixel.Or("Swatch Columns", o.Columns, 4)
	cell := 14 + pixel.Measure("AccentLit")
	el := ui.Row().Role(ui.RoleList).Label(func() string { return k.Palette().Get().Name })
	el.Style(s.Wrap(true), s.Width(k.D(cols*(cell+4))), s.Gap(k.D(4)))
	return el.Children(func() {
		for slot := range pixel.Slot(pixel.Slots) {
			el := ui.Box().Role(ui.RoleListItem).Label(slot.String())
			el.Style(s.Width(k.D(cell)), s.Height(k.D(pixel.LineHeight)))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				g.Frame(0, 2, 12, 12, pixel.Flat, slot)
				g.Text(14, 0, slot.String(), pixel.Ink, 1)
			}, nil)
		}
	})
}
