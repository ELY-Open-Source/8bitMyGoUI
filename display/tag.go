package display

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var cross = pixel.MustSprite(`
	#...#
	.#.#.
	..#..
	.#.#.
	#...#
`)

type TagOptions struct {
	Icon *pixel.Sprite
	// Removable adds a × that reports to OnRemove.
	Removable bool
	// OnRemove hears the ×; the caller takes the tag away.
	OnRemove func()
	// Slot is the chip fill; zero means Face.
	Slot pixel.Slot
}

// Tag is a chip with text, icon and remove box.
func Tag[L ui.StringValue](label L, o TagOptions) ui.Element {
	text := words("Tag", "label", label)
	k, fill := pixel.K(), slotOr(who("Tag", text.Peek()), o.Slot, pixel.Face)
	el := ui.Row().Role(ui.RoleGroup).Label(text)
	el.Style(s.Height(k.D(pixel.LineHeight+2)), s.Padding(0, k.D(4)), s.Gap(k.D(3)))
	ready := false
	pixel.Paint(k, el, func(g pixel.Canvas) {
		if g.W >= 3 && g.H >= 3 {
			g.Frame(0, 0, g.W, g.H, pixel.Notched, fill)
		}
	}, func() {
		text.Get()
		ready = true
	})
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !ready {
			return
		}
		if g := k.Canvas(p, r); g.State(el).Disabled {
			g.Checker(0, 0, g.W, g.H, fill)
		}
	})
	return el.Children(func() {
		if o.Icon != nil {
			Icon(o.Icon, IconOptions{})
		}
		pixel.Text(text, pixel.TextOptions{})
		if o.Removable {
			removeBox(func() string { return k.Msg("remove") + " " + text.Get() }, func() {
				slog.Debug("8bit: tag removed", "label", text.Peek())
				if o.OnRemove != nil {
					o.OnRemove()
				}
			})
		}
	})
}

// removeBox is the × that removes a tag.
func removeBox(name func() string, onClick func()) {
	k := pixel.K()
	el := pixel.Shell(ui.ButtonBase().Label(name)).OnClick(onClick).Style(s.Size(k.D(9)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st := g.State(el)
		if st.Hover || st.Press {
			g.Rect(0, 0, g.W, g.H, pixel.Shade)
		}
		g.Sprite(2, 2, cross, 0, pixel.Ink, 1)
		if st.Focus {
			g.FocusMark(0, 0, g.W, g.H)
		}
	}, func() { name() })
}
