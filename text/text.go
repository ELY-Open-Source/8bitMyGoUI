// Package text draws words in the pixel font.
package text

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// words reads a component's text and checks its slots.
func words[S ui.StringValue](name string, s S, slots ...pixel.Slot) *ui.Memo[string] {
	if pixel.IsNil(s) {
		panic(fmt.Sprintf("text: %s requires non-nil text", name))
	}
	read := pixel.Str(s)
	for _, slot := range slots {
		if slot >= pixel.Slots {
			panic(fmt.Sprintf("text: %s %q invalid slot %d (0 to 15)", name, read.Peek(), slot))
		}
	}
	return read
}

// rate is fps, or def for zero; outside 4–15 panics.
func rate(name string, s *ui.Memo[string], fps, def int) int {
	fps = pixel.Or(name+" FPS", fps, def)
	if fps < 4 || fps > 15 {
		panic(fmt.Sprintf("text: %s %q invalid fps %d (4 to 15)", name, s.Peek(), fps))
	}
	return fps
}

// block is a text box, h high; also reads more.
func block(k pixel.Kit, s *ui.Memo[string], width func(s string) int, h int, fn func(g pixel.Canvas, s string), also ...func()) ui.Element {
	el := ui.Box().Label(s).Role(ui.RoleText)
	el.Style(style.Width(func() float32 { return k.D(width(s.Get())) }), style.Height(k.D(h)))
	pixel.Paint(k, el, func(g pixel.Canvas) { fn(g, s.Peek()) }, func() {
		s.Get()
		for _, reads := range also {
			reads()
		}
	})
	return el
}

// wide measures text at scale sc, plus more dots.
func wide(sc, more int) func(s string) int {
	return func(s string) int { return pixel.Measure(s)*sc + more }
}

// flow fills the width; high gives the height there.
func flow(k pixel.Kit, el ui.Element, s *ui.Memo[string], high func(width int) int) {
	el.Style(style.Width(style.Fill))
	el.Measure(func(maxW, _ float32) (w, h float32) { return 0, k.D(high(dots(k, maxW))) })
	ui.Effect(func() {
		s.Get()
		el.Relayout()
	})
}

// dots is w in whole dots; unbounded would overflow.
func dots(k pixel.Kit, w float32) int { return int(min(w, 1e6) / k.Dot()) }

// frame is t's step at fps, as Canvas.Busy counts it.
func frame(t time.Time, fps int) int { return int(t.UnixNano() / int64(period(fps))) }

func period(fps int) time.Duration { return time.Second / time.Duration(fps) }

// scale is s, or 1 for zero; outside 1–4 panics.
func scale(s int) int {
	s = pixel.Or("Scale", s, 1)
	if s > 4 {
		panic(fmt.Sprintf("text: Scale %d outside 1–4", s))
	}
	return s
}

// slotOr is s, or def for the zero slot.
func slotOr(s, def pixel.Slot) pixel.Slot {
	if s == pixel.Ink {
		return def
	}
	return s
}

// each walks s rune by rune, with x in dots.
func each(s string, sc int, fn func(i int, r rune, x int)) {
	i, x := 0, 0
	for _, r := range s {
		fn(i, r, x)
		x += pixel.Measure(string(r)) * sc
		i++
	}
}

// noise is a seeded hash for jitter and scrambles.
func noise(seed, i, step int) uint32 {
	x := uint32(seed*73856093 ^ i*19349663 ^ step*83492791)
	x ^= x >> 13
	x *= 0x5bd1e995
	return x ^ x>>15
}
