package data

import (
	"log/slog"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type GridViewOptions[T any] struct {
	// CellWidth and CellHeight are each item's dots; zeros mean 48.
	CellWidth, CellHeight int
	// Height is the view's in dots; zero means 140.
	Height int
	// OnSubmit hears Enter, or a double click on an item.
	OnSubmit func(item T)
}

// GridView is a virtual grid framing its chosen item.
func GridView[T any, K comparable, V ui.ListValue[T]](label string, items V, key func(T) K, selected *ui.Signal[K], o GridViewOptions[T], item func(T)) ui.Element {
	need("GridView", label, "items", items)
	needKey("GridView", label, key)
	need("GridView", label, "selected signal", selected)
	need("GridView", label, "item", item)
	k, all := pixel.K(), reader[T](items)
	cw, ch := pixel.Or("GridView CellWidth", o.CellWidth, 48), pixel.Or("GridView CellHeight", o.CellHeight, 48)
	high := pixel.Or("GridView Height", o.Height, 140)
	checked := ui.NewMemoFunc(func() []T {
		list, seen := all(), map[K]bool{}
		for _, it := range list {
			unique("GridView", label, seen, key(it))
		}
		return list
	}, nil)
	at := ui.NewMemo(func() int {
		v := selected.Get()
		return slices.IndexFunc(checked.Get(), func(it T) bool { return key(it) == v })
	})
	box := ui.Box().Focusable().Role(ui.RoleGroup).Label(label).Style(s.Width(s.Fill))
	width := box.Size()
	cols := ui.NewMemo(func() int { return max(1, (int(width.Get().Width/k.Dot())-2*rim)/cw) })
	var l *ui.ListElement[int, int]
	choose := func(i int) {
		list := ui.Untrack(checked.Get)
		if i < 0 || i >= len(list) || i == ui.Untrack(at.Get) {
			return
		}
		selected.Set(key(list[i]))
		l.ScrollTo(i/ui.Untrack(cols.Get), 0)
		slog.Debug("8bit: grid view", "label", label, "item", i, "submitted", false)
		box.SetChanged()
	}
	submit := func() {
		list, i := ui.Untrack(checked.Get), ui.Untrack(at.Get)
		if i < 0 {
			return
		}
		slog.Debug("8bit: grid view", "label", label, "item", i, "submitted", true)
		if o.OnSubmit != nil {
			o.OnSubmit(list[i])
		}
	}
	box.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		old, n, per := ui.Untrack(at.Get), len(ui.Untrack(checked.Get)), ui.Untrack(cols.Get)
		switch ev.Key {
		case ui.KeyLeft:
			choose(old - 1)
		case ui.KeyRight:
			choose(old + 1)
		case ui.KeyUp:
			choose(old - per)
		case ui.KeyDown:
			choose(old + per)
		case ui.KeyHome:
			choose(0)
		case ui.KeyEnd:
			choose(n - 1)
		case ui.KeyEnter:
			submit()
		default:
			return false
		}
		return true
	})
	box.Children(func() {
		// Rows are places, so their numbers are their keys.
		rows := ui.NewMemoFunc(func() []int {
			per := cols.Get()
			out := make([]int, (len(checked.Get())+per-1)/per)
			for i := range out {
				out[i] = i
			}
			return out
		}, nil)
		l = pixel.List(rows, func(r int) int { return r }, func(r int, _ ui.ListRow) {
			row := ui.Row()
			row.Children(func() {
				cells := ui.NewMemoFunc(func() []T {
					list, per := checked.Get(), cols.Get()
					return list[min(r*per, len(list)):min((r+1)*per, len(list))]
				}, nil)
				pixel.For(cells, key, func(it T) {
					on := ui.NewMemo(func() bool { return selected.Get() == key(it) })
					index := func() int {
						return slices.IndexFunc(ui.Untrack(checked.Get), func(x T) bool { return key(x) == key(it) })
					}
					cell := ui.Box().Style(s.Width(k.D(cw)), s.Height(k.D(ch)))
					cell.OnClick(func() { choose(index()) })
					cell.OnPointer(func(ev ui.PointerEvent) {
						if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
							choose(index())
							submit()
						}
					})
					pixel.Paint(k, cell, func(g pixel.Canvas) {
						if on.Peek() {
							g.Rect(0, 0, g.W, 2, pixel.Accent)
							g.Rect(0, g.H-2, g.W, 2, pixel.Accent)
							g.Rect(0, 0, 2, g.H, pixel.Accent)
							g.Rect(g.W-2, 0, 2, g.H, pixel.Accent)
						}
					}, func() { on.Get() })
					cell.Children(func() { item(it) })
				})
			})
		})
		l.Style(s.Width(func() float32 { return k.D(cols.Get() * cw) }), s.Height(k.D(high)))
	})
	box.Description(func() string {
		if i := at.Get(); i >= 0 {
			return strconv.Itoa(i+1) + "/" + strconv.Itoa(len(checked.Get()))
		}
		return ""
	})
	return well(box, high)
}
