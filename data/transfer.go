package data

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TransferOptions struct {
	// Height is each list's in dots; zero means 120.
	Height int
}

// Transfer moves chosen items between lists with → ←.
func Transfer(label string, left, right *ui.Signal[[]input.Option], o TransferOptions) ui.Element {
	need("Transfer", label, "left signal", left)
	need("Transfer", label, "right signal", right)
	k := pixel.K()
	row := ui.Row().Style(s.Gap(k.D(4)), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	id := func(it input.Option) string { return it.ID }
	index := func(list []input.Option, v string) int {
		return slices.IndexFunc(list, func(it input.Option) bool { return it.ID == v })
	}
	// choice keeps a side's chosen place as its items change.
	choice := func(items *ui.Signal[[]input.Option]) *ui.Signal[string] {
		first := ""
		if list := items.Peek(); len(list) > 0 {
			first = list[0].ID
		}
		sel, at := ui.NewSignal(first), 0
		type state struct {
			id   string
			list []input.Option
		}
		ui.WatchFunc(func() state { return state{sel.Get(), items.Get()} }, func(now, _ state) {
			if i := index(now.list, now.id); i >= 0 {
				at = i
			} else if len(now.list) > 0 {
				at = min(at, len(now.list)-1)
				sel.Set(now.list[at].ID)
			}
		}, nil)
		return sel
	}
	lsel, rsel := choice(left), choice(right)
	// side lists one side's items.
	side := func(name string, items *ui.Signal[[]input.Option], sel *ui.Signal[string]) {
		el := List(name, items, id, sel, ListOptions[input.Option]{Height: o.Height}, func(it input.Option) string { return it.Label }, func(it input.Option) {
			pixel.Text(it.Label, pixel.TextOptions{})
		})
		el.Style(s.Width(k.D(100)))
	}
	shift := func(from, to *ui.Signal[[]input.Option], v string) {
		list := from.Peek()
		at := index(list, v)
		if at < 0 {
			return
		}
		to.Set(append(slices.Clone(to.Peek()), list[at]))
		from.Set(slices.Delete(slices.Clone(list), at, at+1))
		slog.Debug("8bit: transfer", "label", label, "left", len(left.Peek()), "right", len(right.Peek()))
		row.SetChanged()
	}
	row.Children(func() {
		side(label+" "+k.Msg("left"), left, lsel)
		ui.Column().Style(s.Gap(k.D(4))).Children(func() {
			arrow := func(name string, art *pixel.Sprite, from, to *ui.Signal[[]input.Option], sel *ui.Signal[string]) {
				none := func() bool { return len(from.Get()) == 0 }
				b := input.IconButton(pixel.Fixed(art), k.Msg(name), func() { shift(from, to, sel.Peek()) }, input.IconButtonOptions{}).Disabled(none)
				pixel.Park(b, none)
			}
			arrow("right", icon.ArrowRight, left, right, lsel)
			arrow("left", icon.ArrowLeft, right, left, rsel)
		})
		side(label+" "+k.Msg("right"), right, rsel)
	})
	return row
}
