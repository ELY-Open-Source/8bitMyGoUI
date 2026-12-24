package input

import (
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type AutocompleteOptions struct {
	Placeholder string
	// Width is in dots; zero means 120.
	Width int
	// OnAccept hears a completion taken by Tab or Enter.
	OnAccept func(text string)
	// OnSubmit hears Enter with nothing to complete.
	OnSubmit func(text string)
}

// Autocomplete ghosts the first completion; Tab or Enter takes it.
func Autocomplete[V ui.ListValue[string]](text string, value *ui.Signal[string], suggestions V, o AutocompleteOptions) ui.Element {
	needs("Autocomplete", text, "value signal", value)
	needs("Autocomplete", text, "suggestions", suggestions)
	k, list := pixel.K(), stringsOf(suggestions)
	root, editor := field(value, pixel.EditorOptions{Label: text, Placeholder: o.Placeholder, OnSubmit: o.OnSubmit}, o.Width, nil, nil, nil)
	forward(editor, root)
	best := ui.NewMemo(func() string { return completion(list(), value.Get()) })
	editor.Description(best)
	editor.OnKey(func(ev ui.KeyEvent) bool {
		whole := best.Peek()
		if ev.Mods != 0 || ev.Key != ui.KeyTab && ev.Key != ui.KeyEnter || whole == "" {
			return false
		}
		value.Set(whole)
		slog.Debug("8bit: autocomplete accepted", "label", text, "runes", utf8.RuneCountInString(whole))
		root.SetChanged()
		if o.OnAccept != nil {
			o.OnAccept(whole)
		}
		return true
	})
	ready := false
	editor.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !ready || best.Peek() == "" {
			return
		}
		g, typed := k.Canvas(p, r), value.Peek()
		rest := string([]rune(best.Peek())[utf8.RuneCountInString(typed):])
		if x := pixel.Measure(typed); x+pixel.Measure(rest) <= g.W {
			g.Text(x, 0, rest, pixel.Faint, 1)
		}
	})
	k.Follow(editor, func() {
		best.Get()
		value.Get()
		ready = true
	})
	return root
}

// stringsOf reads any list, for bindings.
func stringsOf[V ui.ListValue[string]](items V) func() []string {
	switch x := any(items).(type) {
	case []string:
		return func() []string { return x }
	case func() []string:
		return x
	}
	return any(items).(interface{ Get() []string }).Get
}

// completion is the first suggestion extending v, ignoring case.
func completion(suggestions []string, v string) string {
	if v == "" {
		return ""
	}
	n := len([]rune(v))
	for _, s := range suggestions {
		if r := []rune(s); len(r) > n && strings.EqualFold(string(r[:n]), v) {
			return s
		}
	}
	return ""
}
