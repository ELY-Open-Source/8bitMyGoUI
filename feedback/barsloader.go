package feedback

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BarsLoaderOptions struct{}

// heights rise and fall; each bar runs a step behind.
var heights = [8]int{3, 6, 9, 12, 9, 6, 3, 3}

// BarsLoader raises and drops five bars.
func BarsLoader(text string, o BarsLoaderOptions) ui.Element {
	k := pixel.K()
	el := ui.Box().Role(ui.RoleProgress).Label(text).Style(size(k, 23, 12))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		f := g.Busy(10)
		for i := range 5 {
			h := heights[(f+8-i)%8]
			g.Rect(i*5, 12-h, 3, h, pixel.Accent)
		}
	}, nil)
	return el
}
