package fx

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LightningOptions struct {
	// Cue follows and strikes each time it changes.
	Cue func() int
	// Width and Height are dots; zeros mean 96 by 96.
	Width, Height int
	Label         string
}

// strikeSteps run flash, half flash, bolt, bolt, dim bolt.
const strikeSteps = 5

// Lightning flashes, then forks a bolt to the ground.
func Lightning(o LightningOptions) ui.Element {
	k, cue := pixel.K(), pixel.Flag(o.Cue)
	w, h := size("Lightning", o.Width, o.Height, 96, 96)
	e := box(k, o.Label, w, h)
	m := pixel.Cued(e, cue.Get, 15, strikeSteps)
	return paint(k, e, func() { cue.Get() }, func(g pixel.Canvas) {
		if step := g.Shot(m); step < strikeSteps {
			strike(g, k.Palette().Peek(), step, cue.Peek())
		}
	})
}

// strike draws step of a strike; seed shapes the bolt.
func strike(g pixel.Canvas, pal *pixel.Palette, step, seed int) {
	switch step {
	case 0:
		g.Rect(0, 0, g.W, g.H, light(pal))
		return
	case 1:
		g.Veil(0, 0, g.W, g.H, light(pal), 6)
	}
	core, glow := pick(pal, pixel.Warn, pixel.Ink), pixel.Info
	if step == 4 {
		core = pixel.AccentLit
	}
	x, y := g.W/3+rnd(seed, 140)%max(1, g.W/3), 0
	fork := 1 + rnd(seed, 141)%3
	for i := 0; y < g.H; i++ {
		nx, ny := x+rnd(seed+i, 142)%7-3, y+4+rnd(seed+i, 143)%6
		g.Line(x+1, y, nx+1, ny, glow)
		g.Line(x, y, nx, ny, core)
		// One branch forks off and dies out.
		if i == fork {
			bx, by, dir := nx, ny, 1-2*(rnd(seed, 144)%2)
			for j := range 3 {
				ex, ey := bx+dir*(3+rnd(seed+j, 145)%3), by+3+rnd(seed+j, 146)%4
				g.Line(bx, by, ex, ey, core)
				bx, by = ex, ey
			}
		}
		x, y = nx, ny
	}
}
