package data

import (
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TreeNode struct {
	// ID is unique in the whole tree.
	ID, Label string
	// Value follows the label in Slot, as a key's value.
	Value    string
	Slot     pixel.Slot
	Children []TreeNode
}

type TreeOptions struct {
	// Width is in dots; zero means 160.
	Width int
	// OnToggle hears a branch the user opens or closes.
	OnToggle func(id string, open bool)
}

// Tree of ▸▾ items; selected holds a node's ID.
func Tree[V ui.ListValue[TreeNode]](label string, roots V, selected *ui.Signal[string], o TreeOptions) ui.Element {
	need("Tree", label, "roots", roots)
	need("Tree", label, "selected signal", selected)
	k, all := pixel.K(), reader[TreeNode](roots)
	// way maps each node's ID to it and its ancestors.
	type found struct {
		node TreeNode
		way  []string
	}
	nodes := ui.NewMemoFunc(func() map[string]found {
		out, seen := map[string]found{}, map[string]bool{}
		var walk func(ns []TreeNode, way []string)
		walk = func(ns []TreeNode, way []string) {
			for _, n := range ns {
				unique("Tree", label, seen, n.ID)
				out[n.ID] = found{n, way}
				walk(n.Children, append(slices.Clip(way), n.ID))
			}
		}
		walk(all(), nil)
		return out
	}, nil)
	opened := ui.NewSet(ui.Untrack(nodes.Get)[selected.Peek()].way...)
	// A choice set inside closed branches opens its way.
	reveal := func(id string) {
		for _, up := range ui.Untrack(nodes.Get)[id].way {
			opened.Add(up)
		}
	}
	ui.Watch(selected.Get, func(id, _ string) { reveal(id) })
	shown := ui.NewMemo(func() int {
		var count func(ns []TreeNode) int
		count = func(ns []TreeNode) int {
			n := len(ns)
			for _, it := range ns {
				if len(it.Children) > 0 && opened.Has(it.ID) {
					n += count(it.Children)
				}
			}
			return n
		}
		return count(all())
	})
	var t *ui.TreeElement[TreeNode, string]
	toggled := func(id string) {
		open := opened.PeekHas(id)
		slog.Debug("8bit: tree", "label", label, "toggled", true, "open", open)
		if o.OnToggle != nil {
			o.OnToggle(id, open)
		}
	}
	toggle := func(id string) {
		if len(nodes.Peek()[id].node.Children) > 0 {
			opened.Toggle(id)
			toggled(id)
		}
	}
	t = ui.TreeBase(all, func(n TreeNode) string { return n.ID }, func(n TreeNode) []TreeNode {
		if len(n.Children) == 0 {
			return nil
		}
		return n.Children
	}, pixelRow(func(n TreeNode, r ui.TreeRow) {
		on := ui.NewMemo(r.Selected)
		open := ui.NewMemo(r.Expanded)
		depth, branch := r.Depth(), len(n.Children) > 0
		r.Element().Label(strings.TrimSpace(n.Label + " " + n.Value))
		row := ui.Row().Style(s.Width(s.Fill), s.Height(k.D(pixel.LineHeight)))
		pixel.Paint(k, row, func(g pixel.Canvas) {
			x, ink := depth*10, pixel.Ink
			if on.Peek() {
				g.Rect(0, 0, g.W, g.H, pixel.Accent)
				ink = pixel.AccentInk
			}
			if branch {
				if open.Peek() {
					g.Sprite(x+3, 6, down, 0, ink, 1)
				} else {
					g.Sprite(x+4, 5, pointer, 0, ink, 1)
				}
			}
			g.Text(x+12, 0, n.Label, ink, 1)
			// On the chosen row the value takes its ink.
			if vs := n.Slot; n.Value != "" {
				if on.Peek() {
					vs = ink
				}
				g.Text(x+18+pixel.Measure(n.Label), 0, n.Value, vs, 1)
			}
		}, func() {
			on.Get()
			open.Get()
		})
		if branch {
			row.Children(func() {
				arrow := ui.Box().Style(s.Width(k.D(depth*10+12)), s.Height(k.D(pixel.LineHeight))).Role(ui.RoleNone)
				arrow.OnClick(func() {
					if selected.Peek() != n.ID {
						selected.Set(n.ID)
						t.SetChanged()
					}
					toggle(n.ID)
				})
			})
		}
	}))
	t.Expanded(opened).Select(selected).SelectionColor(s.Transparent)
	el := pixel.Shell(t.Element).Label(label)
	el.Style(s.Width(k.D(pixel.Or("Tree Width", o.Width, 160))), s.Height(func() float32 { return k.D(shown.Get() * pixel.LineHeight) }), s.NoShrink(true))
	t.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key == ui.KeyLeft || ev.Key == ui.KeyRight {
			// MyGo opens and closes; report it after.
			id := selected.Peek()
			was := opened.PeekHas(id)
			ui.Current().Post(func() {
				if opened.PeekHas(id) != was {
					toggled(id)
				}
			})
		}
		if ev.Mods != 0 || ev.Key != ui.KeyEnter && ev.Key != ui.KeySpace {
			return false
		}
		toggle(selected.Peek())
		return true
	})
	el.OnChange(func() { slog.Debug("8bit: tree", "label", label, "toggled", false) })
	k.Follow(el, nil)
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		g.Finish(g.State(el))
	})
	return el
}
