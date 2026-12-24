package desk

import (
	"log/slog"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type NotepadOptions struct {
	// Width is in dots, zero 240; Lines zero means 6.
	Width, Lines int
	// OnSave hears FILE, SAVE.
	OnSave func()
}

// Notepad is a text area under FILE and EDIT menus.
func Notepad(text string, value *ui.Signal[string], o NotepadOptions) ui.Element {
	k := pixel.K()
	need(value != nil, "Notepad", text, "non-nil value signal")
	w, lines := pixel.Or("Notepad Width", o.Width, 240), pixel.Or("Notepad Lines", o.Lines, 6)
	root := ui.Column().Style(style.Width(k.D(w)), style.Gap(k.D(2))).Role(ui.RoleGroup).Label(text)
	log := func(saved bool) {
		slog.Debug("8bit: notepad", "label", text, "runes", utf8.RuneCountInString(value.Peek()), "saved", saved)
	}
	edit := func(v string) {
		if v == value.Peek() {
			return
		}
		value.Set(v)
		log(false)
		root.SetChanged()
	}
	return root.Children(func() {
		navigation.MenuBar(k.Msg("menu_bar"), []navigation.Menu{
			{ID: "file", Title: k.Msg("file_menu"), Items: []navigation.MenuItem{{ID: "new", Label: k.Msg("new_file")}, {ID: "save", Label: k.Msg("save")}}},
			{ID: "edit", Title: k.Msg("edit_menu"), Items: []navigation.MenuItem{{ID: "time", Label: k.Msg("time_date")}}},
		}, navigation.MenuBarOptions{OnChoose: func(_, item string) {
			switch item {
			case "new":
				edit("")
			case "save":
				log(true)
				if o.OnSave != nil {
					o.OnSave()
				}
			case "time":
				// As old Notepad's F5: the time and date, typed in.
				edit(value.Peek() + ui.Current().Now().Format("15:04 2006-01-02"))
			}
		}})
		area, _ := input.TextArea(text, value, input.TextAreaOptions{Width: w, Lines: lines})
		area.OnChange(func() {
			log(false)
			root.SetChanged()
		})
	})
}
