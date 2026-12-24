package navigation

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// needs panics unless ok, naming what the component lacks.
func needs(name, label string, ok bool, what string) {
	if !ok {
		panic(fmt.Sprintf("navigation: %s %q requires %s", name, label, what))
	}
}

// listed follows items and panics on twin IDs.
func listed[T any, V ui.ListValue[T]](name, label string, items V, id func(T) string) *ui.Memo[[]T] {
	needs(name, label, !pixel.IsNil(items), "non-nil items")
	var read func() []T
	switch x := any(items).(type) {
	case []T:
		read = func() []T { return x }
	case func() []T:
		read = x
	case *ui.Signal[[]T]:
		read = x.Get
	case *ui.Memo[[]T]:
		read = x.Get
	case *ui.Async[[]T]:
		read = x.Get
	}
	return ui.NewMemoFunc(func() []T {
		all := read()
		unique(name, label, all, id)
		return slices.Clone(all)
	}, nil)
}

// unique panics on twin IDs.
func unique[T any](name, label string, all []T, id func(T) string) {
	seen := map[string]bool{}
	for _, it := range all {
		key := id(it)
		if seen[key] {
			panic(fmt.Sprintf("navigation: %s %q duplicate key %v (keys must be unique)", name, label, key))
		}
		seen[key] = true
	}
}

// place is id's index in all, or -1.
func place[T any](all []T, id string, key func(T) string) int {
	return slices.IndexFunc(all, func(it T) bool { return key(it) == id })
}

// each makes a row per ID, whose item follows.
func each[T comparable](all func() []T, key func(T) string, row func(id string, it *ui.Memo[T])) {
	pixel.For(func() []string {
		var ids []string
		for _, it := range all() {
			ids = append(ids, key(it))
		}
		return ids
	}, func(id string) string { return id }, func(id string) {
		row(id, ui.NewMemo(func() (v T) {
			list := all()
			if i := place(list, id, key); i >= 0 {
				v = list[i]
			}
			return v
		}))
	})
}

func optionID(o option) string { return o.ID }
