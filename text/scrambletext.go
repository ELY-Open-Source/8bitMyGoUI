package text

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

const scrambleRunes = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789#$%&*+?"

type ScrambleTextOptions struct {
	Slot  pixel.Slot
	Scale int
	// FPS is 4–15, zero for 15; two steps settle one.
	FPS int
}

// decoding is a scramble's first step, or −1, and latest.
type decoding struct{ start, step int }

// settled is how many of n runes stand; now steps.
func (m *decoding) settled(n int, still bool, now func() int) int {
	if still || (m.step-m.start)/2 >= n {
		return n
	}
	m.step = now()
	return min(n, (m.step-m.start)/2)
}

// ScrambleText settles from random glyphs to s, left to right.
func ScrambleText[S ui.StringValue](s S, o ScrambleTextOptions) ui.Element {
	k, read, sc := pixel.K(), words("ScrambleText", s, o.Slot), scale(o.Scale)
	fps := rate("ScrambleText", read, o.FPS, 15)
	m, c := decoding{start: -1}, ui.Current()
	type cue struct {
		text  string
		still bool
	}
	// Out of view nothing paints, yet a scramble keeps time.
	ui.Watch(func() cue { return cue{read.Get(), k.Reduce().Get()} }, func(v, was cue) {
		if v.text != was.text {
			m.start = -1
		}
		if !v.still && m.start < 0 {
			at := frame(c.Now(), fps)
			m = decoding{start: at, step: at}
		}
	})
	return block(k, read, wide(sc, 0), pixel.LineHeight*sc, func(g pixel.Canvas, s string) {
		n := len([]rune(s))
		settled := m.settled(n, g.Reduce(), func() int { return g.Step(fps) })
		each(s, sc, func(i int, ch rune, x int) {
			if i >= settled && ch != ' ' {
				ch = rune(scrambleRunes[noise(n, i, m.step)%uint32(len(scrambleRunes))])
			}
			g.Text(x, 0, string(ch), o.Slot, sc)
		})
	})
}
