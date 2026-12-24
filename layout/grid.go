package layout

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type GridLines uint8

const (
	NoLines GridLines = iota
	SolidLines
	DottedLines
)

type GridOptions struct {
	// Columns follows; nil or zero is 2.
	Columns func() int
	// Pad is around each cell's content; zero means 4.
	Pad   int
	Lines GridLines
}

// Grid lays items in equal columns, lines between them.
func Grid[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, o GridOptions, cell func(T)) ui.Element {
	given("Grid", "", "items", items)
	given("Grid", "", "key", key)
	given("Grid", "", "cell", cell)
	k, count := pixel.K(), pixel.Flag(o.Columns)
	cols := ui.NewMemo(func() int { return pixel.Or("Grid Columns", count.Get(), 2) })
	pad := pixel.Or("Grid Pad", o.Pad, 4)
	if o.Lines > DottedLines {
		panic(fmt.Sprintf("layout: unknown grid lines %d", o.Lines))
	}
	read, grid := listed[T](items), ui.Box()
	w := wide(k, grid)
	places := ui.NewMemoFunc(func() map[K]int {
		at := map[K]int{}
		for i, it := range read() {
			at[key(it)] = i
		}
		return at
	}, nil)
	grid.Style(s.Width(s.Fill), s.Columns(func() s.TrackList {
		tracks := make([]s.Track, cols.Get())
		for i, d := range shares(w.Get(), cols.Get()) {
			tracks[i] = s.Fixed(k.D(d))
		}
		return s.Tracks(tracks...)
	}))
	return grid.Children(func() {
		pixel.For(items, key, func(it T) {
			id := key(it)
			el := ui.Box().Style(s.Padding(k.D(pad)))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				at := places.Peek()
				right, below := edges(at[id], len(at), cols.Peek())
				line := func(x, y, w, h int) {
					if o.Lines == DottedLines {
						g.Checker(x, y, w, h, pixel.Edge)
					} else if o.Lines == SolidLines {
						g.Rect(x, y, w, h, pixel.Edge)
					}
				}
				if right {
					line(g.W-1, 0, 1, g.H)
				}
				if below {
					line(0, g.H-1, g.W, 1)
				}
			}, func() { places.Get(); cols.Get() })
			el.Children(func() { cell(it) })
		})
	})
}

// edges reports neighbors right of and below cell i.
func edges(i, n, cols int) (right, below bool) {
	return i%cols != cols-1 && i != n-1, i < (n-1)/cols*cols
}
