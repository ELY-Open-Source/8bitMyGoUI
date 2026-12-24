package data

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Event is a dated line on a timeline.
type Event struct {
	ID, Date, Text string
}

type TimelineOptions struct{}

// Timeline strings dated events down a line of markers.
func Timeline[V ui.ListValue[Event]](events V, o TimelineOptions) ui.Element {
	need("Timeline", "", "events", events)
	k := pixel.K()
	all := reader[Event](events)
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		pixel.For(events, func(ev Event) string { return ev.ID }, func(ev Event) {
			// ends tells whether ev is first or last.
			ends := ui.NewMemo(func() (e [2]bool) {
				if l := all(); len(l) > 0 {
					e = [2]bool{l[0].ID == ev.ID, l[len(l)-1].ID == ev.ID}
				}
				return e
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4))).Children(func() {
				mark := ui.Box().Style(s.Width(k.D(9)), s.NoShrink(true), s.AlignSelf(s.Stretch)).Role(ui.RoleNone)
				pixel.Paint(k, mark, func(g pixel.Canvas) {
					top, foot := 0, g.H
					if ends.Peek()[0] {
						top = 5
					}
					if ends.Peek()[1] {
						foot = 5
					}
					g.VLine(4, top, foot-top, pixel.Edge)
					g.Rect(2, 3, 5, 5, pixel.Edge)
					g.Rect(3, 4, 3, 3, pixel.Accent)
				}, func() { ends.Get() })
				ui.Column().Style(s.Grow(1), s.Padding(0, 0, k.D(6), 0)).Children(func() {
					pixel.Text(ev.Date, pixel.TextOptions{Slot: pixel.Faint})
					text.Paragraph(ev.Text, text.ParagraphOptions{})
				})
			})
		})
	})
	return col
}
