package data

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ListOptions[T any] struct {
	// Height is in dots, read once; zero means 120.
	Height int
	// OnSubmit hears Enter, or a double click on a row.
	OnSubmit func(item T)
}

// List is a virtual list; the caller gives its width.
func List[L ui.StringValue, T any, K comparable, V ui.ListValue[T]](label L, items V, key func(T) K, chosen *ui.Signal[K], o ListOptions[T], name func(T) string, row func(T)) ui.Element {
	if pixel.IsNil(label) {
		panic(`data: List "" requires non-nil label`)
	}
	title := pixel.Str(label)
	switch {
	case pixel.IsNil(items):
		panic(fmt.Sprintf("data: List %q requires non-nil items", title.Peek()))
	case key == nil:
		panic(fmt.Sprintf("data: List %q requires non-nil key", title.Peek()))
	case chosen == nil:
		panic(fmt.Sprintf("data: List %q requires non-nil chosen", title.Peek()))
	case name == nil:
		panic(fmt.Sprintf("data: List %q requires non-nil name", title.Peek()))
	case row == nil:
		panic(fmt.Sprintf("data: List %q requires non-nil row", title.Peek()))
	}
	k, high := pixel.K(), pixel.Or("List Height", o.Height, 120)
	var l *ui.ListElement[T, K]
	l = pixel.List(items, key, func(it T, r ui.ListRow) {
		// A row under the frame takes no pointer there.
		r.Element().HitTest(func(_, y float32, _ ui.Rect) bool {
			in := l.LayoutBounds()
			return y >= in.Y+k.D(rim) && y < in.Y+in.H-k.D(rim)
		})
		on := ui.NewMemo(r.Selected)
		el := ui.Row().Style(s.Width(s.Fill), s.Padding(k.D(1), k.D(2), k.D(1), k.D(12)))
		// The chosen row is Face: Ink reads on it always.
		el.Draw(func(p *ui.Painter, b ui.Rect) {
			if g := k.Canvas(p, b); on.Peek() {
				g.Rect(0, 0, g.W, g.H, pixel.Face)
				g.Sprite(3, (g.H-pointer.H)/2, pointer, 0, pixel.Accent, 1)
			}
		})
		k.Follow(el, func() { on.Get() })
		el.Children(func() { row(it) })
	}).Select(chosen).SelectionColor(s.Transparent).RowLabel(name).Label(title)
	l.OnActivate(func(it T) {
		if o.OnSubmit != nil {
			o.OnSubmit(it)
		}
	})
	// MyGo passes Enter on while no row is chosen.
	l.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEnter || ev.Mods != 0 {
			return false
		}
		list := peek[T](items)
		return len(list) > 0 && !slices.ContainsFunc(list, func(it T) bool { return key(it) == chosen.Peek() })
	})
	l.OnChange(func() { slog.Debug("8bit: list chose", "label", title.Peek()) })
	return well(l.Element, high)
}

// peek reads items without following them.
func peek[T any, V ui.ListValue[T]](items V) []T {
	switch x := any(items).(type) {
	case []T:
		return x
	case func() []T:
		return ui.Untrack(x)
	}
	return any(items).(interface{ Peek() []T }).Peek()
}
