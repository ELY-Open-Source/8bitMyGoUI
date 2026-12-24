package media

import (
	"fmt"
	"log/slog"
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ImageCompareOptions struct {
	// Scale is dots per picture dot, 1–4; zero means 2.
	Scale int
}

// ImageCompare shows before left of split, after right.
func ImageCompare(text string, before, after *pixel.Sprite, split *ui.Signal[float64], o ImageCompareOptions) ui.Element {
	need("ImageCompare", text, "before", before)
	need("ImageCompare", text, "after", after)
	need("ImageCompare", text, "split", split)
	k := pixel.K()
	sameSize("ImageCompare", []*pixel.Sprite{before, after})
	check(func() {
		if v := split.Get(); !(v >= 0 && v <= 1) {
			panic(fmt.Sprintf("media: ImageCompare split %v outside 0–1", v))
		}
	})
	s := scale("ImageCompare", o.Scale, 2)
	w, h := before.W*s, before.H*s
	el := input.SlideBase(text, split, input.RailOptions{}).Style(size(k, w, h))
	el.OnChange(func() { slog.Debug("8bit: image compare", "label", text, "split", split.Peek()) })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		x := int(math.Round(split.Peek() * float64(w)))
		g.Sprite(0, 0, before, 0, pixel.Ink, s)
		g.Clip(x, 0, w-x, h, func() { g.Sprite(0, 0, after, 0, pixel.Ink, s) })
		g.VLine(min(x, w-1), 0, h, pixel.Edge)
		// The grip stays whole at either edge.
		gx := max(0, min(w-7, x-3))
		g.Frame(gx, h/2-5, 7, 11, pixel.Raised, pixel.Face)
		for _, d := range []int{-2, 0, 2} {
			g.HLine(gx+2, h/2+d, 3, pixel.Shade)
		}
		g.Finish(g.State(el))
	}, func() { split.Get() })
	return el
}
