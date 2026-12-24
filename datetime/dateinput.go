package datetime

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// DateInput shows YYYY-MM-DD; a press opens a calendar under it.
func DateInput(text string, date *ui.Signal[time.Time]) ui.Element {
	needs("DateInput", text, "date signal", date)
	k, c := pixel.K(), ui.Current()
	el := pixel.Shell(ui.ButtonBase().Role(ui.RolePopUpButton).Label(text))
	open := ui.NewSignal(false)
	// inside is focus in the calendar; held, as it shut.
	inside, held := false, false
	el.OnClick(func() { open.Set(!open.Peek()) })
	ui.Watch(open.Get, func(on, was bool) {
		if on != was {
			slog.Debug("8bit: date input popup", "label", text, "open", on)
		}
	})
	shown := ui.NewMemo(func() string { return date.Get().Format("2006-01-02") })
	el.Description(shown)
	el.Style(style.Width(func() float32 { return k.D(pixel.Measure(shown.Get()) + 24) }), style.Height(k.D(pixel.LineHeight+6)))
	// Closing with the field, its focus parks as the field's.
	shut := func(off bool) {
		switch {
		case off && open.Peek():
			c.Post(func() {
				if open.Peek() {
					held = inside
					open.Set(false)
				}
			})
		case !off && held:
			held = false
			c.Post(func() {
				// Focus comes back unless something else took it.
				if !c.Root().FocusWithin() && !c.FocusInOverlay() {
					el.Focus()
				}
			})
		}
	}
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st := g.State(el)
		shut(st.Disabled || k.Inert().Peek())
		g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
		g.Text(4, 3, shown.Peek(), pixel.Ink, 1)
		g.Sprite(g.W-icon.Calendar.W-4, (g.H-icon.Calendar.H)/2, icon.Calendar, 0, pixel.Faint, 1)
		g.Finish(st)
	}, func() {
		shown.Get()
		open.Get()
		k.Inert().Get()
	})
	pixel.PopoverBase(el, open, func(panel ui.Element) {
		panel.Style(style.Padding(k.D(5)))
		pixel.Paint(k, panel, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Face) }, nil)
		panel.Children(func() {
			body := ui.Column().Disabled(k.Inert().Get)
			inside = false
			type focus struct{ in, off bool }
			ui.Watch(func() focus { return focus{body.FocusWithin(), k.Inert().Get()} }, func(f, _ focus) {
				// A veil drops the focus: keep what it was.
				if !f.off {
					inside = f.in
				}
			})
			body.Children(func() {
				_, grid := month(text, date, func(d time.Time) look { return look{chosen: sameDay(d, date.Peek())} }, nil, func(changed, picked bool) {
					if changed {
						slog.Debug("8bit: date input", "label", text, "date", date.Peek().Format("2006-01-02"))
						el.SetChanged()
					}
					if picked {
						open.Set(false)
					}
				})
				grid.AutoFocus()
			})
		})
	})
	return el
}
