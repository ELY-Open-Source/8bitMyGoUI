package overlay

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type ConfirmDialogOptions struct {
	// Disabled follows; Escape and a press outside still close.
	Disabled func() bool
	// OnAction hears "yes" or "no" after the dialog closed.
	OnAction func(id string)
	// OnClose runs after Escape or a press outside.
	OnClose func()
}

// ConfirmDialog asks ARE YOU SURE? with YES / NO.
func ConfirmDialog[M ui.StringValue](message M, open *ui.Signal[bool], o ConfirmDialogOptions) {
	need("ConfirmDialog", "message", message)
	words := pixel.Str(message)
	need(named("ConfirmDialog", words.Peek()), "open", open)
	k, disabled := pixel.K(), pixel.Flag(o.Disabled)
	shown := pixel.Dismissed(open, func() {
		slog.Debug("8bit: confirm", "message", words.Peek(), "yes", false)
		if o.OnClose != nil {
			o.OnClose()
		}
	})
	answer := func(id string) {
		slog.Debug("8bit: confirm", "message", words.Peek(), "yes", id == "yes")
		open.Set(false)
		if o.OnAction != nil {
			o.OnAction(id)
		}
	}
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		dim(back, backSlot, 8)
		panel.Label(k.Msg("sure")).Description(words).Style(s.Width(k.D(180)))
		cur := ui.NewSignal(1)
		layout.Window(layout.WindowOptions{Title: func() string { return k.Msg("sure") }}, func() {
			veiled(disabled.Get, func() {
				text.Paragraph(words, text.ParagraphOptions{})
				ui.Box().Style(s.Height(k.D(6)))
				yesNo := []Action{{ID: "yes", Label: k.Msg("yes")}, {ID: "no", Label: k.Msg("no")}}
				choose(k.Msg("sure"), func() []Action { return yesNo }, cur, false, answer)
			}, s.Align(s.Stretch))
		})
	})
}
