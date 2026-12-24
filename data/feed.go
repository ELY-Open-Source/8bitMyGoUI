package data

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Activity is one entry of a feed.
type Activity struct {
	ID         string
	Icon       *pixel.Sprite
	Text, Time string
}

type FeedOptions struct{}

// Feed lists activity: icon, text and time, dotted apart.
func Feed[V ui.ListValue[Activity]](entries V, o FeedOptions) ui.Element {
	need("Feed", "", "entries", entries)
	k := pixel.K()
	all := reader[Activity](entries)
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		pixel.For(entries, func(a Activity) string { return a.ID }, func(a Activity) {
			last := ui.NewMemo(func() bool { l := all(); return len(l) > 0 && l[len(l)-1].ID == a.ID })
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(6)), s.Padding(k.D(4), 0))
			pixel.Paint(k, row, func(g pixel.Canvas) {
				if !last.Peek() {
					g.Checker(0, g.H-1, g.W, 1, pixel.Edge)
				}
			}, func() { last.Get() })
			row.Children(func() {
				icon := ui.Box().Style(s.Width(k.D(12)), s.Height(k.D(12)), s.NoShrink(true)).Role(ui.RoleNone)
				pixel.Paint(k, icon, func(g pixel.Canvas) {
					if a.Icon != nil {
						g.Sprite(0, 0, a.Icon, 0, pixel.Accent, 1)
					}
				}, nil)
				ui.Column().Style(s.Grow(1)).Children(func() {
					text.Paragraph(a.Text, text.ParagraphOptions{})
					pixel.Text(a.Time, pixel.TextOptions{Slot: pixel.Faint})
				})
			})
		})
	})
	return col
}
