package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// picture draws w×h dots, told in words; reads repaints it.
func picture[L, T ui.StringValue](text L, w, h int, told T, draw func(g pixel.Canvas), reads func()) ui.Element {
	k := pixel.K()
	e := ui.Box().Style(s.Size(k.D(w), s.Length(k.D(h)))).Role(ui.RoleImage).Label(text).Description(told)
	pixel.Paint(k, e, draw, reads)
	return e
}

// wide is a width that follows n, in dots.
func wide(n func() int) s.Attr {
	k := pixel.K()
	return s.Width(func() float32 { return k.D(n()) })
}

// given panics on a nil func, signal or memo.
func given(name, text, what string, v any) {
	if pixel.IsNil(v) {
		panic(fmt.Sprintf("chart: %s %q requires non-nil %s", name, text, what))
	}
}

// checkSlot panics on a slot outside the palette.
func checkSlot(name, text string, s pixel.Slot) {
	if s >= pixel.Slots {
		panic(fmt.Sprintf("chart: %s %q invalid slot %d (0 to 15)", name, text, s))
	}
}

func checkSeries(name, text string, series []Series) {
	for _, s := range series {
		checkSlot(name, text, s.Slot)
	}
}

func checkSlices(name, text string, slices []Slice) {
	for _, s := range slices {
		checkSlot(name, text, s.Slot)
	}
}

// list reads any list, for memos.
func list[T any, V ui.ListValue[T]](v V) func() []T {
	switch x := any(v).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	}
	return any(v).(interface{ Get() []T }).Get
}

// spot is where the pointer hovers in the window.
type spot struct {
	x, y float32
	over bool
}

// hover keeps at on the pointer while over e.
func hover(e ui.Element, at *ui.Signal[spot]) ui.Element {
	follow := func(x, y float32) {
		b := e.LayoutBounds()
		at.Set(spot{b.X + x, b.Y + y, true})
	}
	return e.Children(func() {
		// A layer takes the pointer, so e offers no press.
		layer := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0))
		layer.AccessHidden(true).OnPointerMove(follow)
		// A press sends its moves here and keeps its click.
		layer.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerMove {
				follow(ev.X, ev.Y)
			}
		})
		layer.OnHover(func(in bool) {
			if !in {
				at.Set(spot{})
			}
		})
	})
}

// dot is e's dot under the spot, wherever e moved.
func (p spot) dot(e ui.Element, k pixel.Kit) (x, y int, over bool) {
	b := e.LayoutBounds()
	over = p.over && b.Contains(ui.Point{X: p.x, Y: p.y})
	return int((p.x - b.X) / k.Dot()), int((p.y - b.Y) / k.Dot()), over
}
