package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type GlitchOptions struct {
	// Cue follows and glitches the picture as it changes.
	Cue func() int
	// Slot inks the sprite's # dots.
	Slot  pixel.Slot
	Scale int
	Label string
}

const glitchSteps = 6

// Glitch shifts row bands and swaps two slots, briefly.
func Glitch(sp func() *pixel.Sprite, o GlitchOptions) ui.Element {
	art := drawing("Glitch", o.Label, sp)
	checkSlot("Glitch", o.Label, o.Slot)
	k, cue, sc := pixel.K(), pixel.Flag(o.Cue), scale("Glitch", o.Scale, 1)
	// Three dots either side hold the rows shifted out.
	e := frame(k, o.Label, art, 6, sc)
	m := pixel.Cued(e, cue.Get, 15, glitchSteps)
	return plain(k, e, func() { art.Get(); cue.Get() }, func(g pixel.Canvas) {
		sp, step := art.Peek(), g.Shot(m)
		if step == glitchSteps {
			g.Sprite(3*sc, 0, sp, 0, o.Slot, sc)
			return
		}
		seed, used := cue.Peek()*glitchSteps+step, slotsOf(sp, o.Slot)
		if len(used) > 1 {
			a := rnd(seed, 160) % len(used)
			b := (a + 1 + rnd(seed, 161)%(len(used)-1)) % len(used)
			g = g.Cycled([]pixel.Slot{used[a], used[b]}, 1)
		}
		for y := 0; y < sp.H; {
			h, dx := 1+rnd(seed+y, 162)%4, 0
			if rnd(seed+y, 163)%3 == 0 {
				dx = rnd(seed+y, 164)%7 - 3
			}
			g.Clip(0, y*sc, g.W, h*sc, func() { g.Sprite((3+dx)*sc, 0, sp, 0, o.Slot, sc) })
			y += h
		}
	})
}

// slotsOf lists the slots sp's first frame uses.
func slotsOf(sp *pixel.Sprite, ink pixel.Slot) []pixel.Slot {
	var seen [pixel.Slots]bool
	var out []pixel.Slot
	for y := range sp.H {
		for x := range sp.W {
			if s, ok := sp.At(0, x, y, ink); ok && !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}
