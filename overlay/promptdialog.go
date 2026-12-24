package overlay

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PromptDialogOptions struct {
	Placeholder string
	MaxLength   int
	// Disabled follows; Escape and a press outside still close.
	Disabled func() bool
	// OnAction hears "ok" or "cancel" after the dialog closed.
	OnAction func(id string)
	// OnClose runs after Escape or a press outside.
	OnClose func()
}

// PromptDialog asks for a line, as ENTER YOUR NAME.
func PromptDialog(title string, value *ui.Signal[string], open *ui.Signal[bool], o PromptDialogOptions) {
	who := named("PromptDialog", title)
	need(who, "value", value)
	need(who, "open", open)
	k, disabled := pixel.K(), pixel.Flag(o.Disabled)
	shown := pixel.Dismissed(open, func() {
		slog.Debug("8bit: prompt", "title", title, "submitted", false)
		if o.OnClose != nil {
			o.OnClose()
		}
	})
	answer := func(id string) {
		slog.Debug("8bit: prompt", "title", title, "submitted", id == "ok")
		open.Set(false)
		if o.OnAction != nil {
			o.OnAction(id)
		}
	}
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		dim(back, backSlot, 8)
		panel.Label(title).Style(s.Width(k.D(220)))
		layout.Window(layout.WindowOptions{Title: func() string { return title }}, func() {
			veiled(disabled.Get, func() {
				_, editor := input.TextInput(title, value, input.TextInputOptions{Placeholder: o.Placeholder, MaxLength: o.MaxLength, Width: 196,
					OnSubmit: func(string) {
						if !disabled.Peek() {
							answer("ok")
						}
					}})
				editor.AutoFocus()
				actions([]Action{{ID: "cancel", Label: k.Msg("cancel")}, {ID: "ok", Label: k.Msg("ok")}}, disabled.Get, answer)
			}, s.Gap(k.D(6)), s.Align(s.Stretch))
		})
	})
}
