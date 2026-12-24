package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FieldOptions struct {
	// Description shows below the control in Faint.
	Description string
	// Error follows; it shows below in Bad, with !.
	Error func() string
}

// Field puts a label above a control, notes below.
func Field(label string, o FieldOptions, control func()) ui.Element {
	needs("Field", label, "control", control)
	k, fault := pixel.K(), pixel.Flag(o.Error)
	return ui.Column().Style(style.Gap(k.D(2))).Role(ui.RoleGroup).Label(label).Children(func() {
		pixel.Text(label, pixel.TextOptions{})
		control()
		if o.Description != "" {
			pixel.Text(o.Description, pixel.TextOptions{Slot: pixel.Faint, Wrap: true})
		}
		pixel.Show(func() bool { return fault.Get() != "" }, func() {
			ui.Row().Style(style.Gap(k.D(3)), style.Align(style.Center)).Children(func() {
				display.Icon(icon.Warning, display.IconOptions{Slot: pixel.Bad})
				pixel.Text(fault, pixel.TextOptions{Slot: pixel.Bad, Wrap: true}).Style(style.Grow(1))
			})
		})
	})
}
