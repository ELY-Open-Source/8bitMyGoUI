package tabletop

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TicTacToeOptions struct {
	// OnPlay hears the cell you took.
	OnPlay func(cell int)
	// OnOver hears the winner: 1 you, 2 computer, 0 draw.
	OnOver func(winner int)
	// OnRestart hears the CONTINUE.
	OnRestart func()
}

// ttt is the board (1 X, 2 O) and end.
type ttt struct {
	board  [9]int
	winner int
	over   bool
}

var rows3 = [8][3]int{{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, {0, 4, 8}, {2, 4, 6}}

const tcell = 22

// TicTacToe: you are X, the computer O; Enter goes again.
func TicTacToe(text string, o TicTacToeOptions) ui.Element {
	k := pixel.K()
	game, cur := ui.NewSignal(ttt{}), ui.NewSignal(4)
	pick := func(i int) {
		st := game.Peek()
		switch {
		case st.over:
			// After the end, a pick is the CONTINUE.
			game.Set(ttt{})
			slog.Debug("8bit: tic-tac-toe restart", "label", text)
			if o.OnRestart != nil {
				o.OnRestart()
			}
		case st.board[i] == 0:
			st.board[i] = 1
			reply := -1
			if !st.end() {
				reply = answer(st.board)
				st.board[reply] = 2
				st.end()
			}
			game.Set(st)
			slog.Debug("8bit: tic-tac-toe move", "label", text, "x", i, "o", reply)
			if st.over {
				slog.Debug("8bit: tic-tac-toe over", "label", text, "winner", st.winner)
			}
			if o.OnPlay != nil {
				o.OnPlay(i)
			}
			if st.over && o.OnOver != nil {
				o.OnOver(st.winner)
			}
		}
	}
	col := ui.Column().Style(s.Gap(k.D(4)), s.Align(s.Center), s.AlignSelf(s.Start))
	return col.Children(func() {
		cells := func() pixel.Cells { return pixel.Cells{Cols: 3, N: 9, W: tcell, H: tcell} }
		pad := pixel.Pad(text, cells, cur, pick)
		pad.Description(func() string { return [...]string{k.Msg("empty"), "X", "O"}[game.Get().board[cur.Get()]] })
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			ps, at := g.State(pad), cur.Peek()
			g.Rect(0, 0, g.W, g.H, pixel.Lit)
			for i := 1; i < 3; i++ {
				g.Rect(i*tcell-1, 2, 2, 3*tcell-4, pixel.Ink)
				g.Rect(2, i*tcell-1, 3*tcell-4, 2, pixel.Ink)
			}
			for i, m := range game.Peek().board {
				x, y := i%3*tcell, i/3*tcell
				if i == at && ps.Focus {
					g.Cursor(x+2, y+2, tcell-4, tcell-4)
				}
				switch m {
				case 1:
					for d := range 12 {
						g.Rect(x+5+d, y+5+d, 2, 2, pixel.Bad)
						g.Rect(x+16-d, y+5+d, 2, 2, pixel.Bad)
					}
				case 2:
					g.Circle(x+tcell/2, y+tcell/2, 6, pixel.Info)
					g.Circle(x+tcell/2, y+tcell/2, 5, pixel.Info)
				}
			}
			g.Finish(ps)
		}, func() {
			game.Get()
			cur.Get()
		})
		pixel.Show(func() bool { return game.Get().over }, func() {
			word := func() string {
				return [...]string{k.Msg("draw"), k.Msg("you_win"), k.Msg("game_over")}[game.Get().winner]
			}
			pixel.Text(word, pixel.TextOptions{Pick: func(*pixel.Palette) pixel.Slot {
				return [...]pixel.Slot{pixel.Ink, pixel.Good, pixel.Bad}[game.Get().winner]
			}})
			pixel.Text(k.Msg("continue"), pixel.TextOptions{Slot: pixel.Faint})
		})
	})
}

// end checks three in a row, or a full board.
func (t *ttt) end() bool {
	for _, l := range rows3 {
		if m := t.board[l[0]]; m != 0 && m == t.board[l[1]] && m == t.board[l[2]] {
			t.over, t.winner = true, m
			return true
		}
	}
	for _, m := range t.board {
		if m == 0 {
			return false
		}
	}
	t.over, t.winner = true, 0
	return true
}

// answer is O's move: win, block, middle, corners, sides.
func answer(b [9]int) int {
	for _, who := range []int{2, 1} {
		for _, l := range rows3 {
			n, open := 0, -1
			for _, i := range l {
				switch b[i] {
				case who:
					n++
				case 0:
					open = i
				}
			}
			if n == 2 && open >= 0 {
				return open
			}
		}
	}
	for _, i := range []int{4, 0, 2, 6, 8, 1, 3, 5, 7} {
		if b[i] == 0 {
			return i
		}
	}
	panic("tabletop: TicTacToe answered a full board")
}
