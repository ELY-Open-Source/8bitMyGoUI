package tabletop

import (
	"fmt"
	"log/slog"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BingoCardOptions struct {
	// OnBingo hears the first full line.
	OnBingo func()
}

const bingoW, bingoH = 18, 16

// BingoCard marks a 5×5 card; a full line is BINGO!
func BingoCard(text string, numbers [25]int, marked *ui.Signal[[25]bool], o BingoCardOptions) ui.Element {
	need("BingoCard", text, "marked signal", marked)
	k := pixel.K()
	// Cells print three digits at most; the middle is FREE.
	for i, n := range numbers {
		if i != 12 && (n < 1 || n > 999) {
			panic(fmt.Sprintf("tabletop: BingoCard number %d at %d", n, i))
		}
	}
	// The middle is FREE: always marked.
	ui.Watch(marked.Get, func(m, _ [25]bool) {
		if !m[12] {
			m[12] = true
			marked.Set(m)
		}
	})
	cur := ui.NewSignal(12)
	line := ui.NewMemo(func() bool {
		m := marked.Get()
		m[12] = true
		return full(&m)
	})
	// mine marks a line a pick filled, logged there.
	mine := false
	ui.Watch(line.Get, func(on, _ bool) {
		if !on {
			return
		}
		if !mine {
			slog.Debug("8bit: bingo card", "label", text, "cell", cur.Peek(), "bingo", true)
		}
		mine = false
		if o.OnBingo != nil {
			o.OnBingo()
		}
	})
	col := ui.Column().Style(s.Gap(k.D(2)), s.Align(s.Center), s.AlignSelf(s.Start))
	mark := func(i int) {
		if i == 12 {
			return
		}
		m := marked.Peek()
		was := full(&m)
		m[i] = !m[i]
		mine = !was && full(&m)
		slog.Debug("8bit: bingo card", "label", text, "cell", i, "bingo", mine)
		marked.Set(m)
		col.SetChanged()
	}
	return col.Children(func() {
		head := ui.Box().Style(s.Width(k.D(5*bingoW)), s.Height(k.D(7))).Role(ui.RoleNone)
		pixel.Paint(k, head, func(g pixel.Canvas) {
			for i, l := range "BINGO" {
				g.Micro(i*bingoW+7, 1, string(l), pixel.Accent, 1)
			}
		}, nil)
		cells := func() pixel.Cells { return pixel.Cells{Cols: 5, N: 25, W: bingoW, H: bingoH} }
		pad := pixel.Pad(text, cells, cur, mark)
		pad.Description(func() string {
			at := cur.Get()
			say := k.Msg("free_space")
			if at != 12 {
				say = strconv.Itoa(numbers[at])
			}
			if marked.Get()[at] {
				say += ", " + k.Msg("marked")
			}
			return fmt.Sprintf("%c %s", "BINGO"[at%5], say)
		})
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			ps, at, shown := g.State(pad), cur.Peek(), marked.Peek()
			for i := range 25 {
				x, y := i%5*bingoW, i/5*bingoH
				// Cells share their edges; the last ones end inside.
				w, h := bingoW+1, bingoH+1
				if i%5 == 4 {
					w = bingoW
				}
				if i/5 == 4 {
					h = bingoH
				}
				g.Frame(x, y, w, h, pixel.Flat, pixel.Lit)
				if i == at && ps.Focus {
					g.Cursor(x+1, y+1, bingoW-1, bingoH-1)
				}
				if shown[i] && i != 12 {
					// A dauber's blot, dithered so the number reads.
					g.Disc(x+9, y+8, 6, pixel.Magic)
					g.Veil(x+3, y+2, 13, 13, pixel.Lit, 6)
				}
				// FREE is a star; it fits in any tongue.
				if i == 12 {
					g.Sprite(x+3, y+2, icon.Star, 0, pixel.Accent, 1)
					continue
				}
				n := strconv.Itoa(numbers[i])
				g.Micro(x+(bingoW+1-pixel.MicroWidth(n))/2, y+6, n, pixel.Ink, 1)
			}
			g.Finish(ps)
		}, func() {
			marked.Get()
			cur.Get()
		})
		pixel.Show(line, func() {
			pixel.Text(k.Msg("bingo"), pixel.TextOptions{Slot: pixel.Good, Scale: 2})
		})
	})
}

// full reports a whole row, column or diagonal marked.
func full(m *[25]bool) bool {
	lines := [][5]int{{0, 6, 12, 18, 24}, {4, 8, 12, 16, 20}}
	for i := range 5 {
		lines = append(lines, [5]int{5 * i, 5*i + 1, 5*i + 2, 5*i + 3, 5*i + 4}, [5]int{i, i + 5, i + 10, i + 15, i + 20})
	}
	for _, l := range lines {
		if m[l[0]] && m[l[1]] && m[l[2]] && m[l[3]] && m[l[4]] {
			return true
		}
	}
	return false
}
