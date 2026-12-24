package data

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type AccordionOptions struct {
	// Many lets several sections stay open at once.
	Many bool
}

// Accordion stacks collapsible sections; one stays open unless Many.
func Accordion[V ui.ListValue[input.Option]](label string, sections V, open *ui.Signal[[]string], o AccordionOptions, panel func(id string)) ui.Element {
	need("Accordion", label, "sections", sections)
	need("Accordion", label, "open signal", open)
	need("Accordion", label, "panel", panel)
	k := pixel.K()
	col := ui.Column().Style(s.Gap(k.D(1))).Role(ui.RoleGroup).Label(label)
	col.Children(func() {
		pixel.For(sections, func(it input.Option) string { return it.ID }, func(it input.Option) {
			has := func() bool { return slices.Contains(open.Get(), it.ID) }
			on := ui.NewSignal(ui.Untrack(has))
			ui.Watch(has, func(now, _ bool) { on.Set(now) })
			el := Collapsible(it.Label, on, func() { panel(it.ID) })
			el.OnChange(func() {
				next := slices.DeleteFunc(slices.Clone(open.Peek()), func(id string) bool { return id == it.ID })
				if on.Peek() {
					if !o.Many {
						next = nil
					}
					next = append(next, it.ID)
				}
				open.Set(next)
				slog.Debug("8bit: accordion", "label", label, "open", len(next))
				col.SetChanged()
			})
		})
	})
	return col
}
