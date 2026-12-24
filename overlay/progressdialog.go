package overlay

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ProgressDialogOptions struct {
	// Disabled follows; Escape and a press outside still close.
	Disabled func() bool
	// OnAction hears "cancel" after the dialog closed.
	OnAction func(id string)
	// OnClose runs after Escape or a press outside.
	OnClose func()
}

// ProgressDialog holds the view on a progress bar with CANCEL.
func ProgressDialog[V ui.FloatValue](title string, value V, open *ui.Signal[bool], o ProgressDialogOptions) {
	who := named("ProgressDialog", title)
	need(who, "value", value)
	need(who, "open", open)
	k, disabled, done := pixel.K(), pixel.Flag(o.Disabled), pixel.Num(value)
	canceled := func() { slog.Debug("8bit: progress canceled", "title", title, "value", done.Peek()) }
	shown := pixel.Dismissed(open, func() {
		canceled()
		if o.OnClose != nil {
			o.OnClose()
		}
	})
	answer := func(id string) {
		canceled()
		open.Set(false)
		if o.OnAction != nil {
			o.OnAction(id)
		}
	}
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		dim(back, backSlot, 8)
		panel.Label(title).Style(s.Width(k.D(200)))
		layout.Window(layout.WindowOptions{Title: func() string { return title }}, func() {
			veiled(disabled.Get, func() {
				feedback.Progress(title, value, feedback.ProgressOptions{})
				actions([]Action{{ID: "cancel", Label: k.Msg("cancel")}}, disabled.Get, answer)
			}, s.Gap(k.D(6)), s.Align(s.Stretch))
		})
	})
}
