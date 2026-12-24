package data

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Property is one row; set exactly one value.
type Property struct {
	ID, Name string
	Text     *ui.Signal[string]
	Number   *ui.Signal[float64]
	Switch   *ui.Signal[bool]
	// Min and Max bound Number as NumberInput's do.
	Min, Max float64
}

type PropertyGridOptions struct {
	// NameWidth is the names' column in dots; zero means 80.
	NameWidth int
}

// PropertyGrid edits named text, number and switch values.
func PropertyGrid[V ui.ListValue[Property]](label string, props V, o PropertyGridOptions) ui.Element {
	need("PropertyGrid", label, "props", props)
	k := pixel.K()
	nw := pixel.Or("PropertyGrid NameWidth", o.NameWidth, 80)
	col := ui.Column().Style(s.Gap(k.D(2))).Role(ui.RoleGroup).Label(label)
	changed := func() {
		slog.Debug("8bit: property grid", "label", label)
		col.SetChanged()
	}
	col.Children(func() {
		pixel.For(props, func(p Property) string { return p.ID }, func(p Property) {
			ui.Row().Style(s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(k.D(nw)), s.NoShrink(true)).Children(func() {
					pixel.Text(p.Name, pixel.TextOptions{Slot: pixel.Faint})
				})
				switch {
				case p.Text != nil && p.Number == nil && p.Switch == nil:
					el, _ := input.TextInput(p.Name, p.Text, input.TextInputOptions{})
					el.OnChange(changed)
				case p.Number != nil && p.Text == nil && p.Switch == nil:
					el, _ := input.NumberInput(p.Name, p.Number, input.NumberInputOptions{Min: p.Min, Max: p.Max})
					el.OnChange(changed)
				case p.Switch != nil && p.Text == nil && p.Number == nil:
					input.Switch("", p.Switch, input.SwitchOptions{Label: p.Name}).OnChange(changed)
				default:
					panic(fmt.Sprintf("data: Property %q needs exactly one value", p.Name))
				}
			})
		})
	})
	return col
}
