package datetime

import (
	"log/slog"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// MonthPicker lays out twelve months; ◀ ▶ turn years.
func MonthPicker(text string, month *ui.Signal[time.Time]) ui.Element {
	needs("MonthPicker", text, "month signal", month)
	k := pixel.K()
	col := ui.Column().Style(style.Gap(k.D(2)))
	at, cur := ui.NewSignal(month.Peek().Year()), ui.NewSignal(int(month.Peek().Month())-1)
	// Cells fit the widest name in the frame's locale.
	cw := 28
	for m := range 12 {
		cw = max(cw, pixel.Measure(monthName(k, time.Month(m+1)))+6)
	}
	return col.Children(func() {
		pager(func() string { return strconv.Itoa(at.Get()) }, 4*cw, func(d int) {
			at.Set(at.Peek() + d)
			slog.Debug("8bit: month picker turned", "label", text, "year", at.Peek())
		})
		cells := func() pixel.Cells { return pixel.Cells{Cols: 4, N: 12, W: cw, H: cell} }
		pad := pixel.Pad(text, cells, cur, func(i int) {
			old := month.Peek()
			to := time.Date(at.Peek(), time.Month(i+1), 1, 0, 0, 0, 0, old.Location())
			if to.Equal(old) {
				return
			}
			month.Set(to)
			slog.Debug("8bit: month picker", "label", text, "month", to.Format("2006-01"))
			col.SetChanged()
		})
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			st := g.State(pad)
			y, m := month.Peek().Year(), int(month.Peek().Month())-1
			for i := range 12 {
				x, yy := i%4*cw, i/4*cell
				if st.Focus && i == cur.Peek() {
					g.Cursor(x, yy, cw, cell)
				}
				if at.Peek() == y && i == m {
					g.Frame(x+1, yy, cw-2, cell, pixel.Sunken, pixel.Well)
				}
				name := monthName(k, time.Month(i+1))
				g.Text(x+(cw-pixel.Measure(name))/2, yy, name, pixel.Ink, 1)
			}
			g.Finish(st)
		}, func() {
			month.Get()
			at.Get()
			cur.Get()
		})
	})
}
