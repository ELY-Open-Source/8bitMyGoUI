// Package account holds settings, sign-in and player screens.
package account

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// players are the arcade colors of P1 to P4.
var players = [4]pixel.Slot{pixel.Bad, pixel.Info, pixel.Good, pixel.Warn}

// choice panics unless *i points into n choices.
func choice(name string, i *int, n int) {
	if n == 0 || *i < 0 || *i >= n {
		panic(fmt.Sprintf("account: %s choice %d of %d", name, *i, n))
	}
}

// watchChoice checks a followed choice; a list may empty later.
func watchChoice(name string, at func() (i, n int)) {
	first := true
	ui.Watch(func() [2]int {
		i, n := at()
		return [2]int{i, n}
	}, func(v, _ [2]int) {
		if first || v[1] > 0 {
			choice(name, &v[0], v[1])
		}
		first = false
	})
}

// need panics on a missing required value.
func need(component, label, what string, v any) {
	if pixel.IsNil(v) {
		panic(fmt.Sprintf("account: %s %q requires non-nil %s", component, label, what))
	}
}

// listed reads a followed list and checks its IDs.
func listed[T comparable, V ui.ListValue[T]](component, label, what string, items V, id func(T) string, twin string) *ui.Memo[[]T] {
	if v := reflect.ValueOf(items); v.Kind() != reflect.Slice {
		need(component, label, what, items)
	}
	var read func() []T
	switch x := any(items).(type) {
	case []T:
		read = func() []T { return x }
	case func() []T:
		read = x
	case interface{ Get() []T }:
		read = x.Get
	}
	return ui.NewMemoFunc(func() []T {
		all, seen := read(), map[string]bool{}
		for _, it := range all {
			if seen[id(it)] {
				panic(fmt.Sprintf(twin, id(it)))
			}
			seen[id(it)] = true
		}
		return all
	}, slices.Equal[[]T])
}

// words is a message split on spaces, as option names.
func words(k pixel.Kit, key string) []string { return strings.Fields(k.Msg(key)) }

// caption is a line of micro text named for readers.
func caption(k pixel.Kit, s *ui.Memo[string], slot pixel.Slot) ui.Element {
	el := ui.Box().Style(style.Width(func() float32 { return k.D(pixel.MicroWidth(s.Get())) }), style.Height(k.D(5))).Role(ui.RoleText).Label(s)
	pixel.Paint(k, el, func(g pixel.Canvas) { g.Micro(0, 0, s.Peek(), slot, 1) }, func() { s.Get() })
	return el
}

// mark draws s unnamed, beside the control that names it.
func mark(k pixel.Kit, s string, slot pixel.Slot, w int) ui.Element {
	el := ui.Box().Style(style.Width(k.D(max(w, pixel.Measure(s)))), style.Height(k.D(pixel.LineHeight)))
	pixel.Paint(k, el, func(g pixel.Canvas) { g.Text(0, 0, s, slot, 1) }, nil)
	return el
}
