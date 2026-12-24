package desk

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ScreensaverOptions struct {
	// OnClose hears the input that ends it.
	OnClose func()
}

// bounces ink the logo, a new one at each wall.
var bounces = []pixel.Slot{pixel.Accent, pixel.Good, pixel.Warn, pixel.Info, pixel.Magic, pixel.Bad}

// Screensaver bounces a logo around; any input stops it.
func Screensaver(logo string, open *ui.Signal[bool], o ScreensaverOptions) {
	k := pixel.K()
	if logo == "" {
		panic("desk: Screensaver has no logo")
	}
	need(open != nil, "Screensaver", logo, "non-nil open signal")
	var at time.Time
	c := ui.Current()
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			at = c.Now()
		}
	})
	woke := func() {
		slog.Debug("8bit: screensaver woke", "logo", logo)
		if o.OnClose != nil {
			o.OnClose()
		}
	}
	cover(k, logo, open, woke, true, nil, func(g pixel.Canvas) {
		// It moves a dot a step; reduced, it holds still.
		n := 0
		if !g.Reduce() {
			g.Step(15)
			n = int(max(0, g.Now().Sub(at)) / (time.Second / 15))
		}
		g.Rect(0, 0, g.W, g.H, pixel.Well)
		bw, bh := 2*pixel.Measure(logo)+12, 2*pixel.LineHeight+8
		rx, ry := max(1, g.W-bw), max(1, g.H-bh)
		x, y := fold(n+rx/3, rx), fold(n+ry/2, ry)
		hits := (n+rx/3)/rx + (n+ry/2)/ry
		ink := bounces[hits%len(bounces)]
		g.Frame(x, y, bw, bh, pixel.Raised, pixel.Face)
		g.Text(x+6, y+4, logo, ink, 2)
		// A corner hit, the rarest bounce, earns sparkles.
		if (x == 0 || x == rx) && (y == 0 || y == ry) {
			for _, d := range [][2]int{{-4, -4}, {bw + 1, -4}, {-4, bh + 1}, {bw + 1, bh + 1}} {
				g.Rect(x+d[0]+1, y+d[1], 1, 3, pixel.Lit)
				g.Rect(x+d[0], y+d[1]+1, 3, 1, pixel.Lit)
			}
		}
	}, nil)
}

// fold reflects t back and forth across 0 to r.
func fold(t, r int) int {
	m := t % (2 * r)
	if m > r {
		return 2*r - m
	}
	return m
}
