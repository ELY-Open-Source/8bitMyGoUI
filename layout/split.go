package layout

import (
	"log/slog"
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

const gripW = 6

type SplitOptions struct {
	// Vertical stacks the panes top and bottom.
	Vertical bool
	// Min is the smallest pane in dots; zero means 24.
	Min   int
	Label string
}

// Split shows two panes and a grip moving size dots.
func Split(size *ui.Signal[int], o SplitOptions, first, second func()) ui.Element {
	given("Split", o.Label, "size", size)
	given("Split", o.Label, "first", first)
	given("Split", o.Label, "second", second)
	k, least := pixel.K(), pixel.Or("Split Min", o.Min, 24)
	root := ui.Box().Role(ui.RoleGroup).Label(label(k, o.Label, "resize"))
	room := root.Size()
	along := func(z ui.Size) float32 {
		if o.Vertical {
			return z.Height
		}
		return z.Width
	}
	limit := func(n int) int {
		if total := along(room.Peek()); total > 0 {
			n = min(n, int(total/k.Dot())-gripW-least)
		}
		return max(n, least)
	}
	// dips is what MyGo's split moves.
	dips := ui.NewSignal(k.D(size.Peek()))
	type state struct {
		n     int
		total float32
	}
	ui.Watch(func() state { return state{size.Get(), along(room.Get())} }, func(v, _ state) {
		n := limit(v.n)
		size.Set(n)
		dips.Set(k.D(n))
	})
	var a, b ui.Element
	var sp *ui.SplitElement
	root.Children(func() {
		one := func() { a = ui.Column().Style(filled).Children(first) }
		two := func() { b = ui.Column().Style(filled).Children(second) }
		if o.Vertical {
			sp = ui.SplitVertical(dips, one, two).Gap(k.D(gripW))
		} else {
			sp = ui.Split(dips, one, two).Gap(k.D(gripW))
		}
		sp.Style(filled)
	})
	sp.LimitsFunc(func(total float32) ui.SplitLimits {
		// Odd DIPs, and a short room's rest, are the second's.
		n := int(total / k.Dot())
		return ui.SplitLimits{FirstMin: k.D(least), SecondMin: k.D(max(0, min(least, n-gripW-least))) + total - k.D(n)}
	})
	// grip is the room between the panes, in root's box.
	grip := func() ui.Rect {
		in, x, y := root.LayoutBounds(), a.LayoutBounds(), b.LayoutBounds()
		if o.Vertical {
			return ui.Rect{X: x.X - in.X, Y: x.Y + x.H - in.Y, W: x.W, H: k.D(gripW)}
		}
		return ui.Rect{X: min(x.X+x.W, y.X+y.W) - in.X, Y: x.Y - in.Y, W: k.D(gripW), H: x.H}
	}
	over, arrow, pointed, held := ui.NewSignal(false), false, ui.NewSignal(false), false
	root.OnHover(func(in bool) {
		if !in {
			over.Set(false)
		}
	})
	root.OnPointerMove(func(x, y float32) { over.Set(grip().Contains(ui.Point{X: x, Y: y})) })
	// Focus in root but in no pane is the grip's.
	focused := ui.NewMemo(func() bool { return root.FocusWithin() && !a.FocusWithin() && !b.FocusWithin() })
	ui.Watch(focused.Get, func(on, _ bool) {
		if !on {
			pointed.Set(false)
		}
	})
	root.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown:
			// While held, the grip follows the pointer, not keys.
			arrow = !held
		case ui.InputPointerDown:
			arrow, held = false, ev.Button == 0 && grip().Contains(ui.Point{X: ev.X, Y: ev.Y})
			pointed.Set(held)
		case ui.InputPointerUp:
			// A disabled grip took no focus from the press.
			held = false
			pointed.Set(pointed.Peek() && focused.Peek())
		}
	})
	sp.OnChange(func() {
		was, to := size.Peek(), float64(dips.Peek()/k.Dot())
		// Whole dots only, as far as the pointer has gone.
		n := int(math.Floor(to))
		if to < float64(was) {
			n = int(math.Ceil(to))
		}
		if arrow && to < float64(was) {
			n = limit(was - 4)
		} else if arrow {
			n = limit(was + 4)
		}
		arrow = false
		dips.Set(k.D(n))
		if n == was {
			return
		}
		size.Set(n)
		slog.Debug("8bit: split moved", "size", n)
		root.SetChanged()
	})
	marked := ui.NewMemo(func() bool { return focused.Get() && !pointed.Get() })
	paint := func(g pixel.Canvas, all pixel.State) {
		st := pixel.State{Hover: all.Hover && over.Peek(), Press: all.Press && held, Focus: marked.Peek(), Disabled: all.Disabled}
		bumps(g, st, o.Vertical)
		g.Finish(st)
	}
	at := func(r ui.Rect) ui.Rect {
		in := grip()
		return ui.Rect{X: r.X + in.X, Y: r.Y + in.Y, W: in.W, H: in.H}
	}
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, at(r))
		paint(g, g.State(root))
	})
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !marked.Peek() {
			return
		}
		// The mark lies over the first pane, under the second.
		g := k.Canvas(p, at(r))
		w, h := g.W+pixel.Hand.W+3, g.H+4
		if o.Vertical {
			w, h = w+2, g.H+2
		}
		g.Clip(-pixel.Hand.W-3, -2, w, h, func() { paint(g, g.State(root)) })
	})
	k.Follow(root, func() { size.Get(); over.Get(); marked.Get() })
	return root
}

// bumps is a bar with three bumps across its length.
func bumps(g pixel.Canvas, st pixel.State, vertical bool) {
	fill := pixel.Face
	if st.Hover || st.Press {
		fill = pixel.Lit
	}
	g.Rect(0, 0, g.W, g.H, fill)
	for i := -1; i <= 1; i++ {
		x, y := g.W/2-1, g.H/2-1+i*4
		if vertical {
			x, y = g.W/2-1+i*4, g.H/2-1
		}
		g.Dot(x, y, pixel.Lit)
		g.Dot(x+1, y+1, pixel.Shade)
	}
}
