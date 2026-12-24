package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type AspectBoxOptions struct {
	// W:H is the ratio; zero sides mean 1.
	W, H int
}

// AspectBox fills the width and keeps W:H in whole dots.
func AspectBox(o AspectBoxOptions, children func()) ui.Element {
	given("AspectBox", "", "children", children)
	k := pixel.K()
	rw, rh := pixel.Or("AspectBox W", o.W, 1), pixel.Or("AspectBox H", o.H, 1)
	el := ui.Box()
	w := wide(k, el)
	return el.Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Height(func() float32 { return k.D(w.Get() * rh / rw) })).Children(children)
}
