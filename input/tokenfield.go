package input

import (
	"log/slog"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TokenFieldOptions struct {
	Placeholder string
	// Width is in dots; zero means 200.
	Width int
}

// TokenField shows tokens as tags; Enter or comma adds.
func TokenField(text string, tokens *ui.Signal[[]string], o TokenFieldOptions) ui.Element {
	needs("TokenField", text, "tokens signal", tokens)
	k, draft := pixel.K(), ui.NewSignal("")
	root := ui.Row().Role(ui.RoleGroup).Label(text).Description(func() string { return strings.Join(tokens.Get(), ", ") })
	root.Style(style.Wrap(true), style.Width(k.D(pixel.Or("TokenField Width", o.Width, 200))), style.Padding(k.D(3), k.D(4)), style.Gap(k.D(3)), style.Align(style.Center))
	// set takes a slice the caller has never seen.
	set := func(list []string) {
		tokens.Set(list)
		slog.Debug("8bit: tokens", "label", text, "tokens", len(list))
		root.SetChanged()
	}
	add := func(parts ...string) {
		list := slices.Clone(tokens.Peek())
		for _, s := range parts {
			if s = strings.TrimSpace(s); s != "" && !slices.Contains(list, s) {
				list = append(list, s)
			}
		}
		if len(list) > len(tokens.Peek()) {
			set(list)
		}
	}
	remove := func(tok string) {
		set(slices.DeleteFunc(slices.Clone(tokens.Peek()), func(s string) bool { return s == tok }))
	}
	var editor ui.Element
	root.Children(func() {
		pixel.For(tokens, func(tok string) string { return tok }, func(tok string) {
			display.Tag(tok, display.TagOptions{Removable: true, OnRemove: func() { remove(tok) }})
		})
		editor = pixel.Editor(draft, pixel.EditorOptions{Label: text, Placeholder: o.Placeholder}).Style(style.Grow(1), style.MinWidth(k.D(40)))
	})
	// A typed or pasted comma cuts the draft.
	editor.OnChange(func() {
		if parts := strings.Split(draft.Peek(), ","); len(parts) > 1 {
			draft.Set(parts[len(parts)-1])
			add(parts[:len(parts)-1]...)
		}
	})
	editor.OnKey(func(ev ui.KeyEvent) bool {
		list := tokens.Peek()
		switch {
		case ev.Mods != 0:
			return false
		case ev.Key == ui.KeyEnter:
			s := draft.Peek()
			draft.Set("")
			add(s)
		case ev.Key == ui.KeyBackspace && draft.Peek() == "" && len(list) > 0:
			set(slices.Clone(list[:len(list)-1]))
		default:
			return false
		}
		return true
	})
	pixel.Paint(k, root, func(g pixel.Canvas) { well(g, pixel.Edge, editor.Focused()) }, func() { editor.Focused() })
	return root
}
