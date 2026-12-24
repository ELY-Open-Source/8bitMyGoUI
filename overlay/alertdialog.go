package overlay

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type AlertDialogOptions struct {
	// Icon heads the message; nil means a warning sign.
	Icon *pixel.Sprite
	// Buttons are the answers; nil means OK, with ID "ok".
	Buttons []Action
	// Default is the button Enter presses.
	Default int
	// Disabled follows; Escape and a press outside still close.
	Disabled func() bool
	// OnAction runs after the dialog closed.
	OnAction func(id string)
	// OnClose runs after Escape or a press outside.
	OnClose func()
}

// AlertDialog asks for an answer; Enter presses the default.
func AlertDialog[T, M ui.StringValue](title T, message M, open *ui.Signal[bool], o AlertDialogOptions) {
	need("AlertDialog", "title", title)
	name := pixel.Str(title)
	who := named("AlertDialog", name.Peek())
	need(who, "message", message)
	need(who, "open", open)
	k, words, disabled := pixel.K(), pixel.Str(message), pixel.Flag(o.Disabled)
	buttons, art := o.Buttons, o.Icon
	if buttons == nil {
		buttons = []Action{{ID: "ok", Label: k.Msg("ok")}}
	}
	if art == nil {
		art = icon.Warning
	}
	if o.Default < 0 || o.Default >= len(buttons) {
		panic(fmt.Sprintf("overlay: AlertDialog Default %d of %d buttons", o.Default, len(buttons)))
	}
	var ids []string
	for _, b := range buttons {
		ids = append(ids, b.ID)
	}
	checkIDs(who, ids)
	shown := pixel.Dismissed(open, func() {
		slog.Debug("8bit: alert", "title", name.Peek(), "closed", true)
		if o.OnClose != nil {
			o.OnClose()
		}
	})
	press := func(id string) {
		slog.Debug("8bit: alert", "title", name.Peek(), "pressed", id)
		open.Set(false)
		if o.OnAction != nil {
			o.OnAction(id)
		}
	}
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		dim(back, backSlot, 8)
		panel.Role(ui.RoleAlertDialog).Label(name).Description(words).Style(s.Width(k.D(220)))
		panel.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key != ui.KeyEnter || ev.Mods != 0 || disabled.Peek() || k.Inert().Peek() {
				return false
			}
			press(buttons[o.Default].ID)
			return true
		})
		layout.Window(layout.WindowOptions{Title: name.Get}, func() {
			veiled(disabled.Get, func() {
				ui.Row().Style(s.Gap(k.D(8))).Children(func() {
					sign := ui.Box().Style(s.Size(k.D(art.W*2), s.Length(k.D(art.H*2))), s.Shrink(0))
					pixel.Paint(k, sign, func(g pixel.Canvas) { g.Sprite(0, 0, art, 0, pixel.Warn, 2) }, nil)
					ui.Column().Style(s.Grow(1)).Children(func() { text.Paragraph(words, text.ParagraphOptions{}) })
				})
				ui.Row().Style(s.Gap(k.D(4)), s.Justify(s.End), s.Padding(k.D(6), 0, 0, 0)).Children(func() {
					for i, b := range buttons {
						v := input.Normal
						if i == o.Default {
							v = input.Primary
						}
						el := input.Button(b.Label, func() { press(b.ID) }, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(v)})
						if i == o.Default {
							el.AutoFocus()
						}
					}
				})
			}, s.Align(s.Stretch))
		})
	})
}
