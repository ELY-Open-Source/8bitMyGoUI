package agent

import (
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PromptBoxOptions struct {
	Placeholder string
	// Width is in dots, zero 240; Lines zero means 3.
	Width, Lines int
}

// PromptBox: Enter or CAST casts the prompt; Shift+Enter breaks lines.
func PromptBox(text string, value *ui.Signal[string], onCast func(prompt string), o PromptBoxOptions) ui.Element {
	need("PromptBox", text, "value", value)
	need("PromptBox", text, "onCast", onCast)
	k := pixel.K()
	w, lines := pixel.Or("PromptBox Width", o.Width, 240), pixel.Or("PromptBox Lines", o.Lines, 3)
	empty := ui.NewMemo(func() bool { return strings.TrimSpace(value.Get()) == "" })
	root := ui.Column().Style(style.Gap(k.D(4)), style.Align(style.End))
	root.Children(func() {
		var editor ui.Element
		cast := func() {
			prompt := value.Peek()
			if strings.TrimSpace(prompt) == "" {
				return
			}
			value.Set("")
			root.SetChanged()
			editor.Focus()
			slog.Debug("8bit: prompt cast", "label", text, "runes", utf8.RuneCountInString(prompt))
			onCast(prompt)
		}
		var field ui.Element
		field, editor = input.TextArea(text, value, input.TextAreaOptions{Placeholder: o.Placeholder, Width: w, Lines: lines,
			EnterSends: true, OnSubmit: func(string) { cast() }})
		field.OnChange(func() { root.SetChanged() })
		b := input.Button(k.Msg("cast"), cast, input.ButtonOptions{Variant: pixel.Fixed(input.Primary), Icon: pixel.Fixed(icon.Sparkle)})
		b.Disabled(empty)
		pixel.Park(b, empty.Get)
	})
	return root
}
