package layout_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func named(v string) { ui.Box().Style(size(10, 10)).Label(v) }

func TestGridColumnsAreWholeDots(t *testing.T) {
	w := uitest.Open(t, 300, 100, uitest.Options{}, column(func() {
		layout.Grid([]string{"G0", "G1", "G2"}, self, layout.GridOptions{Columns: pixel.Fixed(3), Lines: layout.SolidLines}, named).Style(s.Width(200))
	}))
	w.Frame()
	for i, x := range []float32{8, 76, 142} {
		if r := w.Find(fmt.Sprintf("G%d", i)); r.X != x {
			t.Fatalf("cell %d content at x %v, want %v", i, r.X, x)
		}
	}
	uitest.MustPanic(t, "layout: unknown grid lines 9", func() {
		uitest.Open(t, 100, 100, uitest.Options{}, func() { layout.Grid([]string{"a"}, self, layout.GridOptions{Lines: 9}, named) })
	})
}

func TestGridFollowsColumnsAndItems(t *testing.T) {
	cols, made := ui.NewSignal(3), 0
	items := ui.NewSignalFunc([]string{"a", "b", "c", "d"}, nil)
	w := uitest.Open(t, 240, 200, uitest.Options{}, column(func() {
		layout.Grid(items, self, layout.GridOptions{Columns: cols.Get, Lines: layout.SolidLines}, func(v string) { made++; named(v) })
	}))
	w.Frame()
	if a, d := w.Find("a"), w.Find("d"); d.X != a.X || d.Y <= a.Y {
		t.Fatalf("in 3 columns the fourth is at %v, the first at %v", d, a)
	}
	// Columns of 40 dots, their lines on the last.
	if got := w.Dots().At(39, 1); got != pixel.Edge {
		t.Errorf("the line right of the first cell is %v", got)
	}
	uitest.Set(w, cols, 2)
	if b, d := w.Find("b"), w.Find("d"); d.X != b.X || d.Y <= b.Y {
		t.Errorf("in 2 columns the fourth is at %v, the second at %v", d, b)
	}
	if d := w.Dots(); d.At(59, 1) != pixel.Edge || d.At(39, 1) == pixel.Edge {
		t.Error("the lines did not follow the columns")
	}
	// Alone, the last cell has no neighbor to part from.
	uitest.Set(w, items, []string{"d"})
	if d := w.Dots(); d.At(59, 1) == pixel.Edge {
		t.Error("a line stayed without a neighbor")
	}
	if made != 4 {
		t.Errorf("made %d cells for 4 items", made)
	}
	uitest.MustPanic(t, "pixel: Grid Columns -1 is negative", func() { cols.Set(-1) })
	cols.Set(1)
	uitest.MustPanic(t, "pixel: For duplicate key x (keys must be unique)", func() { items.Set([]string{"x", "x"}) })
	items.Set(nil)
}

// TestGridLinesFollowNewItems adds a row that moves no cell.
func TestGridLinesFollowNewItems(t *testing.T) {
	items := ui.NewSignalFunc([]string{"a", "b"}, nil)
	view := column(func() { layout.Grid(items, self, layout.GridOptions{Lines: layout.SolidLines}, named) })
	w := uitest.Open(t, 240, 200, uitest.Options{}, view)
	w.Frame()
	// Cells are 18 dots high, their lines on the last.
	if got := w.Dots().At(1, 12); got == pixel.Edge {
		t.Fatal("a single row has a line below")
	}
	uitest.Set(w, items, []string{"a", "b", "c"})
	if got := w.Dots().At(1, 12); got != pixel.Edge {
		t.Errorf("below the first cell is %v, no line", got)
	}
	sameAsNew(t, w, 240, 200, uitest.Options{}, view)
}

func TestTilesWrap(t *testing.T) {
	items := ui.NewSignalFunc([]string{"a", "b", "c"}, nil)
	w := uitest.Open(t, 300, 200, uitest.Options{}, column(func() {
		layout.Tiles(items, self, layout.TilesOptions{W: 28, H: 20}, named).Style(s.Width(130))
	}))
	if b := w.Find("b"); b.X != 56+8 || b.Y != 0 {
		t.Errorf("the second tile is at %v", b)
	}
	if c := w.Find("c"); c.X != 0 || c.Y != 40+8 {
		t.Errorf("the third tile is at %v", c)
	}
	uitest.Set(w, items, []string{"c"})
	if w.Shows("a") || w.Find("c").Y != 0 {
		t.Error("the tiles did not follow their items")
	}
}

type brick struct {
	id   string
	high int
}

func TestMasonryDropsIntoTheShortestColumn(t *testing.T) {
	key, high := func(b brick) string { return b.id }, func(b brick) int { return b.high }
	items := ui.NewSignalFunc([]brick{{"a", 40}, {"b", 24}, {"c", 56}, {"d", 32}}, nil)
	w := uitest.Open(t, 300, 300, uitest.Options{}, column(func() {
		layout.Masonry(items, key, high, layout.MasonryOptions{}, func(b brick) {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label(b.id)
		}).Style(s.Width(208)).Label("wall")
		text("BELOW")()
	}))
	w.Frame()
	// 104 dots less two gaps make columns of 32.
	check := func(id string, x, y, wide, high int) {
		t.Helper()
		if a, b, c, d := w.Box(id); a != x || b != y || c != wide || d != high {
			t.Errorf("%s is %d×%d at %d,%d, want %d×%d at %d,%d", id, c, d, a, b, wide, high, x, y)
		}
	}
	check("a", 0, 0, 32, 40)
	check("b", 36, 0, 32, 24)
	check("c", 72, 0, 32, 56)
	check("d", 36, 28, 32, 32)
	check("wall", 0, 0, 104, 60)
	uitest.Set(w, items, []brick{{"c", 56}, {"d", 32}})
	check("c", 0, 0, 32, 56)
	check("d", 36, 0, 32, 32)
	check("wall", 0, 0, 104, 56)
	uitest.MustPanic(t, "layout: Masonry height 0 at 1", func() { items.Set([]brick{{"a", 8}, {"b", 0}}) })
	items.Set(nil)
	uitest.MustPanic(t, "pixel: For duplicate key a (keys must be unique)", func() { items.Set([]brick{{"a", 8}, {"a", 8}}) })
	items.Set(nil)
}

func TestKeysNoLookupFindsPanic(t *testing.T) {
	bad := []any{[]int{1}}
	want := "pixel: For invalid key [1] (key must equal itself)"
	ran := 0
	for name, view := range map[string]func(){
		"grid":  func() { layout.Grid(bad, self, layout.GridOptions{}, func(any) {}) },
		"tiles": func() { layout.Tiles(bad, self, layout.TilesOptions{}, func(any) {}) },
		"masonry": func() {
			layout.Masonry(bad, self, func(any) int { return 8 }, layout.MasonryOptions{}, func(any) {})
		},
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			uitest.MustPanic(t, want, func() { uitest.Open(t, 100, 100, uitest.Options{}, view) })
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}
