package input

import (
	"fmt"
	"math"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TextAreaOptions struct {
	Placeholder string
	// MaxLength caps runes and shows a count.
	MaxLength int
	// Width is zero for 160 dots, Lines zero for 4.
	Width, Lines int
	// EnterSends submits on Enter; Shift+Enter breaks lines.
	EnterSends bool
	// OnSubmit hears Cmd+Enter, or Enter with EnterSends.
	OnSubmit func(text string)
}

// TextArea wraps lines in its own scroll, following the caret.
func TextArea(text string, value *ui.Signal[string], o TextAreaOptions) (root, editor ui.Element) {
	needs("TextArea", text, "value signal", value)
	k, state := pixel.K(), ui.NewScrollState()
	lines := pixel.Or("TextArea Lines", o.Lines, 4)
	root = ui.Column().Style(style.Width(k.D(pixel.Or("TextArea Width", o.Width, 160))), style.Gap(k.D(2)))
	root.Children(func() {
		// The frame's padding stays out of the scroll.
		frame := ui.Box().Style(style.Width(style.Fill), style.Height(k.D(lines*pixel.LineHeight+6)), style.Padding(k.D(3), k.D(4)), style.NoShrink(true))
		pixel.Paint(k, frame, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well) }, nil)
		frame.Children(func() {
			ui.ScrollView().TrackScroll(state).Scrollbars(false).Style(style.Width(style.Fill), style.Height(k.D(lines*pixel.LineHeight))).Children(func() {
				editor = pixel.Editor(value, pixel.EditorOptions{Multiline: true, Label: text, Placeholder: o.Placeholder, MaxLength: o.MaxLength, EnterSends: o.EnterSends, OnSubmit: submitted(text, o.OnSubmit)})
			})
		})
		if o.MaxLength > 0 {
			count := func() string { return fmt.Sprintf("%d/%d", utf8.RuneCountInString(value.Get()), o.MaxLength) }
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() { pixel.Text(count, pixel.TextOptions{Slot: pixel.Faint}) })
		}
	})
	// The app's text puts the caret at its end.
	ours := value.Peek()
	state.ScrollTo(0, math.MaxFloat32)
	ui.Watch(value.Get, func(v, _ string) {
		if v != ours {
			ours = v
			state.ScrollTo(0, math.MaxFloat32)
		}
	})
	editor.OnChange(func() {
		ours = value.Peek()
		root.SetChanged()
	})
	return root, editor
}
