package data

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SortableOptions struct {
	// Width is in dots; zero means 160.
	Width int
}

// Sortable reorders rows by dragging, or Alt with the arrows.
func Sortable(label string, items *ui.Signal[[]input.Option], o SortableOptions) ui.Element {
	need("Sortable", label, "items signal", items)
	k := pixel.K()
	wide := pixel.Or("Sortable Width", o.Width, 160)
	ui.Effect(func() {
		seen := map[string]bool{}
		for _, it := range items.Get() {
			unique("Sortable", label, seen, it.ID)
		}
	})
	// cur is the cursor row; held while pressed.
	cur, held := ui.NewSignal(0), ui.NewSignal(false)
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleList).Label(label))
	el.Style(s.Width(k.D(wide)), s.Height(func() float32 { return k.D(len(items.Get()) * pixel.LineHeight) }))
	at := func() int { return max(0, min(cur.Peek(), len(items.Peek())-1)) }
	move := func(from, to int) {
		list := items.Peek()
		if to < 0 || to >= len(list) || to == from {
			return
		}
		it := list[from]
		items.Set(slices.Insert(slices.Delete(slices.Clone(list), from, from+1), to, it))
		cur.Set(to)
		slog.Debug("8bit: sorted", "label", label, "from", from, "to", to)
		el.SetChanged()
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		d := map[ui.Key]int{ui.KeyDown: 1, ui.KeyUp: -1}[ev.Key]
		if d == 0 || ev.Mods != 0 && ev.Mods != ui.Alt || len(items.Peek()) == 0 {
			return false
		}
		if ev.Mods == ui.Alt {
			move(at(), at()+d)
		} else {
			cur.Set(max(0, min(at()+d, len(items.Peek())-1)))
		}
		return true
	})
	// A press takes a row; dragging carries it.
	el.OnPointer(func(ev ui.PointerEvent) {
		n := len(items.Peek())
		row := max(0, min(n-1, int(ev.Y/k.Dot())/pixel.LineHeight))
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0 && n > 0:
			cur.Set(row)
			held.Set(true)
		case ev.Kind == ui.PointerMove && held.Peek() && n > 0:
			move(at(), row)
		case ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel:
			held.Set(false)
		}
	})
	el.Description(func() string {
		if list := items.Get(); len(list) > 0 {
			return list[max(0, min(cur.Get(), len(list)-1))].Label
		}
		return ""
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i, it := range items.Peek() {
			y, ink := i*pixel.LineHeight, pixel.Ink
			switch {
			case i == at() && held.Peek():
				g.Rect(0, y, g.W, pixel.LineHeight, pixel.Lit)
				g.HLine(0, y+pixel.LineHeight-1, g.W, pixel.Shade)
			case i == at():
				g.Rect(0, y, g.W, pixel.LineHeight, pixel.Accent)
				ink = pixel.AccentInk
			}
			for d := range 3 {
				g.Rect(4, y+4+d*3, 2, 2, ink)
				g.Rect(7, y+4+d*3, 2, 2, ink)
			}
			g.Text(14, y, it.Label, ink, 1)
		}
		g.Finish(g.State(el))
	}, func() {
		items.Get()
		cur.Get()
		held.Get()
	})
	return el
}
