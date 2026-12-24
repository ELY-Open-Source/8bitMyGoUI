package layout

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type MasonryOptions struct {
	// Columns is zero for 3.
	Columns int
	// Gap is zero for 4.
	Gap int
}

// spot is a column, the dots above, and the height.
type spot struct{ col, y, h int }

// Masonry puts each item into the shortest column.
func Masonry[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, height func(T) int, o MasonryOptions, item func(T)) ui.Element {
	given("Masonry", "", "items", items)
	given("Masonry", "", "key", key)
	given("Masonry", "", "height", height)
	given("Masonry", "", "item", item)
	k, read := pixel.K(), listed[T](items)
	gap := pixel.Or("Masonry Gap", o.Gap, 4)
	n := pixel.Or("Masonry Columns", o.Columns, 3)
	type wall struct {
		order []T
		spots []spot
		tall  int
	}
	laid := ui.NewMemoFunc(func() wall {
		list := read()
		heights := make([]int, len(list))
		for i, it := range list {
			heights[i] = height(it)
		}
		var w wall
		// Column by column, as Tab goes.
		for col, lane := range lanes(heights, n, gap) {
			y := 0
			for _, i := range lane {
				w.order = append(w.order, list[i])
				w.spots = append(w.spots, spot{col, y, heights[i]})
				w.tall = max(w.tall, y+heights[i])
				y += heights[i] + gap
			}
		}
		return w
	}, nil)
	spots := ui.NewMemoFunc(func() map[K]spot {
		at, w := map[K]spot{}, laid.Get()
		for i, it := range w.order {
			at[key(it)] = w.spots[i]
		}
		return at
	}, nil)
	root := ui.Box()
	w := wide(k, root)
	root.Style(s.Width(s.Fill), s.Height(func() float32 { return k.D(laid.Get().tall) }))
	return root.Children(func() {
		pixel.For(func() []T { return laid.Get().order }, key, func(it T) {
			id := key(it)
			at := ui.NewMemo(func() spot { return spots.Get()[id] })
			widths := func() []int { return shares(w.Get()-gap*(n-1), n) }
			ui.Box().Style(s.Position(s.Absolute), s.Overflow(s.Clip),
				s.Left(func() float32 {
					x := at.Get().col * gap
					for _, d := range widths()[:at.Get().col] {
						x += d
					}
					return k.D(x)
				}),
				s.Top(func() float32 { return k.D(at.Get().y) }),
				s.Width(func() float32 { return k.D(widths()[at.Get().col]) }),
				s.Height(func() float32 { return k.D(at.Get().h) }),
			).Children(func() { item(it) })
		})
	})
}

// shares splits total into n whole parts, the first larger.
func shares(total, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = max(0, total/n)
		if i < total%n {
			out[i]++
		}
	}
	return out
}

// lanes deals items into n columns, shortest first.
func lanes(heights []int, n, gap int) [][]int {
	out, tall := make([][]int, n), make([]int, n)
	for i, h := range heights {
		if h <= 0 {
			panic(fmt.Sprintf("layout: Masonry height %d at %d", h, i))
		}
		j := 0
		for k := range tall {
			if tall[k] < tall[j] {
				j = k
			}
		}
		out[j] = append(out[j], i)
		tall[j] += h + gap
	}
	return out
}
