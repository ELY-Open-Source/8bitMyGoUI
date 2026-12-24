package input

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type RadioGroupOptions struct {
	// Row lays the radios out across.
	Row   bool
	Label string
}

// RadioGroup chooses an ID; one Tab stop, arrows choose.
func RadioGroup[V ui.ListValue[Option]](options V, selected *ui.Signal[string], o RadioGroupOptions) ui.Element {
	needs("RadioGroup", o.Label, "selected signal", selected)
	k, all := pixel.K(), listed("RadioGroup", o.Label, options)
	lay := style.Of(style.Direction(style.Vertical), style.Gap(k.D(2)))
	if o.Row {
		lay = style.Of(style.Direction(style.Horizontal), style.Gap(k.D(10)))
	}
	var root ui.Element
	root = ui.RadioGroup(func() {
		each(all, func(id string, label *ui.Memo[string]) {
			radio(label, id, selected).OnChange(func() {
				slog.Debug("8bit: radio group", "selected", id)
				root.SetChanged()
			})
		})
	})
	return root.Label(o.Label).Style(lay)
}
