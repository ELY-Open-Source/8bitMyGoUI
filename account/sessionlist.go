package account

import (
	"log/slog"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Session is a signed-in device and when it was seen.
type Session struct {
	ID, Device string
	Icon       *pixel.Sprite
	Seen       time.Time
	Current    bool
}

type SessionListOptions struct {
	// Width is in dots; zero means 240.
	Width int
}

// SessionList lists signed-in devices, each with SIGN OUT.
func SessionList[V ui.ListValue[Session]](text string, sessions V, onSignOut func(id string), o SessionListOptions) ui.Element {
	need("SessionList", text, "onSignOut", onSignOut)
	k := pixel.K()
	id := func(s Session) string { return s.ID }
	all := listed("SessionList", text, "sessions", sessions, id, "account: SessionList has %q twice")
	root := ui.Column().Style(style.Width(k.D(pixel.Or("SessionList Width", o.Width, 240))), style.Gap(k.D(4))).Role(ui.RoleList).Label(text)
	root.Children(func() {
		// Rows are keyed by ID, so focus follows its row.
		pixel.For(all, id, func(first Session) {
			now := ui.NewMemo(func() Session {
				list := all.Get()
				if i := slices.IndexFunc(list, func(s Session) bool { return s.ID == first.ID }); i >= 0 {
					return list[i]
				}
				return first
			})
			ui.Row().Style(style.Width(style.Fill), style.Gap(k.D(4)), style.Align(style.Center)).Role(ui.RoleListItem).Children(func() {
				pixel.DynamicOn(now.Get, func(s Session) {
					if s.Icon != nil {
						art := ui.Box().Style(style.Width(k.D(s.Icon.W)), style.Height(k.D(s.Icon.H)))
						pixel.Paint(k, art, func(g pixel.Canvas) { g.Sprite(0, 0, s.Icon, 0, pixel.Ink, 1) }, nil)
					}
					ui.Column().Style(style.Grow(1)).Children(func() {
						pixel.Text(s.Device, pixel.TextOptions{MaxLines: 1})
						// This device is here now; others say when.
						if s.Current {
							pixel.Text(k.Msg("this_device"), pixel.TextOptions{Slot: pixel.Good})
						} else {
							datetime.RelativeTime(s.Seen, datetime.RelativeTimeOptions{})
						}
					})
				})
				// Only a new name remakes the button.
				pixel.DynamicOn(func() string { return now.Get().Device }, func(device string) {
					input.Button(k.Msg("sign_out"), func() {
						list := all.Peek()
						slog.Debug("8bit: session list sign out", "label", text, "session", slices.IndexFunc(list, func(s Session) bool { return s.ID == first.ID }))
						onSignOut(first.ID)
					}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Danger), Label: k.Msg("sign_out") + " " + device})
				})
			})
		})
	})
	return root
}
