package pixel_test

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// panics fails unless fn panics with just want.
func panics(t *testing.T, want string, fn func()) {
	t.Helper()
	if r := caught(fn); r != any(want) {
		t.Errorf("panic %v, want %q", r, want)
	}
}

// caught is what fn panics with.
func caught(fn func()) (r any) {
	defer func() { r = recover() }()
	fn()
	return nil
}

func itself(i int) int { return i }

// rowOf labels a row by its item.
func rowOf(v int) { ui.Box().Label(fmt.Sprint(v)).Style(s.Size(9, 9)) }

func TestShowTakesANilBranch(t *testing.T) {
	yes, no := func() { ui.Box().Label("yes") }, func() { ui.Box().Label("no") }
	for _, c := range []struct {
		name    string
		then    func()
		or      []func()
		on, off string
	}{
		{"nil then", nil, []func(){no}, "", "no"},
		{"nil then alone", nil, nil, "", ""},
		{"nil otherwise", yes, []func(){nil}, "yes", ""},
	} {
		sig := ui.NewSignal(true)
		follows := uitest.Open(t, 50, 50, uitest.Options{}, func() { pixel.Show(sig, c.then, c.or...) })
		for _, on := range []bool{true, false, true} {
			want := c.off
			if on {
				want = c.on
			}
			uitest.Set(follows, sig, on)
			fixed := uitest.Open(t, 50, 50, uitest.Options{}, func() { pixel.Show(on, c.then, c.or...) })
			for kind, w := range map[string]*uitest.Window{"signal": follows, "bool": fixed} {
				if w.Shows("yes") != (want == "yes") || w.Shows("no") != (want == "no") {
					t.Errorf("%s, %s %v: yes %v, no %v, want %q", c.name, kind, on, w.Shows("yes"), w.Shows("no"), want)
				}
			}
		}
	}
}

const twins = "pixel: For duplicate key 2 (keys must be unique)"

func TestListPanicsOnTwins(t *testing.T) {
	const twins = "pixel: List duplicate key 2 (keys must be unique)"
	row := func(i int, _ ui.ListRow) { rowOf(i) }
	fixed := func(list []int) {
		uitest.Open(t, 50, 50, uitest.Options{}, func() { pixel.List(list, itself, row) })
	}
	fixed([]int{1, 2, 3})
	panics(t, twins, func() { fixed([]int{2, 1, 2}) })
	for name, show := range map[string]func(items *ui.Signal[[]int]){
		"signal": func(items *ui.Signal[[]int]) { pixel.List(items, itself, row) },
		"func":   func(items *ui.Signal[[]int]) { pixel.List(items.Get, itself, row) },
		"memo":   func(items *ui.Signal[[]int]) { pixel.List(ui.NewMemoFunc(items.Get, nil), itself, row) },
		"async": func(items *ui.Signal[[]int]) {
			list, source := ui.NewAsyncSource[[]int]()
			source.Resolve(items.Peek())
			ui.WatchFunc(items.Get, func(v, _ []int) { source.Resolve(v) }, nil)
			pixel.List(list, itself, row)
		},
	} {
		open := func(list ...int) (*uitest.Window, *ui.Signal[[]int]) {
			items := ui.NewSignalFunc(list, nil)
			return uitest.Open(t, 50, 50, uitest.Options{}, func() { show(items) }), items
		}
		panics(t, twins, func() { open(1, 2, 2) })
		w, items := open(1, 2)
		panics(t, twins, func() { uitest.Set(w, items, []int{2, 3, 2}) })
		uitest.Set(w, items, []int{3, 2})
		if w.Shows("1") || !w.Shows("2") || !w.Shows("3") {
			t.Errorf("%s: rows %q after the twins went", name, w.Texts())
		}
	}
}

