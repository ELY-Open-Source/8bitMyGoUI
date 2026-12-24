package input

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PasswordInputOptions struct {
	Placeholder string
	MaxLength   int
	Width       int
	// RevealLabel names the eye button; zero means "Show".
	RevealLabel string
	// OnSubmit hears Enter.
	OnSubmit func(text string)
}

// PasswordInput masks with ★; the eye button shows the text.
func PasswordInput(text string, value *ui.Signal[string], o PasswordInputOptions) (root, editor ui.Element) {
	needs("PasswordInput", text, "value signal", value)
	shown := ui.NewSignal(false)
	mask := func() rune {
		if shown.Get() {
			return 0
		}
		return '★'
	}
	eye := func() *pixel.Sprite {
		if shown.Get() {
			return icon.EyeOff
		}
		return icon.Eye
	}
	eo := pixel.EditorOptions{Label: text, Placeholder: o.Placeholder, MaxLength: o.MaxLength, Mask: mask, OnSubmit: submitted(text, o.OnSubmit)}
	root, editor = field(value, eo, o.Width, nil, nil, func() {
		IconButton(eye, label(o.RevealLabel, "Show"), func() { shown.Set(!shown.Peek()) }, IconButtonOptions{Variant: pixel.Fixed(Ghost), Size: Small})
	})
	forward(editor, root)
	return root, editor
}
