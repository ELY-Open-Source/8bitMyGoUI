package input

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SearchFieldOptions struct {
	Placeholder string
	Width       int
	// OnSubmit hears Enter.
	OnSubmit func(text string)
}

// SearchField has a magnifier; Escape clears, Enter submits.
func SearchField(label string, value *ui.Signal[string], o SearchFieldOptions) (root, editor ui.Element) {
	needs("SearchField", label, "value signal", value)
	root, editor = field(value, pixel.EditorOptions{Label: label, Placeholder: o.Placeholder, OnSubmit: submitted(label, o.OnSubmit)}, o.Width, nil, icon.Search, nil)
	forward(editor, root)
	editor.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape || value.Peek() == "" {
			return false
		}
		value.Set("")
		root.SetChanged()
		return true
	})
	return root, editor
}