func TestForPanicsOnTwins(t *testing.T) {
	fixed := func(list []int) {
		uitest.Open(t, 50, 50, uitest.Options{}, func() { pixel.For(list, itself, rowOf) })
	}
	fixed([]int{1, 2, 3})
	panics(t, twins, func() { fixed([]int{2, 1, 2}) })
	for name, show := range map[string]func(items *ui.Signal[[]int]){
		"signal": func(items *ui.Signal[[]int]) { pixel.For(items, itself, rowOf) },
		"func":   func(items *ui.Signal[[]int]) { pixel.For(items.Get, itself, rowOf) },
		"memo":   func(items *ui.Signal[[]int]) { pixel.For(ui.NewMemoFunc(items.Get, nil), itself, rowOf) },
	} {
		open := func(list ...int) (*uitest.Window, *ui.Signal[[]int]) {
			items := ui.NewSignalFunc(list, nil)
			return uitest.Open(t, 50, 50, uitest.Options{}, func() { show(items) }), items
		}
		panics(t, twins, func() { open(1, 2, 2) })
		w, items := open(1, 2)
		panics(t, twins, func() { uitest.Set(w, items, []int{2, 3, 2}) })
		uitest.Set(w, items, []int{3, 2})
		if w.Shows("1") || !w.Shows("2") || !w.Shows("3") {
			t.Errorf("%s: rows %q after the twins went", name, w.Texts())
		}
	}
}

func TestForPanicsOnFetchedTwins(t *testing.T) {
	var source *ui.AsyncSource[[]int]
	w := uitest.Open(t, 50, 50, uitest.Options{}, func() {
		var list *ui.Async[[]int]
		list, source = ui.NewAsyncSource[[]int]()
		source.Resolve([]int{1, 2})
		pixel.For(list, itself, rowOf)
	})
	if !w.Shows("1") || !w.Shows("2") {
		t.Fatalf("rows %q", w.Texts())
	}
	panics(t, twins, func() { source.Resolve([]int{2, 2}); w.Frame() })
	source.Resolve([]int{3})
	w.Frame()
	if w.Shows("1") || !w.Shows("3") {
		t.Fatalf("rows %q after the twins went", w.Texts())
	}
}

func TestForReadsItsListOnce(t *testing.T) {
	n, base, reads, rows := ui.NewSignal(2), ui.NewSignal(0), 0, 0
	w := uitest.Open(t, 50, 50, uitest.Options{}, func() {
		pixel.For(func() []int {
			reads++
			return make([]int, min(n.Get(), 1))
		}, func(i int) int { return i + base.Get() }, func(int) { rows++ })
	})
	if reads != 1 || rows != 1 {
		t.Fatalf("made with %d reads and %d rows", reads, rows)
	}
	uitest.Set(w, n, 3)
	uitest.Set(w, base, 1)
	if reads != 2 || rows != 1 {
		t.Fatalf("one change: %d reads and %d rows", reads, rows)
	}
}

func TestKeysUnequalToThemselvesPanic(t *testing.T) {
	type spot struct{ x, y float64 }
	alone := func(v float64) any { return v }
	inside := func(v float64) any { return spot{1, v} }
	for _, c := range []struct {
		name, print string
		key         func(float64) any
	}{{"alone", "NaN", alone}, {"in a struct", "{1 NaN}", inside}} {
		for name, show := range map[string]func(items *ui.Signal[[]float64], fixed bool){
			"For": func(items *ui.Signal[[]float64], fixed bool) {
				row := func(v float64) { ui.Box().Label(fmt.Sprint(v)) }
				if fixed {
					pixel.For(items.Peek(), c.key, row)
					return
				}
				pixel.For(items, c.key, row)
			},
			"List": func(items *ui.Signal[[]float64], fixed bool) {
				row := func(v float64, _ ui.ListRow) { ui.Box().Label(fmt.Sprint(v)).Style(s.Size(9, 9)) }
				if fixed {
					pixel.List(items.Peek(), c.key, row)
					return
				}
				pixel.List(items, c.key, row)
			},
		} {
			want := fmt.Sprintf("pixel: %s invalid key %s (key must equal itself)", name, c.print)
			for _, fixed := range []bool{true, false} {
				panics(t, want, func() {
					bad := ui.NewSignalFunc([]float64{1, math.NaN()}, nil)
					uitest.Open(t, 50, 50, uitest.Options{}, func() { show(bad, fixed) })
				})
			}
			items := ui.NewSignalFunc([]float64{1, 2}, nil)
			w := uitest.Open(t, 50, 50, uitest.Options{}, func() { show(items, false) })
			panics(t, want, func() { uitest.Set(w, items, []float64{math.NaN(), 2}) })
			if uitest.Set(w, items, []float64{3, 2}); w.Shows("1") || !w.Shows("3") {
				t.Errorf("%s, %s: rows %q after the bad key went", name, c.name, w.Texts())
			}
		}
	}
}

