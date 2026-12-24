// Package data shows collections: lists, tables, trees, grids.
package data

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var (
	pointer = pixel.MustSprite(`
		#..
		##.
		###
		##.
		#..
	`)
	up = pixel.MustSprite(`
		..#..
		.###.
		#####
	`)
	down = pixel.MustSprite(`
		#####
		.###.
		..#..
	`)
)

// rim is the frame's width in dots.
const rim = 2

// well sinks el, which scrolls high dots, and finishes it.
func well(el ui.Element, high int) ui.Element {
	k := pixel.K()
	pixel.Shell(el).Style(s.Padding(k.D(rim)), s.Height(k.D(high+2*rim)), s.NoShrink(true))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
	})
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		// Rows scroll over the frame: its sides go on top.
		g.Bevel(0, 0, g.W, g.H, pixel.Edge, pixel.Edge)
		g.Bevel(1, 1, g.W-2, g.H-2, pixel.Shade, pixel.Lit)
		g.Finish(g.State(el))
	})
	k.Follow(el, nil)
	return el
}

// need panics on a missing required value.
func need(component, label, what string, v any) {
	if v == nil || pixel.IsNil(v) {
		panic(fmt.Sprintf("data: %s %q requires non-nil %s", component, label, what))
	}
}

// needKey panics on a missing key func.
func needKey(component, label string, key any) {
	if pixel.IsNil(key) {
		panic(fmt.Sprintf("%s requires non-nil key", fmt.Sprintf("data: %s %q", component, label)))
	}
}

// reader reads items, following them in a binding.
func reader[T any, V ui.ListValue[T]](items V) func() []T {
	switch x := any(items).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	}
	return any(items).(interface{ Get() []T }).Get
}

// unique panics on twin keys, naming the component.
func unique[K comparable](component, label string, seen map[K]bool, k K) {
	if seen[k] {
		panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", fmt.Sprintf("data: %s %q", component, label), k))
	}
	seen[k] = true
}
