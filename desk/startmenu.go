package desk

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Program is a START entry; with Programs, a submenu.
type Program struct {
	ID, Name string
	Icon     *pixel.Sprite
	Programs []Program
}

// start is the open menu: each open level's lit row.
type start struct {
	open *ui.Signal[bool]
	path *ui.Signal[[]int]
	all  *ui.Memo[[]Program]
	run  func(path string)
}

const rowH = pixel.LineHeight + 2

// StartMenu is the START button and its cascading programs.
func StartMenu[V ui.ListValue[Program]](text string, programs V, onLaunch func(path string)) ui.Element {
	k := pixel.K()
	need(onLaunch != nil, "StartMenu", text, "non-nil onLaunch")
	m := &start{
		open: ui.NewSignal(false),
		path: ui.NewSignalFunc([]int{0}, slices.Equal[[]int]),
		all: listed("StartMenu", text, programs, func(p Program) string { return p.ID },
			func(ps []Program) { checkPrograms(text, ps) }),
	}
	m.run = func(path string) {
		slog.Debug("8bit: start menu launched", "label", text, "program", path)
		onLaunch(path)
	}
	// START keeps the focus and parks it while off.
	ui.Watch(k.Inert().Get, func(off, _ bool) {
		if off {
			m.open.Set(false)
		}
	})
	ui.WatchFunc(func() []int { return fit(m.all.Get(), m.path.Get()) }, func(path, _ []int) { m.path.Set(path) }, nil)
	root := ui.Box()
	// Turned off by the caller, an open menu closes.
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if k.Canvas(p, r).State(root).Disabled && m.open.Peek() {
			ui.Current().Post(func() { m.open.Set(false) })
		}
	})
	return root.Children(func() {
		var b ui.Element
		b = input.Button(k.Msg("start"), func() {
			if m.open.Peek() {
				m.open.Set(false)
				return
			}
			m.show()
		}, input.ButtonOptions{Icon: pixel.Fixed(icon.Gamepad), Label: text})
		b.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || k.Inert().Get() {
				return false
			}
			// It rises from a taskbar, so Up opens it too.
			if !m.open.Peek() {
				if ev.Key != ui.KeyUp {
					return false
				}
				m.show()
				return true
			}
			return m.key(ev.Key)
		})
		m.list(k, b)
	})
}

// show opens the menu on its first row.
func (m *start) show() {
	m.path.Set([]int{0})
	m.open.Set(true)
}

// checkPrograms fails on blank, slashed or twin names.
func checkPrograms(label string, ps []Program) {
	if len(ps) == 0 {
		panic("desk: a START menu level is empty")
	}
	seen, ids := map[string]bool{}, map[string]bool{}
	for _, p := range ps {
		sprite("StartMenu "+p.Name, p.Icon)
		if p.Name == "" || strings.Contains(p.Name, "/") || seen[p.Name] {
			panic(fmt.Sprintf("desk: START menu program %q is blank, slashed or twice", p.Name))
		}
		if ids[p.ID] {
			panic(fmt.Sprintf("desk: StartMenu %q duplicate key %v (keys must be unique)", label, p.ID))
		}
		seen[p.Name], ids[p.ID] = true, true
		if p.Programs != nil {
			checkPrograms(label, p.Programs)
		}
	}
}

// fit is the path trimmed to the programs now given.
func fit(items []Program, path []int) []int {
	path = slices.Clone(path)
	for d, i := range path {
		if i >= len(items) {
			return append(path[:d], len(items)-1)
		}
		if d+1 < len(path) {
			if items = items[i].Programs; items == nil {
				return path[:d+1]
			}
		}
	}
	return path
}

// level is the programs at a depth of the path.
func level(ps []Program, path []int, depth int) []Program {
	for _, i := range path[:depth] {
		ps = ps[i].Programs
	}
	return ps
}

// launch closes the menu and runs the path's program.
func (m *start) launch(path []int) {
	ps := m.all.Peek()
	names := make([]string, len(path))
	for d, i := range path {
		names[d] = level(ps, path, d)[i].Name
	}
	m.open.Set(false)
	m.run(strings.Join(names, "/"))
}

// key walks the deepest level; Right or Enter goes in.
func (m *start) key(key ui.Key) bool {
	path := fit(m.all.Peek(), m.path.Peek())
	d := len(path) - 1
	items := level(m.all.Peek(), path, d)
	enter := key == ui.KeyEnter || key == ui.KeySpace
	switch {
	case key == ui.KeyDown:
		path[d] = (path[d] + 1) % len(items)
	case key == ui.KeyUp:
		path[d] = (path[d] - 1 + len(items)) % len(items)
	case key == ui.KeyLeft:
		if d > 0 {
			path = path[:d]
		}
	case (key == ui.KeyRight || enter) && items[path[d]].Programs != nil:
		path = append(path, 0)
	case enter:
		m.launch(path)
		return true
	default:
		return key == ui.KeyRight
	}
	m.path.Set(path)
	return true
}

