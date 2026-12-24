package pixel

import (
	"fmt"
	"reflect"

	"github.com/egoist/mygo/ui"
)

func Show[V ui.BoolValue](cond V, then func(), otherwise ...func()) {
	if IsNil(cond) {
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
	case IsNil(items):
		panic("pixel: For requires non-nil items")
	case key == nil:
		panic("pixel: For requires non-nil key")
	case row == nil:
		panic("pixel: For requires non-nil row")
	}
	in := Keep()
	each := func(it T) { in(func() { row(it) }) }
	if read := checked("For", items, key); read != nil {
		ui.For(read, key, each)
		return
	}
	ui.For(items, key, each)
}

// checked reads items and checks keys; nil for a slice.
func checked[T any, K comparable, V ui.ListValue[T]](name string, items V, key func(T) K) func() []T {
	var read func() []T
	switch x := any(items).(type) {
	case []T:
		checkKeys(name, x, key)
		return nil
	case func() []T:
		read = x
	case *ui.Signal[[]T]:
		read = x.Get
	case *ui.Memo[[]T]:
		read = x.Get
	case *ui.Async[[]T]:
		read = x.Get
	}
	return func() []T {
		list := read()
		checkKeys(name, list, key)
		return list
	}
}

// checkKeys panics on twins and on keys no lookup finds.
func checkKeys[T any, K comparable](name string, items []T, key func(T) K) {
	ui.Untrack(func() bool {
		seen := make(map[any]bool, len(items))
		for _, it := range items {
			k := key(it)
			checkKey(name, k)
			if seen[k] {
				panic(fmt.Sprintf("pixel: %s duplicate key %v (keys must be unique)", name, k))
			}
			seen[k] = true
		}
		return true
	})
}

// checkKey panics on a key that equals nothing, itself included.
func checkKey(name string, k any) {
	// On a slice in an any, != itself would panic.
	if v := reflect.ValueOf(k); v.IsValid() && !v.Comparable() || k != k {
		panic(fmt.Sprintf("pixel: %s invalid key %v (key must equal itself)", name, k))
	}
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
	// MyGo compares such keys by their print: views would stay.
	ui.DynamicOn(func() K {
		k := key()
		checkKey("DynamicOn", k)
		return k
	}, func(k K) { in(func() { fn(k) }) })
}

func List[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, row func(T, ui.ListRow)) *ui.ListElement[T, K] {
	switch {
	case IsNil(items):
		panic("pixel: List requires non-nil items")
	case key == nil:
		panic("pixel: List requires non-nil key")
	case row == nil:
		panic("pixel: List requires non-nil row")
	}
	in := Keep()
	each := func(it T, r ui.ListRow) { in(func() { row(it, r) }) }
	var l *ui.ListElement[T, K]
	if read := checked("List", items, key); read != nil {
		l = ui.List(read, key, each)
	} else {
		l = ui.List(items, key, each)
	}
	gather(l.Element)
	return l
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

// making gathers a dialog's controls while its body runs.
var making *[]ui.Element

// DialogBase ignores the key that opened it while it repeats.
func DialogBase(open *ui.Signal[bool], fn func(back, panel ui.Element)) {
	switch {
	case open == nil:
		panic("pixel: DialogBase requires non-nil open signal")
	case fn == nil:
		panic("pixel: DialogBase requires non-nil fn")
	}
	in := Keep()
	ui.DialogBase(open, func(back, panel ui.Element) {
		els, outer := []ui.Element{panel}, making
		making = &els
		defer func() { making = outer }()
		in(func() { fn(back, panel) })
		ignoreHeld(els)
	})
}

// gather puts el under the unfinished dialog's guard.
func gather(el ui.Element) {
	if making != nil {
		*making = append(*making, el)
	}
}

// ignoreHeld drops a key's repeats until it is pressed anew.
func ignoreHeld(els []ui.Element) {
	fresh := map[ui.Key]bool{}
	for _, el := range els {
		// Added last, it hears keys before the control does.
		el.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyUnknown {
				return false
			}
			if !ev.Repeat {
				fresh[ev.Key] = true
			}
			return !fresh[ev.Key]
		})
	}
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
