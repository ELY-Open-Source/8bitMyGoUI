package input

import (
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type MultiSelectOptions struct {
	// Width is in dots; zero means 160.
	Width int
}

// MultiSelect checks many options in a popup; tags show them.
func MultiSelect[V ui.ListValue[Option]](text string, chosen *ui.Signal[[]string], options V, o MultiSelectOptions) ui.Element {
	needs("MultiSelect", text, "chosen signal", chosen)
	k, all, open := pixel.K(), listed("MultiSelect", text, options), ui.NewSignal(false)
	shown := ui.NewMemoFunc(func() []string {
		var out []string
		for _, id := range chosen.Get() {
			out = append(out, labelOf(all.Get(), id))
		}
		return out
	}, slices.Equal[[]string])
	el := pixel.Shell(ui.ButtonBase().Role(ui.RolePopUpButton).Label(text))
	el.Description(func() string { return strings.Join(shown.Get(), ", ") })
	el.Style(style.Width(k.D(pixel.Or("MultiSelect Width", o.Width, 160))), style.Height(k.D(pixel.LineHeight+4)))
	el.OnClick(func() { open.Set(!open.Peek()) })
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyDown || open.Peek() {
			return false
		}
		open.Set(true)
		return true
	})
	shut := shutter(el, open)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st := g.State(el)
		shut(st.Disabled || k.Inert().Peek())
		ink, dy := face(g, Normal, st, open.Peek())
		if len(shown.Peek()) == 0 {
			g.Text(6, 2+dy, text, pixel.Faint, 1)
		}
		tags(g, shown.Peek(), 3, 2+dy, g.W-14)
		g.Sprite(g.W-10, (g.H-tinyDown.H)/2+dy, tinyDown, 0, ink, 1)
		g.Finish(st)
	}, func() {
		open.Get()
		shown.Get()
	})
	pixel.PopoverBase(el, open, func(panel ui.Element) {
		menu(panel, func() {
			opening := true
			ui.Column().Style(style.Gap(k.D(1))).FocusGroup(ui.Vertical).Children(func() {
				each(all, func(id string, label *ui.Memo[string]) {
					on := holds(chosen, id)
					item := turner(ui.RoleCheckBox, label, on, func() {
						to := flip(chosen.Peek(), id)
						chosen.Set(to)
						slog.Debug("8bit: multiselect", "label", text, "chosen", to)
						el.SetChanged()
					})
					if opening {
						item.AutoFocus()
						opening = false
					}
					boxed(item, 14, label, ticked(on.Get))
				})
			})
			opening = false
		})
	})
	return el
}

// tags draws chips left to right; +N counts the overflow.
func tags(g pixel.Canvas, all []string, x, y, right int) {
	for i, t := range all {
		w := pixel.Measure(t) + 6
		room := right
		if i < len(all)-1 {
			room -= pixel.MicroWidth("+"+strconv.Itoa(len(all)-i-1)) + 2
		}
		if x+w > room {
			g.Micro(x, y+5, "+"+strconv.Itoa(len(all)-i), pixel.Ink, 1)
			return
		}
		g.Frame(x, y, w, pixel.LineHeight, pixel.Notched, pixel.Lit)
		g.Text(x+3, y, t, pixel.Ink, 1)
		x += w + 2
	}
}
