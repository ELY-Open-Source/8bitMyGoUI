package input

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TextInputOptions struct {
	Placeholder string
	MaxLength   int
	// Width is in dots; zero means 120.
	Width int
	// OnSubmit hears Enter.
	OnSubmit func(text string)
}

// TextInput is a one-line pixel field; editor takes the focus.
func TextInput(label string, value *ui.Signal[string], o TextInputOptions) (root, editor ui.Element) {
	needs("TextInput", label, "value signal", value)
	root, editor = field(value, pixel.EditorOptions{Label: label, Placeholder: o.Placeholder, MaxLength: o.MaxLength, OnSubmit: submitted(label, o.OnSubmit)}, o.Width, nil, nil, nil)
	forward(editor, root)
	return root, editor
}

// field frames an editor in a well with extras.
func field(value *ui.Signal[string], eo pixel.EditorOptions, width int, bad func() bool, icon *pixel.Sprite, after func()) (root, editor ui.Element) {
	k, wrong := pixel.K(), pixel.Flag(bad)
	root = ui.Row().Style(style.Width(k.D(pixel.Or("Width", width, 120))), style.Height(k.D(pixel.LineHeight+6)),
		style.Padding(0, k.D(4)), style.Gap(k.D(3)), style.Align(style.Center))
	root.Children(func() {
		if icon != nil {
			sign := ui.Box().Style(style.Size(k.D(icon.W), style.Length(k.D(icon.H))))
			pixel.Paint(k, sign, func(g pixel.Canvas) { g.Sprite(0, 0, icon, 0, pixel.Faint, 1) }, nil)
		}
		editor = pixel.Editor(value, eo).Style(style.Grow(1))
		if after != nil {
			after()
		}
	})
	pixel.Paint(k, root, func(g pixel.Canvas) {
		edge := pixel.Edge
		if wrong.Peek() {
			edge = pixel.Bad
		}
		well(g, edge, editor.Focused())
	}, func() {
		wrong.Get()
		editor.Focused()
	})
	return root, editor
}

// well is a field's sunken box; focus dots its foot.
func well(g pixel.Canvas, edge pixel.Slot, focus bool) {
	g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
	g.HLine(1, 0, g.W-2, edge)
	g.HLine(1, g.H-1, g.W-2, edge)
	g.VLine(0, 1, g.H-2, edge)
	g.VLine(g.W-1, 1, g.H-2, edge)
	if focus {
		g.Checker(0, g.H-2, g.W, 1, pixel.Accent)
	}
}

// forward reports an editor's edits as the root's.
func forward(editor, root ui.Element) {
	editor.OnChange(func() { root.SetChanged() })
}

// submitted logs a submit and hands it on.
func submitted(label string, fn func(text string)) func(text string) {
	return func(text string) {
		slog.Debug("8bit: field submitted", "label", label)
		if fn != nil {
			fn(text)
		}
	}
}
