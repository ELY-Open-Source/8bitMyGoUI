// Package game is an RPG's HUD, menus and screens.
package game

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// tag writes s from ink top y, micro if possible.
func tag(g pixel.Canvas, x, y int, s string, ink pixel.Slot) {
	if pixel.MicroOK(s) {
		g.Micro(x, y, s, ink, 1)
		return
	}
	g.Text(x, y-3, s, ink, 1)
}

// tagW is s's width as tag writes it.
func tagW(s string) int {
	if pixel.MicroOK(s) {
		return pixel.MicroWidth(s)
	}
	return pixel.Measure(s)
}

// tagH is s's ink height; font ink spans rows 3–14.
func tagH(s string) int {
	if pixel.MicroOK(s) {
		return pixel.MicroHeight
	}
	return 12
}

// meter frames a bar, fills part and returns its end.
func meter(g pixel.Canvas, x, y, w, h int, part float64, ink pixel.Slot) int {
	g.Frame(x, y, w, h, pixel.Sunken, pixel.Well)
	fill := int(part * float64(w-4))
	g.Rect(x+2, y+2, fill, h-4, ink)
	return x + 2 + fill
}

// amount checks v of most, as hit points are.
func amount(name string, v, most int) {
	if most <= 0 || v < 0 || v > most {
		panic(fmt.Sprintf("game: %s %d of %d", name, v, most))
	}
}

// ratio prints "v/most".
func ratio(v, most int) string { return strconv.Itoa(v) + "/" + strconv.Itoa(most) }

// fits fails when a bar is narrower than its labels.
func fits(name string, w int, text, value string) {
	if need := tagW(text) + 4 + tagW(value); w < need {
		panic(fmt.Sprintf("game: %s Width %d is under the %d its labels need", name, w, need))
	}
}

// headH is the label row's height above a HUD bar.
func headH(text string) int { return tagH(text) + 2 }

// head writes a label left and a micro value right.
func head(g pixel.Canvas, w int, text, value string) {
	tag(g, 0, 0, text, pixel.Ink)
	g.Micro(w-pixel.MicroWidth(value), headH(text)-2-pixel.MicroHeight, value, pixel.Ink, 1)
}

// nearest is the next spot toward dx, dy, or from.
func nearest(spots []Spot, from, dx, dy int) int {
	best, score := from, 0
	for i, s := range spots {
		ahead := (s.X-spots[from].X)*dx + (s.Y-spots[from].Y)*dy
		aside := abs((s.X-spots[from].X)*dy) + abs((s.Y-spots[from].Y)*dx)
		if ahead <= 0 {
			continue
		}
		// Straight ahead beats near but off to the side.
		if d := ahead + 2*aside; best == from || d < score {
			best, score = i, d
		}
	}
	return best
}

// arrowTo is the next spot the arrow key names.
func arrowTo(spots []Spot, from int, key ui.Key) (int, bool) {
	switch key {
	case ui.KeyLeft:
		return nearest(spots, from, -1, 0), true
	case ui.KeyRight:
		return nearest(spots, from, 1, 0), true
	case ui.KeyUp:
		return nearest(spots, from, 0, -1), true
	case ui.KeyDown:
		return nearest(spots, from, 0, 1), true
	}
	return from, false
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// need panics on a required value the caller left out.
func need(name, label, what string, v any) {
	if v == nil || pixel.IsNil(v) {
		if label != "" {
			name = fmt.Sprintf("%s %q", name, label)
		}
		panic(fmt.Sprintf("game: %s requires %s", name, what))
	}
}

// reader reads any list value.
func reader[T any, V ui.ListValue[T]](name, label string, items V) func() []T {
	need(name, label, "non-nil items", items)
	switch x := any(items).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	case *ui.Signal[[]T]:
		return x.Get
	case *ui.Memo[[]T]:
		return x.Get
	case *ui.Async[[]T]:
		return x.Get
	}
	return reflect.ValueOf(items).Convert(reflect.TypeFor[func() []T]()).Interface().(func() []T)
}

// followed is read's list, checked and copied each change.
func followed[T any](read func() []T, check func([]T)) *ui.Memo[[]T] {
	return ui.NewMemoFunc(func() []T {
		all := read()
		check(all)
		return slices.Clone(all)
	}, nil)
}

// unique panics on twin IDs.
func unique[T any](name, label string, all []T, id func(T) string) {
	seen := map[string]bool{}
	for _, it := range all {
		if seen[id(it)] {
			panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", fmt.Sprintf("game: %s %q", name, label), id(it)))
		}
		seen[id(it)] = true
	}
}

// place is id's index, or -1.
func place[T any](all []T, id string, key func(T) string) int {
	return slices.IndexFunc(all, func(it T) bool { return key(it) == id })
}

// cursor follows selected as an index for a pixel.Pad.
func cursor[T any](all *ui.Memo[[]T], key func(T) string, selected *ui.Signal[string], bad func(at, n int)) (func() int, *ui.Signal[int]) {
	at := func() int {
		list := all.Get()
		i := place(list, selected.Get(), key)
		if i < 0 && len(list) > 0 {
			bad(i, len(list))
		}
		return i
	}
	cur := ui.NewSignal(ui.Untrack(at))
	ui.Watch(at, func(i, _ int) { cur.Set(i) })
	return at, cur
}

// sized follows a size in dots.
func sized(k pixel.Kit, el ui.Element, w, h func() int) ui.Element {
	return el.Style(style.Width(func() float32 { return k.D(w()) }), style.Height(func() float32 { return k.D(h()) }))
}

// since counts frames of fps after at, up to end.
func since(g pixel.Canvas, at time.Time, fps, end int) int {
	n := int(min(max(0, g.Now().Sub(at))/(time.Second/time.Duration(fps)), time.Duration(end)))
	if n < end {
		g.Busy(fps)
	}
	return n
}

// after turns true once d passed since at.
func after(at *ui.Signal[time.Time], d func() time.Duration) *ui.Memo[bool] {
	now := pixel.At(func(time.Time) time.Time { return at.Get().Add(d()) })
	return ui.NewMemo(func() bool { return !now.Get().Before(at.Get().Add(d())) })
}
