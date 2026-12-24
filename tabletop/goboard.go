package tabletop

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Stone is a Go point: Empty, Black or White.
type Stone int8

const (
	Empty Stone = iota
	Black
	White
)

type GoBoardOptions struct {
	// OnPlace hears the point played.
	OnPlace func(point int)
}

const point = 10

// GoBoard places stones in turn, Black first, 9–19 lines.
func GoBoard(text string, board *ui.Signal[[]Stone], o GoBoardOptions) ui.Element {
	need("GoBoard", text, "board signal", board)
	k := pixel.K()
	turn := Black
	// lines checks the board and tells whose turn it is.
	lines := func() int {
		stones := board.Get()
		size := map[int]int{81: 9, 169: 13, 361: 19}[len(stones)]
		if size == 0 {
			panic(fmt.Sprintf("tabletop: GoBoard of %d points is not 9, 13 or 19 lines", len(stones)))
		}
		blacks, whites := 0, 0
		for i, v := range stones {
			switch v {
			case Black:
				blacks++
			case White:
				whites++
			case Empty:
			default:
				panic(fmt.Sprintf("tabletop: GoBoard point %d holds %d", i, v))
			}
		}
		turn = Black
		if blacks > whites {
			turn = White
		}
		return size
	}
	ui.Untrack(func() int { return lines() })
	ui.Effect(func() { lines() })
	next := ui.NewMemo(func() string {
		lines()
		side := k.Msg("black")
		if turn == White {
			side = k.Msg("white")
		}
		return fmt.Sprintf(k.Msg("to_play"), side)
	})
	size := ui.NewMemo(lines)
	cur := ui.NewSignal(len(board.Peek()) / 2)
	// A smaller board pulls the cursor in.
	ui.Watch(func() int { return len(board.Get()) }, func(n, _ int) {
		if cur.Peek() > n-1 {
			cur.Set(max(0, n-1))
		}
	})
	col := ui.Column().Style(s.Gap(k.D(4)))
	place := func(i int) {
		stones := board.Peek()
		if stones[i] != Empty {
			return
		}
		ui.Untrack(lines)
		stones = slices.Clone(stones)
		stones[i] = turn
		board.Set(stones)
		slog.Debug("8bit: go stone placed", "label", text, "point", goPoint(ui.Untrack(size.Get), i))
		col.SetChanged()
		if o.OnPlace != nil {
			o.OnPlace(i)
		}
	}
	return col.Children(func() {
		pixel.Text(next, pixel.TextOptions{})
		cells := func() pixel.Cells {
			return pixel.Cells{Cols: size.Get(), N: len(board.Get()), W: point, H: point}
		}
		pad := pixel.Pad(text, cells, cur, place)
		pad.Description(func() string {
			stones := board.Get()
			at := max(0, min(cur.Get(), len(stones)-1))
			return goPoint(size.Get(), at) + " " + stoneName(k, stones[at])
		})
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			st, at, n := g.State(pad), cur.Peek(), size.Peek()
			light, dark := shades(k.Palette().Peek())
			g.Rect(0, 0, g.W, g.H, pixel.Face)
			end := (n-1)*point + 1
			for i := range n {
				g.HLine(point/2, point/2+i*point, end, pixel.Ink)
				g.VLine(point/2+i*point, point/2, end, pixel.Ink)
			}
			// Star points sit three or four lines in, and mid-board.
			edge := 2
			if n > 9 {
				edge = 3
			}
			for _, x := range []int{edge, n / 2, n - 1 - edge} {
				for _, y := range []int{edge, n / 2, n - 1 - edge} {
					g.Rect(point/2+x*point-1, point/2+y*point-1, 3, 3, pixel.Ink)
				}
			}
			for i, v := range board.Peek() {
				cx, cy := point/2+i%n*point, point/2+i/n*point
				switch v {
				case Black:
					g.Disc(cx, cy, 4, dark)
				case White:
					g.Disc(cx, cy, 4, light)
					g.Circle(cx, cy, 4, dark)
				}
			}
			if st.Focus {
				x, y := at%n*point, at/n*point
				g.Rect(x, y, point, 1, pixel.Accent)
				g.Rect(x, y+point-1, point, 1, pixel.Accent)
				g.Rect(x, y, 1, point, pixel.Accent)
				g.Rect(x+point-1, y, 1, point, pixel.Accent)
			}
			g.Finish(st)
		}, func() {
			board.Get()
			cur.Get()
		})
	})
}

// goPoint names a point as Go does: columns skip I.
func goPoint(size, i int) string {
	return fmt.Sprintf("%c%d", "ABCDEFGHJKLMNOPQRST"[i%size], size-i/size)
}

// stoneName reads a stone out, or the point's emptiness.
func stoneName(k pixel.Kit, s Stone) string {
	switch s {
	case Black:
		return fmt.Sprintf(k.Msg("stone"), k.Msg("black"))
	case White:
		return fmt.Sprintf(k.Msg("stone"), k.Msg("white"))
	}
	return k.Msg("empty")
}
