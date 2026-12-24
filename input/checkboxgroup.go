package input

import (
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// CheckboxGroup puts a parent box over children; partial shows mixed.
func CheckboxGroup[L ui.StringValue, V ui.ListValue[Option]](text L, options V, checked *ui.Signal[[]string]) ui.Element {
	read := words("CheckboxGroup", text)
	needs("CheckboxGroup", read.Peek(), "checked signal", checked)
	k, list := pixel.K(), listed("CheckboxGroup", read.Peek(), options)
	// count is how many boxes are checked.
	count := ui.NewMemo(func() (n int) {
		for _, opt := range list.Get() {
			if slices.Contains(checked.Get(), opt.ID) {
				n++
			}
		}
		return n
	})
	all := ui.NewMemo(func() bool { return count.Get() > 0 && count.Get() == len(list.Get()) })
	mixed := ui.NewMemo(func() bool { return count.Get() > 0 && !all.Get() })
	root := ui.Column().Role(ui.RoleGroup).Style(style.Gap(k.D(2)))
	set := func(to []string) {
		checked.Set(to)
		slog.Debug("8bit: checkbox group", "label", read.Peek(), "checked", to)
		root.SetChanged()
	}
	return root.Children(func() {
		parent := turner(ui.RoleCheckBox, read, all, func() {
			// IDs outside the options stay as they are.
			to := slices.Clone(checked.Peek())
			for _, opt := range list.Peek() {
				if slices.Contains(to, opt.ID) == all.Peek() {
					to = flip(to, opt.ID)
				}
			}
			if len(list.Peek()) > 0 {
				set(to)
			}
		}).AccessMixed(mixed)
		boxed(parent, 12, read, ui.NewMemo(func() *pixel.Sprite {
			switch {
			case all.Get():
				return check
			case mixed.Get():
				return dash
			}
			return nil
		}))
		ui.Column().Style(style.Gap(k.D(2)), style.Padding(0, 0, 0, k.D(12))).Children(func() {
			each(list, func(id string, label *ui.Memo[string]) {
				on := holds(checked, id)
				boxed(turner(ui.RoleCheckBox, label, on, func() { set(flip(checked.Peek(), id)) }), 12, label, ticked(on.Get))
			})
		})
	})
}
