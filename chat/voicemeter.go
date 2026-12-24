package chat

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type VoiceMeterOptions struct {
	// Bars is how many level bars; zero means 8.
	Bars int
}

// VoiceMeter lights bars for 0–1: green, amber, then red.
func VoiceMeter[V ui.FloatValue](text string, level V, o VoiceMeterOptions) ui.Element {
	need("VoiceMeter", text, "level", level)
	k := pixel.K()
	read := pixel.Num(level)
	checked := ui.NewMemo(func() float64 {
		v := read.Get()
		if math.IsNaN(v) || v < 0 || v > 1 {
			panic(fmt.Sprintf("chat: VoiceMeter level %v outside 0–1", v))
		}
		return v
	})
	n := pixel.Or("VoiceMeter Bars", o.Bars, 8)
	if n < 2 {
		panic(fmt.Sprintf("chat: VoiceMeter needs two bars, got %d", n))
	}
	percent := ui.NewMemo(func() string { return fmt.Sprintf("%d%%", int(math.Round(checked.Get()*100))) })
	el := ui.Box().Role(ui.RoleMeter).Label(text).Description(percent).Style(style.Width(k.D(3*n-1)), style.Height(k.D(12)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		lit := int(math.Round(checked.Peek() * float64(n)))
		for i := range n {
			h := 3 + i*9/(n-1)
			s := pixel.Well
			switch {
			case i >= lit:
			case i == n-1:
				s = pixel.Bad
			case i >= n*3/4:
				s = pixel.Warn
			default:
				s = pixel.Good
			}
			g.Rect(3*i, 12-h, 2, h, s)
		}
	}, func() { checked.Get() })
	return el
}
