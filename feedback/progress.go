package feedback

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ProgressOptions struct {
	// Width is the bar in dots; zero means 120.
	Width int
	// Percent shows the number after the bar.
	Percent bool
}

// Progress fills chunk by chunk; below zero a block runs.
func Progress[V ui.FloatValue](text string, value V, o ProgressOptions) ui.Element {
	need(who("Progress", text), "value", value)
	k, read := pixel.K(), pixel.Num(value)
	v := ui.NewMemo(func() float64 {
		v := read.Get()
		if v > 1 || math.IsNaN(v) {
			panic(fmt.Sprintf("feedback: Progress value %v is past 1", v))
		}
		return v
	})
	w := pixel.Or("Progress Width", o.Width, 120)
	n := (w - 3) / 5
	pct := func(v float64) string { return strconv.Itoa(int(math.Round(v*100))) + "%" }
	el := ui.Box().Role(ui.RoleProgress).Label(text).Description(func() string {
		if v.Get() < 0 {
			return k.Msg("loading")
		}
		return pct(v.Get())
	})
	el.Style(style.Height(k.D(10)), style.Width(func() float32 {
		if v.Get() >= 0 && o.Percent {
			return k.D(w + 4 + pixel.MicroWidth("100%"))
		}
		return k.D(w)
	}))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		now := v.Peek()
		g.Frame(0, 0, w, 10, pixel.Sunken, pixel.Well)
		chunk := func(i int) { g.Rect(3+i*5, 3, 4, 4, pixel.Accent) }
		if now < 0 {
			at := pingpong(g.Busy(12), n-3)
			for i := range 3 {
				chunk(at + i)
			}
			return
		}
		for i := range int(now * float64(n)) {
			chunk(i)
		}
		if o.Percent {
			g.Micro(w+4, 2, pct(now), pixel.Ink, 1)
		}
	}, func() { v.Get() })
	return el
}
