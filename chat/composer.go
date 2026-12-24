package chat

import (
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ComposerOptions struct {
	Placeholder string
	// Width is in dots, zero 160; Lines zero means 2.
	Width, Lines int
}

// Composer: Enter or SEND ▶ sends; Shift+Enter breaks lines.
func Composer(text string, value *ui.Signal[string], onSend func(text string), o ComposerOptions) ui.Element {
	need("Composer", text, "value signal", value)
	need("Composer", text, "onSend", onSend)
	k := pixel.K()
	lines := pixel.Or("Composer Lines", o.Lines, 2)
	root := ui.Row().Style(style.Gap(k.D(4)), style.Align(style.End))
	var editor ui.Element
	empty := func(s string) bool { return strings.TrimSpace(s) == "" }
	send := func() {
		sent := value.Peek()
		if empty(sent) {
			return
		}
		value.Set("")
		// Send turns off under the focus.
		editor.Focus()
		slog.Debug("8bit: composer sent", "label", text, "runes", utf8.RuneCountInString(sent))
		root.SetChanged()
		onSend(sent)
	}
	return root.Children(func() {
		var field ui.Element
		field, editor = input.TextArea(text, value, input.TextAreaOptions{Placeholder: o.Placeholder, Width: o.Width, Lines: lines, EnterSends: true, OnSubmit: func(string) { send() }})
		field.OnChange(func() {
			slog.Debug("8bit: composer changed", "label", text, "runes", utf8.RuneCountInString(value.Peek()))
			root.SetChanged()
		})
		input.Button(k.Msg("send"), send, input.ButtonOptions{}).Disabled(ui.NewMemo(func() bool { return empty(value.Get()) }))
	})
}
