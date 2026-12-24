package chart

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Legend names series by swatch; clicks hide or show one.
func Legend(text string, series []Series, hidden *ui.Set[string]) ui.Element {
	given("Legend", text, "hidden", hidden)
	checkSeries("Legend", text, series)
	k, inks := pixel.K(), map[string]pixel.Slot{}
	for i, it := range series {
		inks[it.ID] = pick(it.Slot, i)
	}
	row := ui.Row().Style(s.Gap(k.D(8))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(text)
	return row.Children(func() {
		pixel.For(series, func(it Series) string { return it.ID }, func(it Series) {
			shown := ui.NewMemo(func() bool { return !hidden.Has(it.ID) })
			key := pixel.Shell(ui.ButtonBase().Role(ui.RoleToggleButton).Label(it.Name).Checked(shown))
			key.Style(s.Size(k.D(10+pixel.Measure(it.Name)), s.Length(k.D(pixel.LineHeight))))
			key.OnClick(func() {
				hidden.Toggle(it.ID)
				slog.Debug("8bit: legend", "label", text, "series", it.Name, "shown", shown.Peek())
				row.SetChanged()
			})
			pixel.Paint(k, key, func(g pixel.Canvas) {
				name := pixel.Ink
				if shown.Peek() {
					g.Rect(0, 5, 6, 6, inks[it.ID])
				} else {
					g.Rect(0, 5, 6, 6, pixel.Edge)
					g.Rect(1, 6, 4, 4, pixel.Well)
					name = pixel.Faint
				}
				g.Text(10, 0, it.Name, name, 1)
				g.Finish(g.State(key))
			}, func() { shown.Get() })
		})
	})
}
