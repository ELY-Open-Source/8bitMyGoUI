package input

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Segmented joins segments choosing one ID; arrows move.
func Segmented[V ui.ListValue[Option]](text string, options V, selected *ui.Signal[string]) ui.Element {
	needs("Segmented", text, "selected signal", selected)
	k, all := pixel.K(), listed("Segmented", text, options)
	var root ui.Element
	root = ui.RadioGroup(func() {
		each(all, func(id string, label *ui.Memo[string]) {
			on, first := ui.NewMemo(func() bool { return selected.Get() == id }), firstOf(all, id)
			el := pixel.Shell(ui.RadioBase(selected, id).Label(label))
			el.Style(style.Width(func() float32 { return k.D(pixel.Measure(label.Get()) + 12) }), style.Height(k.D(pixel.LineHeight+4)))
			el.OnChange(func() {
				slog.Debug("8bit: segmented", "label", text, "selected", id)
				root.SetChanged()
			})
			pixel.Paint(k, el, func(g pixel.Canvas) {
				st, ink := g.State(el), pixel.Ink
				switch {
				case on.Peek():
					g.Rect(1, 1, g.W-2, g.H-2, pixel.Accent)
					ink = pixel.AccentInk
				case st.Hover:
					g.Rect(1, 1, g.W-2, g.H-2, pixel.Lit)
				}
				if !first.Peek() {
					g.VLine(0, 1, g.H-2, pixel.Edge)
				}
				g.Text(6, 2, label.Peek(), ink, 1)
				g.Finish(st)
			}, func() {
				on.Get()
				first.Get()
				label.Get()
			})
		})
	})
	root.Label(text).Style(style.Direction(style.Horizontal), style.Gap(0), style.Width(func() float32 {
		w := 0
		for _, opt := range all.Get() {
			w += pixel.Measure(opt.Label) + 12
		}
		return k.D(w)
	}))
	pixel.Paint(k, root, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Notched, pixel.Face) }, nil)
	return root
}
