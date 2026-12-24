package project

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LabelPickerOptions struct {
	// Columns of slots; zero means 3.
	Columns int
}

const slotW, slotH = 76, pixel.LineHeight + 6

// LabelPicker toggles labels laid out in slots.
func LabelPicker[V ui.ListValue[Label]](text string, labels V, on *ui.Signal[[]string], o LabelPickerOptions) ui.Element {
	need("LabelPicker", text, "labels", labels)
	need("LabelPicker", text, "on signal", on)
	k, read := pixel.K(), reader[Label](labels)
	bad := func(n int) {
		panic(fmt.Sprintf("project: LabelPicker has %d labels and %d marks", n, len(on.Peek())))
	}
	if fixedEmpty[Label](labels) {
		bad(0)
	}
	check := func() {
		seen := map[string]bool{}
		for _, l := range read() {
			if l.Name == "" {
				panic("project: LabelPicker has a label with no name")
			}
			unique("LabelPicker", text, seen, l.ID)
		}
	}
	cols := pixel.Or("LabelPicker Columns", o.Columns, 3)
	cur := ui.NewSignal(0)
	// Plain labels are checked once; followed ones may shrink.
	if _, plain := any(labels).([]Label); plain {
		check()
	} else {
		ui.Effect(check)
		ui.Watch(func() int { return len(read()) }, func(n, _ int) {
			if cur.Peek() >= n {
				cur.Set(max(0, n-1))
			}
		})
	}
	col := ui.Column()
	return col.Children(func() {
		// Arrows walk the slots; Enter, Space or a click toggles.
		pad := pixel.Pad(text, func() pixel.Cells {
			return pixel.Cells{Cols: cols, N: len(read()), W: slotW, H: slotH}
		}, cur, func(i int) {
			id := read()[i].ID
			next := slices.DeleteFunc(slices.Clone(on.Peek()), func(x string) bool { return x == id })
			picked := !slices.Contains(on.Peek(), id)
			if picked {
				next = append(next, id)
			}
			on.Set(next)
			slog.Debug("8bit: label picker", "label", text, "slot", i, "on", picked)
			col.SetChanged()
		})
		pad.Description(func() string {
			list, at := read(), cur.Get()
			if at >= len(list) {
				return ""
			}
			state := k.Msg("off")
			if slices.Contains(on.Get(), list[at].ID) {
				state = k.Msg("on")
			}
			return list[at].Name + ", " + state
		})
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			st, marks, at := g.State(pad), on.Peek(), cur.Peek()
			for i, l := range ui.Untrack(read) {
				x, y := i%cols*slotW, i/cols*slotH
				marked := slices.Contains(marks, l.ID)
				fill, ink := pixel.Well, pixel.Faint
				if marked {
					fill, ink = pixel.Face, pixel.Ink
				}
				g.Frame(x+1, y+1, slotW-2, slotH-2, pixel.Sunken, fill)
				g.Rect(x+5, y+7, 8, 8, pixel.Edge)
				g.Rect(x+6, y+8, 6, 6, l.Slot)
				room := slotW - 22
				if marked {
					room -= 12
					g.Sprite(x+slotW-15, y+5, icon.Check, 0, pixel.Good, 1)
				}
				g.Text(x+16, y+3, pixel.Wrap(l.Name, room, 1)[0], ink, 1)
				if i == at && st.Focus {
					g.Rect(x, y, slotW, 1, pixel.Accent)
					g.Rect(x, y+slotH-1, slotW, 1, pixel.Accent)
					g.Rect(x, y, 1, slotH, pixel.Accent)
					g.Rect(x+slotW-1, y, 1, slotH, pixel.Accent)
				}
			}
			g.Finish(st)
		}, func() {
			read()
			on.Get()
			cur.Get()
		})
		// The column hugs the grid.
		pad.Style(s.AlignSelf(s.Start))
	})
}
