package feedback

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DotsLoaderOptions struct{}

// DotsLoader bounces three dots in turn.
func DotsLoader(text string, o DotsLoaderOptions) ui.Element {
	k := pixel.K()
	el := ui.Box().Role(ui.RoleProgress).Label(text).Style(size(k, 18, 8))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		up := g.Busy(6) % 4
		for i := range 3 {
			y, ink := 4, pixel.Faint
			if i == up {
				y, ink = 0, pixel.Accent
			}
			g.Rect(i*7, y, 4, 4, ink)
		}
	}, nil)
	return el
}
