package text

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var rainbow = []pixel.Slot{pixel.Bad, pixel.Warn, pixel.Good, pixel.Info, pixel.Magic}

type RainbowTextOptions struct {
	// Band is zero for Bad, Warn, Good, Info, Magic.
	Band  []pixel.Slot
	Scale int
}

// RainbowText gives each character the next slot of a band.
func RainbowText[S ui.StringValue](s S, o RainbowTextOptions) ui.Element {
	k, read, sc := pixel.K(), words("RainbowText", s, o.Band...), scale(o.Scale)
	band := o.Band
	if len(band) == 0 {
		band = rainbow
	}
	return block(k, read, wide(sc, 0), pixel.LineHeight*sc, func(g pixel.Canvas, s string) {
		cur := pixel.Cycle(band, g.Step(8))
		each(s, sc, func(i int, r rune, x int) {
			g.Text(x, 0, string(r), cur[i%len(cur)], sc)
		})
	})
}
