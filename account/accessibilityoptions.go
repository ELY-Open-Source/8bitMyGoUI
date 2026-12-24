package account

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Access is how a player wants motion and dots.
type Access struct {
	// Reduce goes to pixel.Settings.Reduce, Dot to Settings.Dot.
	Reduce bool
	Dot    int
}

// AccessibilityOptions sets Reduce Motion and the dot size, 1–4.
func AccessibilityOptions(text string, a *ui.Signal[Access]) ui.Element {
	need("AccessibilityOptions", text, "access signal", a)
	k := pixel.K()
	reduce, dot := ui.NewSignal(false), ui.NewSignal("")
	ui.Watch(a.Get, func(v, _ Access) {
		if v.Dot < 1 || v.Dot > 4 {
			panic(fmt.Sprintf("account: AccessibilityOptions dot %d outside 1–4", v.Dot))
		}
		reduce.Set(v.Reduce)
		dot.Set(strconv.Itoa(v.Dot))
	})
	root := ui.Column().Style(style.Gap(k.D(6))).Role(ui.RoleGroup).Label(text)
	edit := func(set func(v *Access)) {
		v := a.Peek()
		set(&v)
		if v == a.Peek() {
			return
		}
		a.Set(v)
		slog.Debug("8bit: accessibility options", "label", text, "reduce", v.Reduce, "dot", v.Dot)
		root.SetChanged()
	}
	root.Children(func() {
		sw := input.Switch(k.Msg("reduce_motion"), reduce, input.SwitchOptions{})
		sw.OnChange(func() { edit(func(v *Access) { v.Reduce = reduce.Peek() }) })
		ui.Row().Style(style.Gap(k.D(6)), style.Align(style.Center)).Children(func() {
			mark(k, k.Msg("dot_size"), pixel.Ink, 0)
			sizes := []input.Option{{ID: "1", Label: "1"}, {ID: "2", Label: "2"}, {ID: "3", Label: "3"}, {ID: "4", Label: "4"}}
			input.Segmented(k.Msg("dot_size"), sizes, dot).OnChange(func() {
				// The IDs are the digits above.
				n := int(dot.Peek()[0] - '0')
				edit(func(v *Access) { v.Dot = n })
			})
		})
	})
	return root
}