// list shows each open level beside its parent row.
func (m *start) list(k pixel.Kit, anchor ui.Element) {
	pixel.PopoverBase(anchor, m.open, func(panel ui.Element) {
		below := ui.NewSignal(false)
		panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if under := panel.Bounds().Y > anchor.Bounds().Y; under != below.Peek() {
				ui.Current().Post(func() { below.Set(under) })
			}
		})
		panel.OnKey(func(ev ui.KeyEvent) bool { return ev.Mods == 0 && m.key(ev.Key) })
		panel.Children(func() {
			// The columns are remade as the open levels change.
			pixel.DynamicOn(func() string {
				path := fit(m.all.Get(), m.path.Get())
				var names []string
				for d := range path {
					for _, p := range level(m.all.Get(), path, d) {
						names = append(names, p.ID)
					}
					names = append(names, "/")
				}
				return fmt.Sprint(below.Get(), path[:len(path)-1], names)
			}, func(string) { m.columns(k, below.Peek()) })
		})
	})
}

// columns makes a framed column for each open level.
func (m *start) columns(k pixel.Kit, below bool) {
	ps := m.all.Peek()
	path := fit(ps, m.path.Peek())
	// Submenus grow away from START, so open rows hold still.
	align := style.End
	if below {
		align = style.Start
	}
	ui.Row().Style(style.Align(align)).Children(func() {
		shift := 0
		for d := range path {
			items := level(ps, path, d)
			col := ui.Column().Style(style.Padding(k.D(3)))
			// A submenu lines up with its parent row.
			if d > 0 && below {
				shift += path[d-1] * rowH
				col.Style(style.Margin(k.D(shift), 0, 0, 0))
			}
			if d > 0 && !below {
				shift += (len(level(ps, path, d-1)) - 1 - path[d-1]) * rowH
				col.Style(style.Margin(0, 0, k.D(shift), 0))
			}
			pixel.Paint(k, col, func(g pixel.Canvas) {
				g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Face)
			}, nil)
			col.Children(func() {
				ui.Row().Children(func() {
					if d == 0 {
						banner(k, len(items))
					}
					ui.Column().Children(func() {
						for i, p := range items {
							m.row(k, p, d, i)
						}
					})
				})
			})
		}
	})
}

// row is one program; hover or click opens a submenu.
func (m *start) row(k pixel.Kit, p Program, d, i int) {
	w := 20 + pixel.Measure(p.Name) + 16
	row := ui.Row().Key(p.ID).Style(style.Height(k.D(rowH)), style.MinWidth(k.D(w))).Role(ui.RoleListItem).Label(p.Name)
	// open lights the row and shows its submenu, if any.
	open := func() {
		path := append(slices.Clone(m.path.Peek()[:d]), i)
		if p.Programs != nil {
			path = append(path, 0)
		}
		m.path.Set(path)
	}
	// Only a pointer that moves lights the row under it.
	row.OnPointerMove(func(float32, float32) {
		path := m.path.Peek()
		shut := len(path) == d+1 && path[d] == i && p.Programs != nil
		if len(path) > d && (path[d] != i || shut) {
			open()
		}
	})
	row.OnClick(func() {
		if len(m.path.Peek()) <= d {
			return
		}
		open()
		if p.Programs == nil {
			m.launch(m.path.Peek())
		}
	})
	pixel.Paint(k, row, func(g pixel.Canvas) {
		ink := pixel.Ink
		if path := m.path.Peek(); len(path) > d && path[d] == i {
			g.Rect(0, 0, g.W, g.H, pixel.Accent)
			ink = pixel.AccentInk
		}
		g.Sprite(2, (g.H-p.Icon.H)/2, p.Icon, 0, ink, 1)
		g.Text(18, 1, p.Name, ink, 1)
		if p.Programs != nil {
			for j := range 4 {
				g.VLine(g.W-8+j, g.H/2-3+j, 7-2*j, ink)
			}
		}
	}, func() { m.path.Get() })
}

// banner is START's dithered side strip.
func banner(k pixel.Kit, rows int) {
	el := ui.Box().Style(style.Width(k.D(10)), style.Height(k.D(rows*rowH))).Role(ui.RoleNone)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for b := range 17 {
			top, foot := b*g.H/17, (b+1)*g.H/17
			g.Dither(0, top, g.W, foot-top, pixel.Accent, pixel.Magic, 16-b)
		}
	}, nil)
}
