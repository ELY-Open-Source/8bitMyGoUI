package data

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// FilterBar toggles filter chips; CLEAR turns them all off.
func FilterBar[V ui.ListValue[input.Option]](label string, filters V, on *ui.Signal[[]string]) ui.Element {
	need("FilterBar", label, "filters", filters)
	need("FilterBar", label, "on signal", on)
	k := pixel.K()
	row := ui.Row().Style(s.Gap(k.D(4)), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	set := func(ids []string) {
		on.Set(ids)
		slog.Debug("8bit: filters", "label", label, "on", len(ids))
		row.SetChanged()
	}
	row.Children(func() {
		pixel.For(filters, func(f input.Option) string { return f.ID }, func(f input.Option) {
			has := func() bool { return slices.Contains(on.Get(), f.ID) }
			chip := ui.NewSignal(ui.Untrack(has))
			ui.Watch(has, func(now, _ bool) { chip.Set(now) })
			el := input.Toggle(f.Label, chip, input.ToggleOptions{Size: input.Small})
			el.OnChange(func() {
				next := slices.DeleteFunc(slices.Clone(on.Peek()), func(id string) bool { return id == f.ID })
				if chip.Peek() {
					next = append(next, f.ID)
				}
				set(next)
			})
		})
		none := func() bool { return len(on.Get()) == 0 }
		clr := input.Button(k.Msg("clear"), func() { set(nil) }, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Ghost)}).Disabled(none)
		pixel.Park(clr, none)
	})
	return row
}
