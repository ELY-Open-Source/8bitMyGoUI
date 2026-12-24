package media

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Tuner sets mhz on the FM dial by tenths.
func Tuner(text string, mhz *ui.Signal[float64]) ui.Element {
	need("Tuner", text, "mhz", mhz)
	k := pixel.K()
	const lo, hi = 87.5, 108.0
	check(func() {
		if f := mhz.Get(); !(f >= lo && f <= hi) {
			panic(fmt.Sprintf("media: Tuner %v MHz outside FM", f))
		}
	})
	// The glass holds the scale; the scale is the slider.
	glass := ui.Box().Style(size(k, 176, 32), style.PaddingX(k.D(8)))
	pixel.Paint(k, glass, func(g pixel.Canvas) {
		g.Frame(0, 0, 176, 32, pixel.Sunken, pixel.Well)
		g.Dither(2, 2, 172, 28, pixel.Well, pixel.Warn, 3)
		g.HLine(8, 24, 162, pixel.Ink)
		g.Micro(150, 26, "MHZ", pixel.Faint, 1)
	}, nil)
	return glass.Children(func() {
		el := input.SlideBase(text, mhz, input.RailOptions{Min: lo, Max: hi, Step: 0.1}).Style(size(k, 160, 32))
		el.OnChange(func() {
			slog.Debug("8bit: tuner", "label", text, "mhz", mhz.Peek())
			glass.SetChanged()
		})
		pixel.Paint(k, el, func(g pixel.Canvas) {
			// The dot under the pointer is the frequency it sets.
			x := func(f float64) int { return int((f - lo) / (hi - lo) * 160) }
			for f := 88; f <= 108; f++ {
				h := 3
				if f%4 == 0 {
					h = 6
					s := fmt.Sprint(f)
					g.Micro(x(float64(f))-pixel.MicroWidth(s)/2, 4, s, pixel.Ink, 1)
				}
				g.VLine(x(float64(f)), 24-h, h, pixel.Ink)
			}
			g.Rect(x(mhz.Peek()), 3, 2, 26, pixel.Bad)
			g.Finish(g.State(el))
		}, func() { mhz.Get() })
	})
}
