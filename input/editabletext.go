package input

import (
	"log/slog"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type EditableTextOptions struct {
	Placeholder string
	// Width is in dots; zero means 120.
	Width int
}

// EditableText edits on double click or Enter; Escape reverts.
func EditableText(text string, value *ui.Signal[string], o EditableTextOptions) ui.Element {
	needs("EditableText", text, "value signal", value)
	k, c, w := pixel.K(), ui.Current(), pixel.Or("EditableText Width", o.Width, 120)
	on, draft, refocus := ui.NewSignal(false), ui.NewSignal(""), false
	root := ui.Box()
	open := func() {
		draft.Set(value.Peek())
		on.Set(true)
	}
	finish := func(keep bool) {
		on.Set(false)
		refocus = true
		if v := draft.Peek(); keep && v != value.Peek() {
			value.Set(v)
			slog.Debug("8bit: text edited", "label", text, "runes", utf8.RuneCountInString(v))
			root.SetChanged()
		}
	}
	root.Children(func() {
		pixel.Show(on, func() {
			_, editor := field(draft, pixel.EditorOptions{Label: text, Placeholder: o.Placeholder}, w, nil, nil, nil)
			editor.AutoFocus()
			editor.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 || ev.Key != ui.KeyEnter && ev.Key != ui.KeyEscape {
					return false
				}
				finish(ev.Key == ui.KeyEnter)
				return true
			})
		}, func() {
			el := resting(k, text, value, o.Placeholder, w, open)
			if refocus {
				el.AutoFocus()
				refocus = false
			}
		})
	})
	// Turned off, the field closes without keeping its draft.
	pixel.Paint(k, root, func(g pixel.Canvas) {
		if g.State(root).Disabled && on.Peek() {
			c.Post(func() { on.Set(false) })
		}
	}, func() { on.Get() })
	return root
}

// resting shows the value until open is asked for.
func resting(k pixel.Kit, text string, value *ui.Signal[string], placeholder string, w int, open func()) ui.Element {
	el := pixel.Shell(ui.Box().Focusable()).Role(ui.RoleButton).Label(text).Description(value)
	el.Style(style.Size(k.D(w), style.Length(k.D(pixel.LineHeight+6))))
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEnter {
			return false
		}
		open()
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
			open()
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st := g.State(el)
		if st.Hover {
			g.Rect(0, 0, g.W, g.H, pixel.Lit)
		}
		shown, ink := value.Peek(), pixel.Ink
		if shown == "" {
			shown, ink = placeholder, pixel.Faint
		}
		g.Text(4, 3, shown, ink, 1)
		g.Veil(0, g.H-1, g.W, 1, pixel.Faint, 8)
		g.Finish(st)
	}, func() { value.Get() })
	return el
}
