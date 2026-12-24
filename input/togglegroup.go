package input

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ToggleGroupOptions struct {
	// Single keeps at most one toggle on.
	Single bool
	Size   Size
	Label  string
}

// ToggleGroup joins toggles; on holds the IDs turned on.
func ToggleGroup[V ui.ListValue[Option]](options V, on *ui.Signal[[]string], o ToggleGroupOptions) ui.Element {
	needs("ToggleGroup", o.Label, "on signal", on)
	k, all := pixel.K(), listed("ToggleGroup", o.Label, options)
	h, pad, top, sc := o.Size.metrics()
	root := ui.Row().Role(ui.RoleToolbar).Label(o.Label).FocusGroup(ui.Horizontal)
	return root.Children(func() {
		each(all, func(id string, label *ui.Memo[string]) {
			lit, first := holds(on, id), firstOf(all, id)
			el := turner(ui.RoleToggleButton, label, lit, func() {
				to := flip(on.Peek(), id)
				if o.Single && !lit.Peek() {
					to = []string{id}
				}
				on.Set(to)
				slog.Debug("8bit: toggle group", "on", to)
				root.SetChanged()
			})
			el.Style(style.Width(func() float32 { return k.D(pixel.Measure(label.Get())*sc + 2*pad) }), style.Height(k.D(h)),
				style.MarginLeft(func() float32 {
					if first.Get() {
						return 0
					}
					return k.D(-1)
				}))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				st := g.State(el)
				ink, dy := face(g, Normal, st, lit.Peek())
				g.Text(pad, top+dy, label.Peek(), ink, sc)
				g.Finish(st)
			}, func() {
				lit.Get()
				label.Get()
			})
		})
	})
}
