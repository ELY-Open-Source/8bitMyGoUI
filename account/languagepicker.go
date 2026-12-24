package account

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Language is a tongue by its own name, flagged.
type Language struct {
	ID, Name string
	Flag     *pixel.Sprite
}

type LanguagePickerOptions struct {
	// Width and Height are dots; zeros mean 160 by 120.
	Width, Height int
	// OnSubmit hears Enter, or a double click on a row.
	OnSubmit func(l Language)
}

// LanguagePicker lists languages with flags; ▶ marks the chosen one.
func LanguagePicker[V ui.ListValue[Language]](text string, langs V, chosen *ui.Signal[string], o LanguagePickerOptions) ui.Element {
	need("LanguagePicker", text, "chosen signal", chosen)
	k := pixel.K()
	// The key is escaped, as the text is a format.
	twin := fmt.Sprintf("account: LanguagePicker %s", strings.ReplaceAll(fmt.Sprintf("%q", text), "%", "%%")) + " duplicate key %v (keys must be unique)"
	id := func(l Language) string { return l.ID }
	all := listed("LanguagePicker", text, "langs", langs, id, twin)
	watchChoice("LanguagePicker", func() (int, int) {
		at := chosen.Get()
		return slices.IndexFunc(all.Get(), func(l Language) bool { return l.ID == at }), len(all.Get())
	})
	list := data.List(text, all, id, chosen, data.ListOptions[Language]{Height: o.Height, OnSubmit: o.OnSubmit}, func(l Language) string { return l.Name }, func(l Language) {
		ui.Row().Style(style.Gap(k.D(4)), style.Align(style.Center)).Children(func() {
			if l.Flag != nil {
				flag := ui.Box().Style(style.Width(k.D(l.Flag.W+2)), style.Height(k.D(l.Flag.H+2)))
				pixel.Paint(k, flag, func(g pixel.Canvas) {
					g.Rect(0, 0, g.W, g.H, pixel.Edge)
					g.Sprite(1, 1, l.Flag, 0, pixel.Ink, 1)
				}, nil)
			}
			// The row is named already; its text only shows.
			mark(k, l.Name, pixel.Ink, 0)
		})
	})
	return list.Style(style.Width(k.D(pixel.Or("LanguagePicker Width", o.Width, 160))))
}
