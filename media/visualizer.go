package media

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type VisualizerOptions struct {
	// Height is in dots; zero means 32.
	Height int
}

// Visualizer mirrors each level, 0 to 1, about the middle.
func Visualizer[V ui.ListValue[float64]](text string, levels V, o VisualizerOptions) ui.Element {
	need("Visualizer", text, "levels", levels)
	k, read := pixel.K(), reader[float64](levels)
	if len(ui.Untrack(read)) == 0 {
		panic("media: Visualizer has no levels")
	}
	check(func() {
		for _, l := range read() {
			if !(l >= 0 && l <= 1) {
				panic(fmt.Sprintf("media: Visualizer level %v outside 0–1", l))
			}
		}
	})
	h := pixel.Or("Visualizer Height", o.Height, 32)
	mid := h / 2
	el := art(text).Style(style.Height(k.D(h)), style.Width(func() float32 { return k.D(max(0, 4*len(read())-1)) }))
	el.Description(func() string {
		var parts []string
		for _, l := range read() {
			parts = append(parts, fmt.Sprintf("%.2f", l))
		}
		return strings.Join(parts, " ")
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i, l := range ui.Untrack(read) {
			n := int(math.Round(l * float64(mid)))
			if n == 0 {
				continue
			}
			// Magic at the root, Accent above, an AccentLit tip.
			x, deep := 4*i, n/2
			g.Rect(x, mid-deep, 3, 2*deep, pixel.Magic)
			g.Rect(x, mid-n+1, 3, n-1-deep, pixel.Accent)
			g.Rect(x, mid+deep, 3, n-1-deep, pixel.Accent)
			g.Rect(x, mid-n, 3, 1, pixel.AccentLit)
			g.Rect(x, mid+n-1, 3, 1, pixel.AccentLit)
		}
	}, func() { read() })
	return el
}
