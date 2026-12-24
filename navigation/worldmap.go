package navigation

import (
	"fmt"
	"log/slog"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// hero is the walker, two frames of stepping feet.
var hero = pixel.MustSprite(`
	..eee...
	.eaaae..
	.efffe..
	..eee...
	.eaaae..
	e.aaa.e.
	..e.e...
	.e...e..

	..eee...
	.eaaae..
	.efffe..
	..eee...
	.eaaae..
	.eaaae..
	..e.e...
	..e.e...
`)

type MapNode struct {
	ID   string
	Name string
	// X and Y place it on the map, in dots.
	X, Y   int
	Locked bool
}

func nodeID(n MapNode) string { return n.ID }

type WorldMapOptions struct {
	// Width and Height are dots; zeros mean 240 by 140.
	Width, Height int
	// OnEnter hears Enter, or a click, at the hero's node.
	OnEnter func(id string)
}

// WorldMap joins nodes with dotted paths; arrows walk the hero.
func WorldMap[V ui.ListValue[MapNode]](text string, nodes V, paths [][2]string, at *ui.Signal[string], o WorldMapOptions) ui.Element {
	needs("WorldMap", text, at != nil, "non-nil at signal")
	k, all := pixel.K(), listed("WorldMap", text, nodes, nodeID)
	// here is the hero's node; links are paths as places.
	here := ui.NewMemo(func() int {
		list := all.Get()
		i := place(list, at.Get(), nodeID)
		if i < 0 {
			panic(fmt.Sprintf("navigation: node %d of %d", i, len(list)))
		}
		return i
	})
	links := ui.NewMemoFunc(func() [][2]int {
		list := all.Get()
		out := make([][2]int, len(paths))
		for i, e := range paths {
			a, b := place(list, e[0], nodeID), place(list, e[1], nodeID)
			needs("WorldMap", text, a >= 0 && b >= 0, "paths between its nodes")
			out[i] = [2]int{a, b}
		}
		return out
	}, nil)
	w, h := pixel.Or("WorldMap Width", o.Width, 240), pixel.Or("WorldMap Height", o.Height, 140)
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text))
	el.Style(style.Width(k.D(w)), style.Height(k.D(h)))
	ui.Effect(func() {
		links.Get()
		el.Description(all.Get()[here.Get()].Name)
	})
	from, walks := at.Peek(), ui.NewSignal(0)
	// Six steps carry the hero; Reduce Motion lands it.
	walk := pixel.Cued(el, walks.Get, 12, 6)
	walkTo := func(j int) {
		list := all.Peek()
		if j == here.Peek() || list[j].Locked {
			return
		}
		from = at.Peek()
		walks.Set(walks.Peek() + 1)
		at.Set(list[j].ID)
		slog.Debug("8bit: world map", "label", text, "node", list[j].Name)
		el.SetChanged()
	}
	enter := func() {
		slog.Debug("8bit: world map enter", "label", text, "node", all.Peek()[here.Peek()].Name)
		if o.OnEnter != nil {
			o.OnEnter(at.Peek())
		}
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		dx, dy := 0, 0
		switch ev.Key {
		case ui.KeyLeft:
			dx = -1
		case ui.KeyRight:
			dx = 1
		case ui.KeyUp:
			dy = -1
		case ui.KeyDown:
			dy = 1
		case ui.KeyEnter, ui.KeySpace:
			enter()
			return true
		default:
			return false
		}
		if j := toward(all.Peek(), links.Peek(), here.Peek(), dx, dy); j >= 0 {
			walkTo(j)
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 || ev.X >= k.D(w) || ev.Y >= k.D(h) {
			return
		}
		if j := nearest(all.Peek(), int(ev.X/k.Dot()), int(ev.Y/k.Dot())); j == here.Peek() {
			enter()
		} else if j >= 0 && linked(links.Peek(), here.Peek(), j) {
			walkTo(j)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		list, now := all.Peek(), here.Peek()
		g.Dither(0, 0, g.W, g.H, pixel.Face, pixel.Good, 2)
		for _, e := range links.Peek() {
			trail(g, list[e[0]], list[e[1]])
		}
		for i, n := range list {
			fill := pixel.Accent
			if n.Locked {
				fill = pixel.Shade
			}
			g.Disc(n.X, n.Y, 4, pixel.Edge)
			g.Disc(n.X, n.Y, 3, fill)
			ink := pixel.Faint
			if i == now {
				ink = pixel.Ink
			}
			g.Text(n.X-pixel.Measure(n.Name)/2, n.Y+6, n.Name, ink, 1)
		}
		step, b := g.Shot(walk), list[now]
		a := b
		if i := place(list, from, nodeID); i >= 0 {
			a = list[i]
		}
		hx, hy := a.X+(b.X-a.X)*step/6, a.Y+(b.Y-a.Y)*step/6
		g.Sprite(hx-4, hy-12, hero, g.Step(4)%2, pixel.Ink, 1)
		g.Finish(g.State(el))
	}, func() {
		all.Get()
		here.Get()
		links.Get()
	})
	return el
}

// toward is the linked node lying most along dx, dy.
func toward(nodes []MapNode, paths [][2]int, at, dx, dy int) int {
	best, score := -1, 0.0
	for _, e := range paths {
		j := e[1]
		if e[1] == at {
			j = e[0]
		} else if e[0] != at {
			continue
		}
		vx, vy := float64(nodes[j].X-nodes[at].X), float64(nodes[j].Y-nodes[at].Y)
		if cos := (vx*float64(dx) + vy*float64(dy)) / math.Hypot(vx, vy); cos > 0.3 && cos > score {
			best, score = j, cos
		}
	}
	return best
}

// linked reports a path between nodes a and b.
func linked(paths [][2]int, a, b int) bool {
	for _, e := range paths {
		if e == [2]int{a, b} || e == [2]int{b, a} {
			return true
		}
	}
	return false
}

// nearest is the node within 8 dots, or -1.
func nearest(nodes []MapNode, x, y int) int {
	for i, n := range nodes {
		if (n.X-x)*(n.X-x)+(n.Y-y)*(n.Y-y) <= 64 {
			return i
		}
	}
	return -1
}

// trail dots the path between two nodes.
func trail(g pixel.Canvas, a, b MapNode) {
	n := max(abs(b.X-a.X), abs(b.Y-a.Y))
	for i := 0; i <= n; i += 3 {
		g.Dot(a.X+(b.X-a.X)*i/n, a.Y+(b.Y-a.Y)*i/n, pixel.Edge)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
