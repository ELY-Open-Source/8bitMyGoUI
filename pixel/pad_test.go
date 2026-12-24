package pixel_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type padTest struct {
	*uitest.Window
	cur   *ui.Signal[int]
	grid  *ui.Signal[pixel.Cells]
	off   *ui.Signal[bool]
	picks []int
	edits int
}

func openPad(t *testing.T) *padTest {
	p := &padTest{cur: ui.NewSignal(0), grid: ui.NewSignal(pixel.Cells{Cols: 3, N: 7, W: 10, H: 8}), off: ui.NewSignal(false)}
	p.Window = uitest.Open(t, 200, 200, uitest.Options{}, func() {
		pixel.Pad("grid", p.grid.Get, p.cur, func(i int) { p.picks = append(p.picks, i) }).
			Disabled(p.off).OnChange(func() { p.edits++ })
	})
	return p
}

func TestPadMovesByKeysAndPicks(t *testing.T) {
	p := openPad(t)
	p.Key(0, ui.KeyTab)
	for i, step := range []struct {
		key  ui.Key
		want int
	}{{ui.KeyLeft, 0}, {ui.KeyUp, 0}, {ui.KeyRight, 1}, {ui.KeyDown, 4}, {ui.KeyDown, 4}, {ui.KeyLeft, 3},
		{ui.KeyEnd, 6}, {ui.KeyRight, 6}, {ui.KeyDown, 6}, {ui.KeyUp, 3}, {ui.KeyHome, 0}} {
		p.Key(0, step.key)
		if p.cur.Peek() != step.want {
			t.Fatalf("step %d: cell %d, want %d", i, p.cur.Peek(), step.want)
		}
	}
	if p.edits != 6 || p.picks != nil {
		t.Fatalf("%d edits, picks %v; want 6 moves and none", p.edits, p.picks)
	}
	p.Key(ui.Shift, ui.KeyRight)
	p.Key(0, ui.KeyRight)
	p.Key(0, ui.KeyEnter)
	p.Key(0, ui.KeySpace)
	if p.cur.Peek() != 1 || !slices.Equal(p.picks, []int{1, 1}) {
		t.Fatalf("cell %d, picks %v", p.cur.Peek(), p.picks)
	}
}

func TestPadTakesItsKeysAtTheEdge(t *testing.T) {
	cur, took := ui.NewSignal(0), 0
	w := uitest.Open(t, 100, 100, uitest.Options{}, func() {
		ui.Column().OnKey(func(ui.KeyEvent) bool { took++; return false }).Children(func() {
			pixel.Pad("grid", func() pixel.Cells { return pixel.Cells{Cols: 1, N: 1, W: 8, H: 8} }, cur, nil)
		})
	})
	w.Key(0, ui.KeyTab)
	took = 0
	w.Key(0, ui.KeyLeft)
	w.Key(0, ui.KeyEnter)
	w.ClickAt(ui.Point{X: 4, Y: 4})
	if took != 0 {
		t.Fatalf("%d of the pad's keys went on", took)
	}
	w.Key(0, ui.KeyA)
	w.Key(ui.Alt, ui.KeyLeft)
	if took != 2 {
		t.Fatalf("%d of 2 foreign keys went on", took)
	}
}

func TestPadPicksWhereThePointerLetsGo(t *testing.T) {
	p := openPad(t)
	if x, y, w, h := p.Box("grid"); x != 0 || y != 0 || w != 30 || h != 24 {
		t.Fatalf("grid at %d,%d of %d×%d dots", x, y, w, h)
	}
	cell := func(col, row int) ui.Point { return ui.Point{X: float32(20*col + 5), Y: float32(16*row + 5)} }
	p.ClickAt(cell(1, 1))
	p.ClickAt(cell(1, 1))
	if p.cur.Peek() != 4 || p.edits != 1 || !slices.Equal(p.picks, []int{4, 4}) || !p.Focused("grid") {
		t.Fatalf("cell %d, %d edits, picks %v", p.cur.Peek(), p.edits, p.picks)
	}
	// The last row holds one cell; the rest is empty.
	p.ClickAt(cell(2, 2))
	p.PressButton(cell(0, 0), 1, 1)
	p.ReleaseButton(cell(0, 0), 1)
	p.Press(cell(0, 0), 0)
	p.Release(ui.Point{X: 150, Y: 150})
	if p.cur.Peek() != 4 || len(p.picks) != 2 {
		t.Fatalf("cell %d, picks %v after presses that pick nothing", p.cur.Peek(), p.picks)
	}
	p.Press(cell(0, 0), 0)
	p.MoveTo(cell(2, 0))
	p.Release(cell(2, 0))
	if p.cur.Peek() != 2 {
		t.Fatalf("let go over 2, cell %d", p.cur.Peek())
	}
}

