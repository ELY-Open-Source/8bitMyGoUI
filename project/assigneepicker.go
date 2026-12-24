package project

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

const seatW, seatH = 52, 4 + 32 + 2 + pixel.LineHeight + 2

// AssigneePicker lines up the party; "" is the empty seat.
func AssigneePicker[V ui.ListValue[input.Option]](text string, party V, chosen *ui.Signal[string]) ui.Element {
	need("AssigneePicker", text, "party", party)
	need("AssigneePicker", text, "chosen signal", chosen)
	k, read := pixel.K(), reader[input.Option](party)
	bad := func(list []input.Option, at string) {
		panic(fmt.Sprintf("project: AssigneePicker has %d members, %q chosen", len(list), at))
	}
	if fixedEmpty[input.Option](party) {
		bad(nil, chosen.Peek())
	}
	ui.Effect(func() {
		list, at, seen := read(), chosen.Get(), map[string]bool{}
		for _, m := range list {
			if m.ID == "" || m.Label == "" {
				bad(list, at)
			}
			unique("AssigneePicker", text, seen, m.ID)
		}
		if at != "" && !slices.ContainsFunc(list, func(m input.Option) bool { return m.ID == at }) {
			bad(list, at)
		}
	})
	row := ui.Row().Style(s.Gap(k.D(4))).FocusGroup(ui.Horizontal).Role(ui.RoleRadioGroup).Label(text)
	seat := func(id, name string) {
		el := pixel.Shell(ui.RadioBase(chosen, id).Label(name))
		el.Style(s.Width(k.D(seatW)), s.Height(k.D(seatH)))
		el.OnChange(func() {
			slog.Debug("8bit: assignee", "label", text, "member", chosen.Peek())
			row.SetChanged()
		})
		pixel.Paint(k, el, func(g pixel.Canvas) {
			g.Frame(0, 0, seatW, seatH, pixel.Raised, pixel.Face)
			if id == "" {
				g.Veil(10, 4, 32, 32, pixel.Shade, 8)
			} else {
				display.Face(g, 10, 4, name, 2)
			}
			ink := pixel.Ink
			if chosen.Peek() == id {
				ink = pixel.Accent
				g.Rect(0, 0, seatW, 2, pixel.Accent)
				g.Rect(0, seatH-2, seatW, 2, pixel.Accent)
			}
			l := pixel.Wrap(name, seatW-4, 1)[0]
			g.Text((seatW-pixel.Measure(l))/2, 38, l, ink, 1)
			g.Finish(g.State(el))
		}, func() { chosen.Get() })
	}
	return row.Children(func() {
		seat("", k.Msg("nobody"))
		pixel.For(party, func(m input.Option) string { return m.ID }, func(m input.Option) { seat(m.ID, m.Label) })
	})
}
