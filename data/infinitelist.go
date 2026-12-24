package data

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type InfiniteListOptions struct {
	// Height is in dots; zero means 120.
	Height int
	// Done hides the LOADING row: there is no more.
	Done func() bool
}

// moreRow is an item, or the LOADING row after n.
type moreRow[T any] struct {
	item T
	more bool
	n    int
}

type moreKey[K comparable] struct {
	key  K
	more bool
	n    int
}

// InfiniteList asks for more when its LOADING row shows.
func InfiniteList[T any, K comparable, V ui.ListValue[T]](label string, items V, key func(T) K, onMore func(), o InfiniteListOptions, row func(T)) ui.Element {
	need("InfiniteList", label, "items", items)
	needKey("InfiniteList", label, key)
	need("InfiniteList", label, "onMore", onMore)
	need("InfiniteList", label, "row", row)
	k, c, all, done := pixel.K(), ui.Current(), reader[T](items), pixel.Flag(o.Done)
	high := pixel.Or("InfiniteList Height", o.Height, 120)
	rows := ui.NewMemoFunc(func() []moreRow[T] {
		list, seen := all(), map[K]bool{}
		out := make([]moreRow[T], 0, len(list)+1)
		for _, it := range list {
			unique("InfiniteList", label, seen, key(it))
			out = append(out, moreRow[T]{item: it})
		}
		if !done.Get() {
			out = append(out, moreRow[T]{more: true, n: len(list)})
		}
		return out
	}, nil)
	id := func(r moreRow[T]) moreKey[K] {
		if r.more {
			return moreKey[K]{more: true, n: r.n}
		}
		return moreKey[K]{key: key(r.item)}
	}
	asked := -1
	l := pixel.List(rows, id, func(r moreRow[T], _ ui.ListRow) {
		if !r.more {
			ui.Box().Style(s.Padding(0, k.D(3))).Children(func() { row(r.item) })
			return
		}
		// Built as it nears the view: ask once per length.
		c.Post(func() {
			if asked != r.n {
				asked = r.n
				slog.Debug("8bit: list wants more", "label", label, "rows", r.n)
				onMore()
			}
		})
		ui.Row().Style(s.Gap(k.D(4)), s.Padding(k.D(2), k.D(9)), s.Align(s.Center)).Children(func() {
			feedback.DotsLoader(k.Msg("loading"), feedback.DotsLoaderOptions{})
			pixel.Text(k.Msg("loading"), pixel.TextOptions{Slot: pixel.Faint})
		})
	})
	l.Focusable().Label(label)
	return well(l.Element, high)
}