func TestPadComesBackFromOutsideItsCells(t *testing.T) {
	p := openPad(t)
	cells := func(n int) { uitest.Set(p.Window, p.grid, pixel.Cells{Cols: 3, N: n, W: 10, H: 8}) }
	p.Key(0, ui.KeyTab)
	for _, c := range []struct{ cur, n, want int }{{11, 3, 2}, {3, 3, 2}, {-1, 3, 0}, {-9, 3, 0}} {
		for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown} {
			p.edits, p.picks = 0, nil
			cells(12)
			uitest.Set(p.Window, p.cur, c.cur)
			cells(c.n)
			p.Key(0, ui.KeyEnter)
			p.Key(0, ui.KeySpace)
			if p.cur.Peek() != c.cur || p.edits != 0 || p.picks != nil {
				t.Fatalf("cell %d of %d: now %d, %d edits, picks %v before an arrow", c.cur, c.n, p.cur.Peek(), p.edits, p.picks)
			}
			p.Key(0, key)
			if p.cur.Peek() != c.want || p.edits != 1 {
				t.Fatalf("cell %d of %d: key %v went to %d in %d edits, want %d", c.cur, c.n, key, p.cur.Peek(), p.edits, c.want)
			}
			p.Key(0, ui.KeyEnter)
			if !slices.Equal(p.picks, []int{c.want}) {
				t.Fatalf("back on %d, picks %v", c.want, p.picks)
			}
		}
	}
	p.edits, p.picks = 0, nil
	uitest.Set(p.Window, p.cur, 0)
	cells(0)
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyEnter, ui.KeySpace} {
		p.Key(0, key)
	}
	if p.cur.Peek() != 0 || p.edits != 0 || p.picks != nil {
		t.Fatalf("no cells: cell %d, %d edits, picks %v", p.cur.Peek(), p.edits, p.picks)
	}
	panics(t, `pixel: Pad "grid" requires non-nil cur signal`, func() {
		uitest.Open(t, 100, 100, uitest.Options{}, func() { pixel.Pad("grid", p.grid.Get, nil, nil) })
	})
}

func TestPadPicksOnlyWhatOnChangeLeaves(t *testing.T) {
	for _, c := range []struct {
		left  int
		picks []int
	}{{2, nil}, {5, nil}, {6, []int{5, 5, 5}}} {
		cur, n := ui.NewSignal(0), ui.NewSignal(6)
		var picks []int
		w := uitest.Open(t, 100, 100, uitest.Options{}, func() {
			pixel.Pad("grid", func() pixel.Cells { return pixel.Cells{Cols: 3, N: n.Get(), W: 10, H: 8} }, cur, func(i int) { picks = append(picks, i) }).
				OnChange(func() { n.Set(c.left) })
		})
		w.ClickAt(ui.Point{X: 45, Y: 21})
		w.Key(0, ui.KeyEnter)
		w.Key(0, ui.KeySpace)
		if cur.Peek() != 5 || !slices.Equal(picks, c.picks) {
			t.Errorf("%d cells left: cell %d, picks %v, want 5 and %v", c.left, cur.Peek(), picks, c.picks)
		}
	}
}

func TestPadFollowsItsCellsAndRests(t *testing.T) {
	p := openPad(t)
	uitest.Set(p.Window, p.grid, pixel.Cells{Cols: 5, N: 12, W: 10, H: 8})
	if _, _, w, h := p.Box("grid"); w != 50 || h != 24 {
		t.Fatalf("grown to %d×%d dots", w, h)
	}
	p.Key(0, ui.KeyTab)
	p.Key(0, ui.KeyEnd)
	if p.cur.Peek() != 11 {
		t.Fatalf("End went to %d of 12", p.cur.Peek())
	}
	p.Press(ui.Point{X: 5, Y: 5}, 0)
	uitest.Set(p.Window, p.off, true)
	p.Release(ui.Point{X: 5, Y: 5})
	p.Key(0, ui.KeyHome)
	p.Key(0, ui.KeyEnter)
	p.ClickAt(ui.Point{X: 5, Y: 5})
	if p.cur.Peek() != 11 || p.picks != nil {
		t.Fatalf("disabled: cell %d, picks %v", p.cur.Peek(), p.picks)
	}
	for _, c := range []pixel.Cells{{N: 1, W: 1, H: 1}, {Cols: 1, N: -1, W: 1, H: 1}, {Cols: 1, N: 1, H: 1}, {Cols: 1, N: 1, W: 1}} {
		want := fmt.Sprintf(`pixel: Pad "grid" invalid: %d cells (>=0), %d per row and %d×%d dots (>=1)`, c.N, c.Cols, c.W, c.H)
		panics(t, want, func() { uitest.Set(p.Window, p.grid, c) })
		uitest.Set(p.Window, p.grid, pixel.Cells{Cols: 5, N: 12, W: 10, H: 8})
	}
}
