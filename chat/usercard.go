package chat

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type UserCardOptions struct {
	Title string
	// Status follows; nil is the zero.
	Status func() display.Status
	// Actions are the buttons along the bottom.
	Actions []input.Option
	// OnAction hears the action clicked.
	OnAction func(id string)
	// Width is in dots; zero means 160.
	Width int
}

// UserCard shows an avatar, name, title and action buttons.
func UserCard(name string, o UserCardOptions) ui.Element {
	k := pixel.K()
	w := pixel.Or("UserCard Width", o.Width, 160)
	status := pixel.Flag(o.Status)
	actionID := func(a input.Option) string { return a.ID }
	unique("UserCard", name, o.Actions, actionID)
	el := ui.Column().Style(style.Width(k.D(w)), style.Padding(k.D(6)), style.Gap(k.D(5))).Role(ui.RoleGroup).Label(name)
	pixel.Paint(k, el, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Face) }, nil)
	return el.Children(func() {
		ui.Row().Style(style.Gap(k.D(6)), style.Align(style.Center)).Children(func() {
			display.Avatar(name, display.AvatarOptions{Scale: 2})
			ui.Column().Style(style.Gap(k.D(1))).Children(func() {
				ui.Row().Style(style.Gap(k.D(3)), style.Align(style.Center)).Children(func() {
					pixel.Text(line(name, w-62), pixel.TextOptions{})
					display.StatusDot(status.Get, display.StatusDotOptions{})
				})
				if o.Title != "" {
					pixel.Text(line(o.Title, w-50), pixel.TextOptions{Slot: pixel.Faint})
				}
			})
		})
		if len(o.Actions) == 0 {
			return
		}
		ui.Row().Style(style.Gap(k.D(3))).FocusGroup(ui.Horizontal).Children(func() {
			pixel.For(o.Actions, actionID, func(a input.Option) {
				input.Button(a.Label, func() {
					slog.Debug("8bit: usercard action", "name", name, "action", a.Label)
					if o.OnAction != nil {
						o.OnAction(a.ID)
					}
				}, input.ButtonOptions{Size: input.Small})
			})
		})
	})
}
