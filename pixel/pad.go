package pixel

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Cells are N cells of W×H dots, Cols per row.
type Cells struct{ Cols, N, W, H int }

// Pad is a focusable grid: arrows move, a click picks.
func Pad[L ui.StringValue](label L, cells func() Cells, cur *ui.Signal[int], pick func(int)) ui.Element {
	if IsNil(label) {
		panic("pixel: Pad requires non-nil label")
	}
	k, name := K(), Str(label)
	if cells == nil {
		panic(fmt.Sprintf("pixel: Pad %q requires non-nil cells", name.Peek()))
	}
	if cur == nil {
		panic(fmt.Sprintf("pixel: Pad %q requires non-nil cur signal", name.Peek()))
	}
	grid := ui.NewMemo(func() Cells {
		g := cells()
		if g.Cols < 1 || g.N < 0 || g.W < 1 || g.H < 1 {
			panic(fmt.Sprintf("pixel: Pad %q invalid: %d cells (>=0), %d per row and %d×%d dots (>=1)", name.Peek(), g.N, g.Cols, g.W, g.H))
		}
		return g
	})
	el := Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(name)).Style(
		style.Width(func() float32 { return k.D(grid.Get().Cols * grid.Get().W) }),
		style.Height(func() float32 { return k.D((grid.Get().N + grid.Get().Cols - 1) / grid.Get().Cols * grid.Get().H) }),
	)
	move := func(to int) {
		if to != cur.Peek() && to >= 0 && to < grid.Peek().N {
			cur.Set(to)
			el.SetChanged()
		}
	}
	// step goes n on; from outside, to the nearest cell.
	step := func(n int) {
		at := max(0, min(cur.Peek(), grid.Peek().N-1))
		if at == cur.Peek() {
			at += n
		}
		move(at)
	}
	// choose looks again: OnChange may have changed the cells.
	choose := func(i int) {
		if pick != nil && i >= 0 && i < grid.Peek().N {
			pick(i)
		}
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyLeft:
			step(-1)
		case ui.KeyRight:
			step(1)
		case ui.KeyUp:
			step(-grid.Peek().Cols)
		case ui.KeyDown:
			step(grid.Peek().Cols)
		case ui.KeyHome:
			move(0)
		case ui.KeyEnd:
			move(grid.Peek().N - 1)
		case ui.KeyEnter, ui.KeySpace:
			choose(cur.Peek())
		default:
			return false
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 {
			return
		}
		g := grid.Peek()
		col, row := int(ev.X/k.D(g.W)), int(ev.Y/k.D(g.H))
		if i := row*g.Cols + col; col < g.Cols && i < g.N {
			move(i)
			choose(i)
		}
	})
	return el
}

// Cursor lights a cell with an Accent ring.
func (g Canvas) Cursor(x, y, w, h int) {
	g.Rect(x, y, w, h, Accent)
	g.Rect(x+1, y+1, w-2, h-2, Lit)
}
