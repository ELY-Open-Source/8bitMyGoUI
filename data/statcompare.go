package data

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Change is a stat before and after.
type Change struct {
	ID, Label string
	Old, New  int
}

type StatCompareOptions struct{}

func (ch Change) delta() string {
	switch d := ch.New - ch.Old; {
	case d > 0:
		return "▲" + strconv.Itoa(d)
	case d < 0:
		return "▼" + strconv.Itoa(-d)
	}
	return ""
}

// StatCompare lists stats old → new with ▲▼ deltas.
func StatCompare[V ui.ListValue[Change]](changes V, o StatCompareOptions) ui.Element {
	need("StatCompare", "", "changes", changes)
	k := pixel.K()
	all := reader[Change](changes)
	// cols are the arrow, new value, delta and end places.
	cols := ui.NewMemo(func() [4]int {
		lw, ow, nw, dw := 0, 0, 0, 0
		for _, ch := range all() {
			lw = max(lw, pixel.Measure(ch.Label))
			ow = max(ow, pixel.Measure(strconv.Itoa(ch.Old)))
			nw = max(nw, pixel.Measure(strconv.Itoa(ch.New)))
			dw = max(dw, pixel.Measure(ch.delta()))
		}
		arrow := lw + 8 + ow + 4
		newAt := arrow + pixel.Measure("→") + 4
		return [4]int{arrow, newAt + nw, newAt + nw + 6, newAt + nw + 6 + dw}
	})
	col := ui.Column()
	col.Children(func() {
		pixel.For(changes, func(ch Change) string { return ch.ID }, func(ch Change) {
			delta, ink := ch.delta(), pixel.Good
			if ch.New < ch.Old {
				ink = pixel.Bad
			}
			row := ui.Box().Style(s.Width(func() float32 { return k.D(cols.Get()[3]) }), s.Height(k.D(pixel.LineHeight))).
				Role(ui.RoleText).Label(fmt.Sprintf("%s %d → %d %s", ch.Label, ch.Old, ch.New, delta))
			pixel.Paint(k, row, func(g pixel.Canvas) {
				at := cols.Peek()
				old, now := strconv.Itoa(ch.Old), strconv.Itoa(ch.New)
				g.Text(0, 0, ch.Label, pixel.Faint, 1)
				g.Text(at[0]-4-pixel.Measure(old), 0, old, pixel.Ink, 1)
				g.Text(at[0], 0, "→", pixel.Faint, 1)
				g.Text(at[1]-pixel.Measure(now), 0, now, pixel.Ink, 1)
				g.Text(at[2], 0, delta, ink, 1)
			}, func() { cols.Get() })
		})
	})
	return col
}
