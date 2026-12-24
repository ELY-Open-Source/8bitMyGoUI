package tabletop

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Kind is a chess piece's kind; None, an empty square.
type Kind int

const (
	None Kind = iota
	Pawn
	Knight
	Bishop
	Rook
	Queen
	King
)

var kinds = [...]struct {
	msg string
	sp  *pixel.Sprite
}{{}, {"pawn", icon.Pawn}, {"knight", icon.Knight}, {"bishop", icon.Bishop}, {"rook", icon.Rook}, {"chess_queen", icon.Queen}, {"chess_king", icon.King}}

// Piece is what stands on a square.
type Piece struct {
	Kind  Kind
	White bool
}

type ChessboardOptions struct {
	// OnMove hears a piece move, from one square to another.
	OnMove func(from, to int)
	// OnHold hears a pick-up or put-down: held, else -1.
	OnHold func(square int)
}

const square = 16

// Chessboard: click a piece, then a square to move to.
func Chessboard(text string, board *ui.Signal[[64]Piece], o ChessboardOptions) ui.Element {
	need("Chessboard", text, "board signal", board)
	k := pixel.K()
	check := func() {
		for i, pc := range board.Get() {
			if pc.Kind < None || pc.Kind > King {
				panic(fmt.Sprintf("tabletop: Chessboard square %d has kind %d", i, pc.Kind))
			}
		}
	}
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
	cur, held := ui.NewSignal(0), ui.NewSignal(-1)
	// A held square the caller emptied is let go.
	ui.Watch(func() bool {
		at := held.Get()
		return at >= 0 && board.Get()[at].Kind == None
	}, func(gone, _ bool) {
		if gone {
			held.Set(-1)
		}
	})
	row := ui.Row().Style(s.Gap(k.D(2))).Role(ui.RoleGroup).Label(text)
	pick := func(picked int) {
		b, was := board.Peek(), held.Peek()
		to := -1
		switch {
		case picked == was:
		case was < 0 || b[picked].Kind != None && b[picked].White == b[was].White:
			// A piece is picked up; its own side swaps it.
			if b[picked].Kind != None {
				to = picked
			}
		default:
			b[picked], b[was] = b[was], Piece{}
			held.Set(-1)
			board.Set(b)
			slog.Debug("8bit: chess move", "label", text, "from", squareName(was), "to", squareName(picked))
			row.SetChanged()
			if o.OnMove != nil {
				o.OnMove(was, picked)
			}
			return
		}
		if to == was {
			return
		}
		held.Set(to)
		slog.Debug("8bit: chess hold", "label", text, "square", to)
		if o.OnHold != nil {
			o.OnHold(to)
		}
	}
	return row.Children(func() {
		ranks := ui.Box().Style(s.Width(k.D(5)), s.Height(k.D(8*square))).Role(ui.RoleNone)
		pixel.Paint(k, ranks, func(g pixel.Canvas) {
			for i := range 8 {
				g.Micro(1, i*square+6, fmt.Sprint(8-i), pixel.Faint, 1)
			}
		}, nil)
		ui.Column().Style(s.Gap(k.D(2))).Children(func() {
			cells := func() pixel.Cells { return pixel.Cells{Cols: 8, N: 64, W: square, H: square} }
			pad := pixel.Pad(k.Msg("chessboard"), cells, cur, pick)
			pad.Description(func() string {
				at := cur.Get()
				return squareName(at) + " " + pieceName(k, board.Get()[at])
			})
			pixel.Paint(k, pad, func(g pixel.Canvas) {
				ps, at, hold := g.State(pad), cur.Peek(), held.Peek()
				light, dark := shades(k.Palette().Peek())
				for i, pc := range board.Peek() {
					x, y := i%8*square, i/8*square
					fill := pixel.Lit
					if (i%8+i/8)%2 == 1 {
						fill = pixel.Shade
					}
					g.Rect(x, y, square, square, fill)
					if i == hold {
						g.Rect(x, y, square, square, pixel.AccentLit)
					}
					if i == at && ps.Focus {
						g.Cursor(x, y, square, square)
					}
					if pc.Kind != None {
						piece(g, x+2, y+2, pc, light, dark)
					}
				}
				g.Finish(ps)
			}, func() {
				board.Get()
				held.Get()
				cur.Get()
			})
			files := ui.Box().Style(s.Width(k.D(8*square)), s.Height(k.D(5))).Role(ui.RoleNone)
			pixel.Paint(k, files, func(g pixel.Canvas) {
				for i := range 8 {
					g.Micro(i*square+6, 0, string(rune('A'+i)), pixel.Faint, 1)
				}
			}, nil)
		})
	})
}

// piece draws a piece outlined, showing on either square.
func piece(g pixel.Canvas, x, y int, pc Piece, light, dark pixel.Slot) {
	sp, fill, edge := kinds[pc.Kind].sp, dark, light
	if pc.White {
		fill, edge = light, dark
	}
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		g.Silhouette(x+d[0], y+d[1], sp, 0, edge, 1)
	}
	g.Sprite(x, y, sp, 0, fill, 1)
}

// squareName is a square as players say it, as E4.
func squareName(i int) string {
	return fmt.Sprintf("%c%d", 'A'+i%8, 8-i/8)
}

// pieceName reads a piece out, as WHITE KNIGHT.
func pieceName(k pixel.Kit, pc Piece) string {
	if pc.Kind == None {
		return k.Msg("empty")
	}
	side := k.Msg("black")
	if pc.White {
		side = k.Msg("white")
	}
	return fmt.Sprintf(k.Msg("piece_name"), side, k.Msg(kinds[pc.Kind].msg))
}
