package pixel

import (
	"fmt"
	"reflect"

	"github.com/egoist/mygo/ui"
)

func Show[V ui.BoolValue](cond V, then func(), otherwise ...func()) {
	if isNil(cond) {
		panic("pixel: Show requires non-nil cond")
	}
	in := Keep()
	// A nil branch shows nothing, as in ui.Show.
	branch := func(fn func()) func() {
		if fn == nil {
			return nil
		}
		return func() { in(fn) }
	}
	var or []func()
	for _, fn := range otherwise {
		or = append(or, branch(fn))
	}
	ui.Show(cond, branch(then), or...)
}

func For[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, row func(T)) {
	switch {
	case isNil(items):
		panic("pixel: For requires non-nil items")
	case key == nil:
		panic("pixel: For requires non-nil key")
	case row == nil:
		panic("pixel: For requires non-nil row")
	}
	in := Keep()
	each := func(it T) { in(func() { row(it) }) }
	var read func() []T
	switch x := any(items).(type) {
	case []T:
		checkKeys(x, key)
		ui.For(x, key, each)
		return
	case func() []T:
		read = x
	case *ui.Signal[[]T]:
		read = x.Get
	case *ui.Memo[[]T]:
		read = x.Get
	case *ui.Async[[]T]:
		read = x.Get
	}
	ui.For(func() []T {
		list := read()
		checkKeys(list, key)
		return list
	}, key, each)
}

// checkKeys panics on twins, which MyGo would drop.
func checkKeys[T any, K comparable](items []T, key func(T) K) {
	type printed string
	ui.Untrack(func() bool {
		seen := make(map[any]bool, len(items))
		for _, it := range items {
			k := key(it)
			id := any(k)
			// MyGo tells keys Go can't compare by their print.
			if v := reflect.ValueOf(id); v.IsValid() && !v.Comparable() {
				id = printed(fmt.Sprintf("%T:%v", k, k))
			}
			if seen[id] {
				panic(fmt.Sprintf("pixel: For duplicate key %v (keys must be unique)", k))
			}
			seen[id] = true
		}
		return true
	})
}

func Dynamic(fn func()) {
	if fn == nil {
		panic("pixel: Dynamic requires non-nil fn")
	}
	in := Keep()
	ui.Dynamic(func() { in(fn) })
}

func DynamicOn[K comparable](key func() K, fn func(K)) {
	switch {
	case key == nil:
		panic("pixel: DynamicOn requires non-nil key")
	case fn == nil:
		panic("pixel: DynamicOn requires non-nil fn")
	}
	in := Keep()
	ui.DynamicOn(key, func(k K) { in(func() { fn(k) }) })
}

func List[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, row func(T, ui.ListRow)) *ui.ListElement[T, K] {
	switch {
	case isNil(items):
		panic("pixel: List requires non-nil items")
	case key == nil:
		panic("pixel: List requires non-nil key")
	case row == nil:
		panic("pixel: List requires non-nil row")
	}
	in := Keep()
	return ui.List(items, key, func(it T, r ui.ListRow) { in(func() { row(it, r) }) })
}

func Overlay(fn func()) {
	if fn == nil {
		panic("pixel: Overlay requires non-nil fn")
	}
	in := Keep()
	ui.Overlay(func() { in(fn) })
}

func PopoverBase(anchor ui.Element, open *ui.Signal[bool], fn func(panel ui.Element), place ...ui.Placement) {
	switch {
	case !anchor.Valid():
		panic("pixel: PopoverBase requires live anchor element")
	case open == nil:
		panic("pixel: PopoverBase requires non-nil open signal")
	case fn == nil:
		panic("pixel: PopoverBase requires non-nil fn")
	}
	in := Keep()
	ui.PopoverBase(anchor, open, func(panel ui.Element) { in(func() { fn(panel) }) }, place...)
}

func DialogBase(open *ui.Signal[bool], fn func(back, panel ui.Element)) {
	switch {
	case open == nil:
		panic("pixel: DialogBase requires non-nil open signal")
	case fn == nil:
		panic("pixel: DialogBase requires non-nil fn")
	}
	in := Keep()
	ui.DialogBase(open, func(back, panel ui.Element) { in(func() { fn(back, panel) }) })
}

// Dismissed drives a dialog; onClose hears only the user's closing.
func Dismissed(open *ui.Signal[bool], onClose func()) *ui.Signal[bool] {
	if open == nil {
		panic("pixel: Dismissed requires non-nil open signal")
	}
	shown := ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if on || !open.Peek() {
			return
		}
		open.Set(false)
		if onClose != nil {
			onClose()
		}
		// The caller refuses by setting open again.
		shown.Set(open.Peek())
	})
	return shown
}
