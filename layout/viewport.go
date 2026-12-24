package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ViewportOptions struct {
	// W×H is the virtual screen in dots; zero means 160×144.
	W, H int
}

// Viewport fills its parent and draws children at W×H dots.
func Viewport(o ViewportOptions, children func()) ui.Element {
	given("Viewport", "", "children", children)
	k := pixel.K()
	vw, vh := pixel.Or("Viewport W", o.W, 160), pixel.Or("Viewport H", o.H, 144)
	base := int(k.Dot())
	outer := ui.Box().Style(filled)
	outer.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		g.Rect(0, 0, g.W, g.H, pixel.Back)
	})
	k.Follow(outer, nil)
	size := outer.Size()
	dot := func() int { return fit(vw, vh, size.Get().Width, size.Get().Height, base) }
	// Offsets stay whole outer dots, so both grids line up.
	inset := func(room float32, n, d int) float32 {
		return float32(max(0, (int(room)/base-n*d/base)/2*base))
	}
	return outer.Children(func() {
		// A view's dot is fixed: another remakes it.
		pixel.DynamicOn(dot, func(d int) {
			pixel.Scope(pixel.Settings{Dot: d}, func() {
				ui.Box().Style(s.Position(s.Absolute), sized(float32(vw*d), float32(vh*d)), s.Overflow(s.Clip),
					s.Left(func() float32 { return inset(size.Get().Width, vw, d) }),
					s.Top(func() float32 { return inset(size.Get().Height, vh, d) }),
				).Children(children)
			})
		})
	})
}

// fit picks the largest fitting multiple of base, ≤ 4.
func fit(w, h int, roomW, roomH float32, base int) int {
	d := base
	for d+base <= 4 && float32(w*(d+base)) <= roomW && float32(h*(d+base)) <= roomH {
		d += base
	}
	return d
}
