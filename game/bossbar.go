package game

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BossBarOptions struct {
	// Width is in dots; zero means 200.
	Width int
	// Phases are where the boss changes, as fractions: 0.5.
	Phases []float64
}

// BossBar is a wide bar under the name, phases marked.
func BossBar(name string, hp, full func() int, o BossBarOptions) ui.Element {
	k := pixel.K()
	read := vitals("BossBar hp", name, hp, full)
	phases := slices.Clone(o.Phases)
	for _, f := range phases {
		if !(f > 0 && f < 1) {
			panic(fmt.Sprintf("game: BossBar phase %v outside 0–1", f))
		}
	}
	w := pixel.Or("BossBar Width", o.Width, 200)
	if need := icon.Skull.W + 3 + pixel.Measure(name); w < need {
		panic(fmt.Sprintf("game: BossBar Width %d is under the %d its name needs", w, need))
	}
	el := ui.Box().Role(ui.RoleMeter).Label(name).Description(func() string { return ratio(read.Get().v, read.Get().most) })
	sized(k, el, func() int { return w }, func() int { return pixel.LineHeight + 12 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		now := read.Peek()
		g.Sprite(0, 2, icon.Skull, 0, pixel.Bad, 1)
		g.Text(icon.Skull.W+3, 0, name, pixel.Ink, 1)
		meter(g, 0, pixel.LineHeight, w, 12, float64(now.v)/float64(now.most), pixel.Bad)
		for _, f := range phases {
			x := 2 + int(f*float64(w-4))
			g.VLine(x, pixel.LineHeight-2, 14, pixel.Ink)
			g.Rect(x-1, pixel.LineHeight-2, 3, 1, pixel.Ink)
		}
	}, func() { read.Get() })
	return el
}
