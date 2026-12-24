package media

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type WaveformOptions struct {
	// Height is in dots; zero means 32.
	Height int
}

// Waveform draws samples, ±1, as lines from the middle.
func Waveform[V ui.ListValue[float64]](text string, samples V, o WaveformOptions) ui.Element {
	need("Waveform", text, "samples", samples)
	k, read := pixel.K(), reader[float64](samples)
	if len(ui.Untrack(read)) == 0 {
		panic("media: Waveform has no samples")
	}
	check(func() {
		for _, s := range read() {
			if !(s >= -1 && s <= 1) {
				panic(fmt.Sprintf("media: Waveform sample %v outside ±1", s))
			}
		}
	})
	h := pixel.Or("Waveform Height", o.Height, 32)
	half := (h - 1) / 2
	el := art(text).Style(style.Height(k.D(h)), style.Width(func() float32 { return k.D(max(0, 2*len(read())-1)) }))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for x := 1; x < g.W; x += 2 {
			g.Dot(x, half, pixel.Faint)
		}
		for i, s := range ui.Untrack(read) {
			n := int(math.Round(s * float64(half)))
			g.VLine(2*i, min(half, half-n), max(n, -n)+1, pixel.Accent)
		}
	}, func() { read() })
	return el
}