func TestForTellsKeysApart(t *testing.T) {
	type spot struct{ at any }
	made := 0
	show := func(items ...any) {
		made = 0
		uitest.Open(t, 50, 50, uitest.Options{}, func() { pixel.For(items, func(v any) any { return v }, func(any) { made++ }) })
	}
	if show(nil, 1, "1", spot{1}, spot{"1"}, spot{nil}, [1]any{1}); made != 7 {
		t.Errorf("%d rows, want 7", made)
	}
	panics(t, "pixel: For duplicate key {1} (keys must be unique)", func() { show(spot{1}, spot{1}) })
	panics(t, "pixel: For duplicate key <nil> (keys must be unique)", func() { show(nil, nil) })
}

func TestKeysGoCannotComparePanic(t *testing.T) {
	type spot struct{ at any }
	refuses[any](t, 1, []int{1})
	refuses[any](t, 1, func() {})
	refuses[any](t, 1, map[string]int{"a": 1})
	refuses[any](t, 1, spot{[]int{1}})
	refuses(t, spot{1}, spot{[]int{1}})
	refuses(t, [2]any{1, 2}, [2]any{1, []int{2}})
}

func TestDynamicOnRefusesKeysUnequalToThemselves(t *testing.T) {
	type spot struct{ x, at any }
	for _, c := range []struct{ good, bad any }{
		{1, []string{"a", "b"}},
		{"1", []any{"1"}},
		{spot{1, 1}, spot{1, []any{"1"}}},
		{nil, func() {}},
		{1.0, math.NaN()},
		{spot{1, 1}, spot{math.NaN(), 1}},
	} {
		want := fmt.Sprintf("pixel: DynamicOn invalid key %v (key must equal itself)", c.bad)
		open := func(k any) (*uitest.Window, *ui.Signal[any]) {
			key := ui.NewSignalFunc(k, nil)
			return uitest.Open(t, 50, 50, uitest.Options{}, func() {
				pixel.DynamicOn(key.Get, func(k any) { ui.Box().Label(fmt.Sprintf("%T %v", k, k)) })
			}), key
		}
		panics(t, want, func() { open(c.bad) })
		w, key := open(c.good)
		panics(t, want, func() { uitest.Set(w, key, c.bad) })
		if uitest.Set(w, key, any(int8(1))); !w.Shows("int8 1") {
			t.Errorf("%v: shows %q after the bad key went", c.bad, w.Texts())
		}
		if uitest.Set(w, key, any(int16(1))); !w.Shows("int16 1") || w.Shows("int8 1") {
			t.Errorf("%v: shows %q after a key that prints alike", c.bad, w.Texts())
		}
	}
}

// refuses gives bad at first and later, in each form.
func refuses[K comparable](t *testing.T, good, bad K) {
	t.Helper()
	same := func(k K) K { return k }
	row := func(K) { ui.Box().Style(s.Size(9, 9)) }
	line := func(k K, _ ui.ListRow) { row(k) }
	for name, forms := range map[string]map[string]func(items *ui.Signal[[]K]){
		"For": {
			"slice":  func(items *ui.Signal[[]K]) { pixel.For(items.Peek(), same, row) },
			"func":   func(items *ui.Signal[[]K]) { pixel.For(items.Get, same, row) },
			"signal": func(items *ui.Signal[[]K]) { pixel.For(items, same, row) },
		},
		"List": {
			"slice":  func(items *ui.Signal[[]K]) { pixel.List(items.Peek(), same, line) },
			"func":   func(items *ui.Signal[[]K]) { pixel.List(items.Get, same, line) },
			"signal": func(items *ui.Signal[[]K]) { pixel.List(items, same, line) },
		},
	} {
		want := fmt.Sprintf("pixel: %s invalid key %v (key must equal itself)", name, bad)
		for form, show := range forms {
			open := func(list ...K) (*uitest.Window, *ui.Signal[[]K]) {
				items := ui.NewSignalFunc(list, nil)
				return uitest.Open(t, 50, 50, uitest.Options{}, func() { show(items) }), items
			}
			panics(t, want, func() { open(good, bad) })
			// A slice has no later change.
			if w, items := open(good); form != "slice" {
				panics(t, want, func() { uitest.Set(w, items, []K{good, bad}) })
			}
		}
	}
}
