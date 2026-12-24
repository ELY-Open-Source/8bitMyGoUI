package data

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Collapsible shows content under its ▸ ▾ header while open.
func Collapsible(title string, open *ui.Signal[bool], content func()) ui.Element {
	need("Collapsible", title, "open signal", open)
	need("Collapsible", title, "content", content)
	k := pixel.K()
	col := ui.Column()
	col.Children(func() {
		base := ui.CollapsibleBase(open)
		shell := pixel.Shell(base.Trigger.Label(title))
		shell.Style(s.Height(k.D(pixel.LineHeight+6)), s.MinWidth(k.D(pixel.Measure(title)+20)))
		shell.OnChange(func() {
			slog.Debug("8bit: collapsible", "title", title, "open", open.Peek())
			col.SetChanged()
		})
		pixel.Paint(k, shell, func(g pixel.Canvas) {
			st := g.State(shell)
			fill, dy := pixel.Face, 0
			switch {
			case st.Press:
				fill, dy = pixel.Shade, 1
			case st.Hover:
				fill = pixel.Lit
			}
			g.Frame(0, 0, g.W, g.H, pixel.Raised, fill)
			if open.Peek() {
				g.Sprite(5, 8+dy, down, 0, pixel.Ink, 1)
			} else {
				g.Sprite(6, 6+dy, pointer, 0, pixel.Ink, 1)
			}
			g.Text(14, 3+dy, title, pixel.Ink, 1)
			g.Finish(st)
		}, func() { open.Get() })
		pixel.Show(open, func() {
			ui.Column().Style(s.Padding(k.D(4), k.D(6)), s.NoShrink(true)).Children(content)
		})
	})
	return col
}
