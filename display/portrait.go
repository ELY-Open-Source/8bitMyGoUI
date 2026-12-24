package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PortraitOptions struct {
	// Size is the picture's side in dots; zero means 48.
	Size int
}

// Portrait frames a character's picture over a nameplate.
func Portrait[N ui.StringValue](name N, o PortraitOptions, picture func()) ui.Element {
	k, plate, size := pixel.K(), words("Portrait", "name", name), pixel.Or("Portrait Size", o.Size, 48)
	el := ui.Column().Role(ui.RoleGroup).Label(plate).Style(s.Width(k.D(size + 6)))
	return el.Children(func() {
		frame := ui.Box().Style(s.Size(k.D(size+6)), s.Padding(k.D(3)))
		pixel.Paint(k, frame, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Double, pixel.Well) }, nil)
		frame.Children(func() {
			in := ui.Box().Style(s.Size(k.D(size)), s.Overflow(s.Clip))
			if picture != nil {
				in.Children(picture)
			}
		})
		under := ui.Box().Style(s.Width(k.D(size+6)), s.Height(k.D(pixel.LineHeight+2)))
		pixel.Paint(k, under, func(g pixel.Canvas) {
			name := plate.Peek()
			g.Frame(0, 0, g.W, g.H, pixel.Notched, pixel.Face)
			g.Clip(1, 0, g.W-2, g.H, func() { g.Text((g.W-pixel.Measure(name))/2, 1, name, pixel.Ink, 1) })
		}, func() { plate.Get() })
	})
}
