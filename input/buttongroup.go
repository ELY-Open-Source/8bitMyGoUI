package input

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ButtonGroupOptions struct {
	Variant Variant
	Size    Size
	// Label names the group for assistive technology.
	Label string
}

// ButtonGroup joins buttons as one Tab stop; arrows move.
func ButtonGroup[V ui.ListValue[Option]](options V, onClick func(id string), o ButtonGroupOptions) ui.Element {
	needs("ButtonGroup", o.Label, "onClick", onClick)
	if fixed, ok := any(options).([]Option); ok && len(fixed) == 0 {
		panic(fmt.Sprintf("input: ButtonGroup %q requires non-empty options", o.Label))
	}
	o.Variant.check()
	h, pad, top, sc := o.Size.metrics()
	k, all := pixel.K(), listed("ButtonGroup", o.Label, options)
	return ui.Row().Role(ui.RoleToolbar).Label(o.Label).FocusGroup(ui.Horizontal).Children(func() {
		each(all, func(id string, label *ui.Memo[string]) {
			first := firstOf(all, id)
			el := pixel.Shell(ui.ButtonBase().Label(label))
			el.Style(style.Height(k.D(h)), style.Width(func() float32 { return k.D(pixel.Measure(label.Get())*sc + 2*pad) }),
				style.MarginLeft(func() float32 {
					if first.Get() {
						return 0
					}
					return k.D(-1)
				}))
			el.OnClick(func() {
				slog.Debug("8bit: button group", "label", label.Peek())
				onClick(id)
			})
			pixel.Paint(k, el, func(g pixel.Canvas) {
				st := g.State(el)
				ink, dy := face(g, o.Variant, st, false)
				g.Text(pad, top+dy, label.Peek(), ink, sc)
				g.Finish(st)
			}, func() { label.Get() })
		})
	})
}
