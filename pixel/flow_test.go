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

func TestForKeysMyGoCannotCompare(t *testing.T) {
	made := 0
	show := func(items ...any) {
		made = 0
		uitest.Open(t, 50, 50, uitest.Options{}, func() { pixel.For(items, func(v any) any { return v }, func(any) { made++ }) })
	}
	// Keys not equal to themselves, as NaN, have no twin.
	if show(math.NaN(), math.NaN(), nil, []int{1}, []int{2}, "[1]"); made != 6 {
		t.Errorf("%d rows, want 6", made)
	}
	panics(t, "pixel: For duplicate key [1] (keys must be unique)", func() { show([]int{1}, []int{1}) })
	panics(t, "pixel: For duplicate key <nil> (keys must be unique)", func() { show(nil, nil) })
}
