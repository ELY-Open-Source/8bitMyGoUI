package datetime

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// YearPicker lays out a decade's years; ◀ ▶ turn decades.
func YearPicker(text string, year *ui.Signal[int]) ui.Element {
	needs("YearPicker", text, "year signal", year)
	k := pixel.K()
	col := ui.Column().Style(style.Gap(k.D(2)))
	first := year.Peek()
	at, cur := ui.NewSignal(first-first%10), ui.NewSignal(first%10)
	return col.Children(func() {
		pager(func() string { return fmt.Sprintf("%d–%d", at.Get(), at.Get()+9) }, 5*28, func(d int) {
			at.Set(at.Peek() + 10*d)
			slog.Debug("8bit: year picker turned", "label", text, "decade", at.Peek())
		})
		cells := func() pixel.Cells { return pixel.Cells{Cols: 5, N: 10, W: 28, H: cell} }
		pad := pixel.Pad(text, cells, cur, func(i int) {
			to := at.Peek() + i
			if to == year.Peek() {
				return
			}
			year.Set(to)
			slog.Debug("8bit: year picker", "label", text, "year", to)
			col.SetChanged()
		})
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			st := g.State(pad)
			for i := range 10 {
				x, y := i%5*28, i/5*cell
				if st.Focus && i == cur.Peek() {
					g.Cursor(x, y, 28, cell)
				}
				if at.Peek()+i == year.Peek() {
					g.Frame(x+1, y, 26, cell, pixel.Sunken, pixel.Well)
				}
				n := strconv.Itoa(at.Peek() + i)
				g.Text(x+(28-pixel.Measure(n))/2, y, n, pixel.Ink, 1)
			}
			g.Finish(st)
		}, func() {
			year.Get()
			at.Get()
			cur.Get()
		})
	})
}
