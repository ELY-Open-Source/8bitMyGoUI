package tabletop

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type RouletteOptions struct {
	// Cue spins it: each new cue lands it on result.
	Cue func() int
}

const wheel = 28

// Roulette spins its wheel, on a new Cue, to result.
func Roulette(text string, segments []string, result func() int, o RouletteOptions) ui.Element {
	need("Roulette", text, "result", result)
	k := pixel.K()
	segments = slices.Clone(segments)
	n := len(segments)
	won := follow(func() int {
		r := result()
		if n < 2 || n > 64 || r < 0 || r >= n || slices.Contains(segments, "") {
			panic(fmt.Sprintf("tabletop: Roulette lands on %d of %d segments, or one is blank", r, n))
		}
		return r
	})
	root := ui.Column().Style(s.Gap(k.D(2)), s.Align(s.Center), s.AlignSelf(s.Start)).Role(ui.RoleGroup).Label(text).
		Description(func() string { return segments[won.Get()] })
	// A spin: a lap plus twelve, a segment a frame.
	total := n + 12
	f := spin(k, o.Cue, 15, total)
	under := ui.NewMemo(func() int { return ((won.Get()-(total-f.Get()))%n + n) % n })
	return root.Children(func() {
		disc := ui.Box().Style(s.Width(k.D(2*wheel+1)), s.Height(k.D(2*wheel+6))).Role(ui.RoleNone)
		pixel.Paint(k, disc, func(g pixel.Canvas) {
			cx, cy, step, top := wheel, wheel+5, 2*math.Pi/float64(n), under.Peek()
			for dy := -wheel; dy <= wheel; dy++ {
				for dx := -wheel; dx <= wheel; dx++ {
					if dx*dx+dy*dy > wheel*wheel {
						continue
					}
					// Wedges run clockwise from the top; the pointer reads one.
					t := math.Mod(math.Atan2(float64(dx), float64(-dy))+step/2+2*math.Pi, 2*math.Pi)
					i := (int(t/step)%n + top) % n
					ink := []pixel.Slot{pixel.Bad, pixel.Ink}[i%2]
					if i == 0 {
						ink = pixel.Good
					}
					g.Dot(cx+dx, cy+dy, ink)
				}
			}
			g.Circle(cx, cy, wheel, pixel.Edge)
			g.Disc(cx, cy, 4, pixel.Warn)
			g.Circle(cx, cy, 4, pixel.Edge)
			// The pointer hangs over the rim at twelve o'clock.
			for j := range 4 {
				g.HLine(cx-3+j, j, 7-2*j, pixel.Warn)
			}
		}, func() { under.Get() })
		pixel.Text(func() string { return segments[under.Get()] }, pixel.TextOptions{})
	})
}
