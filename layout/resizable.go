package layout

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ResizableOptions struct {
	// MinW and MinH are zero for 24.
	MinW, MinH int
	// MaxW and MaxH are zero for no limit.
	MaxW, MaxH int
	Label      string
}

// Resizable is a w×h dot box with a ◢ grip.
func Resizable(w, h *ui.Signal[int], o ResizableOptions, children func()) ui.Element {
	given("Resizable", o.Label, "w", w)
	given("Resizable", o.Label, "h", h)
	given("Resizable", o.Label, "children", children)
	k := pixel.K()
	minW, minH := pixel.Or("Resizable MinW", o.MinW, 24), pixel.Or("Resizable MinH", o.MinH, 24)
	maxW, maxH := pixel.Or("Resizable MaxW", o.MaxW, 0), pixel.Or("Resizable MaxH", o.MaxH, 0)
	if maxW > 0 && maxW < minW || maxH > 0 && maxH < minH {
		panic(fmt.Sprintf("layout: Resizable max %d×%d under min %d×%d", maxW, maxH, minW, minH))
	}
	clamp := func(v, lo, hi int) int {
		if hi > 0 {
			v = min(v, hi)
		}
		return max(v, lo)
	}
	// The app's own sizes keep the limits too.
	ui.Watch(w.Get, func(v, _ int) { w.Set(clamp(v, minW, maxW)) })
	ui.Watch(h.Get, func(v, _ int) { h.Set(clamp(v, minH, maxH)) })
	root := ui.Box().Style(s.Overflow(s.Clip),
		s.Width(func() float32 { return k.D(w.Get()) }), s.Height(func() float32 { return k.D(h.Get()) }))
	resize := func(dx, dy int) {
		toW, toH := clamp(w.Peek()+dx, minW, maxW), clamp(h.Peek()+dy, minH, maxH)
		if toW == w.Peek() && toH == h.Peek() {
			return
		}
		w.Set(toW)
		h.Set(toH)
		slog.Debug("8bit: resizable", "w", toW, "h", toH)
		root.SetChanged()
	}
	return root.Children(func() {
		children()
		grip := pixel.Shell(ui.Box().Focusable().Role(ui.RoleSplitter).Label(label(k, o.Label, "resize")))
		grip.Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), sized(k.D(9), k.D(9)), s.Cursor(s.CursorResizeNWSE))
		drag(k, grip, resize)
		grip.OnKey(func(ev ui.KeyEvent) bool {
			d, ok := map[ui.Key][2]int{ui.KeyLeft: {-4, 0}, ui.KeyRight: {4, 0}, ui.KeyUp: {0, -4}, ui.KeyDown: {0, 4}}[ev.Key]
			if !ok || ev.Mods != 0 {
				return false
			}
			resize(d[0], d[1])
			return true
		})
		grip.Draw(func(p *ui.Painter, r ui.Rect) {
			g := k.Canvas(p, r)
			corner(g)
			g.Finish(g.State(grip))
		})
		k.Follow(grip, nil)
	})
}

// corner is a ◢ of three ridges in the bottom-right.
func corner(g pixel.Canvas) {
	for _, n := range []int{2, 5, 8} {
		for i := 0; i <= n; i++ {
			x, y := g.W-1-n+i, g.H-1-i
			g.Dot(x, y, pixel.Shade)
			if x > 0 && y > 0 {
				g.Dot(x-1, y-1, pixel.Lit)
			}
		}
	}
}
