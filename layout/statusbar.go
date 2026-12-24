package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type StatusBarOptions struct{}

// Segment is one text of a status bar.
type Segment struct{ ID, Text string }

// StatusBar shows segments split by sunken dividers; the first grows.
func StatusBar[V ui.ListValue[Segment]](segments V, o StatusBarOptions) ui.Element {
	given("StatusBar", "", "segments", segments)
	k, read := pixel.K(), listed[Segment](segments)
	root := ui.Row().Role(ui.RoleStatus).Style(s.Width(s.Fill), s.Height(k.D(pixel.LineHeight+3)), s.Align(s.Stretch))
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		g.Rect(0, 0, g.W, g.H, pixel.Face)
		g.HLine(0, 0, g.W, pixel.Edge)
		g.HLine(0, 1, g.W, pixel.Lit)
	})
	k.Follow(root, nil)
	ids := func() []string {
		var out []string
		for _, seg := range read() {
			out = append(out, seg.ID)
		}
		return out
	}
	return root.Children(func() {
		// Keyed by ID, a new text keeps its row.
		pixel.For(ids, func(id string) string { return id }, func(id string) {
			first := ui.NewMemo(func() bool { list := read(); return len(list) > 0 && list[0].ID == id })
			line := ui.Box().Style(s.Width(k.D(2))).Hidden(first)
			line.Draw(func(p *ui.Painter, r ui.Rect) {
				g := k.Canvas(p, r)
				g.VLine(0, 3, g.H-5, pixel.Shade)
				g.VLine(1, 3, g.H-5, pixel.Lit)
			})
			k.Follow(line, nil)
			ui.Box().Style(s.Padding(k.D(2), k.D(6), 0, k.D(6)), s.When(first, s.Grow(1), s.Overflow(s.Clip))).Children(func() {
				pixel.Text(func() string {
					for _, seg := range read() {
						if seg.ID == id {
							return seg.Text
						}
					}
					return ""
				}, pixel.TextOptions{})
			})
		})
	})
}
