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

type MentionInputOptions struct {
	Placeholder string
	// Width is in dots; zero means 160.
	Width int
	// OnMention hears the member just completed.
	OnMention func(member string)
	// OnSubmit hears Enter with nothing to complete.
	OnSubmit func(text string)
}

// MentionInput suggests members after @; Tab or Enter completes.
func MentionInput[V ui.ListValue[string]](text string, value *ui.Signal[string], members V, o MentionInputOptions) ui.Element {
	need("MentionInput", text, "value signal", value)
	need("MentionInput", text, "members", members)
	k, read := pixel.K(), reader[string](members)
	w := pixel.Or("MentionInput Width", o.Width, 160)
	// The word after the last @ picks matching members.
	matches := func() (whole, names []string) {
		v := value.Get()
		at := strings.LastIndex(v, "@")
		if at < 0 || strings.ContainsAny(v[at:], " \n") {
			return nil, nil
		}
		typed := strings.ToLower(v[at+1:])
		for _, m := range read() {
			if strings.HasPrefix(strings.ToLower(m), typed) {
				whole, names = append(whole, v[:at+1]+m+" "), append(names, m)
			}
		}
		return whole, names
	}
	root := ui.Column().Style(style.Gap(k.D(1)))
	accept := func(full string) {
		name := ""
		for _, m := range read() {
			if len(m) > len(name) && strings.HasSuffix(full, "@"+m+" ") {
				name = m
			}
		}
		if name == "" {
			return
		}
		slog.Debug("8bit: mention", "label", text, "member", name)
		if o.OnMention != nil {
			o.OnMention(name)
		}
	}
	return root.Children(func() {
		whole := func() []string { all, _ := matches(); return all }
		input.Autocomplete(text, value, whole, input.AutocompleteOptions{Placeholder: o.Placeholder, Width: w, OnAccept: accept, OnSubmit: o.OnSubmit}).OnChange(func() {
			slog.Debug("8bit: mention input changed", "label", text, "runes", utf8.RuneCountInString(value.Peek()))
			root.SetChanged()
		})
		hint := ui.NewMemo(func() string {
			if _, names := matches(); len(names) > 0 {
				return line("@"+strings.Join(names, "  @"), w)
			}
			return ""
		})
		pixel.Show(ui.NewMemo(func() bool { return hint.Get() != "" }), func() {
			pixel.Text(hint, pixel.TextOptions{Slot: pixel.Faint})
		})
	})
}
