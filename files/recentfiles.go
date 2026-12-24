package files

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type RecentFilesOptions struct {
	// Width and Height are dots; zeros mean 220, 120.
	Width, Height int
	// OnOpen hears the ID on Enter or a double click.
	OnOpen func(id string)
}

// RecentFiles lists files with how long since each changed.
func RecentFiles[V ui.ListValue[File]](text string, files V, selected *ui.Signal[string], o RecentFilesOptions) ui.Element {
	need("RecentFiles", text, "files", files)
	need("RecentFiles", text, "selected signal", selected)
	k := pixel.K()
	list := checked(reader[File](files), func(all []File) {
		for _, f := range all {
			check("RecentFiles", f)
			if f.Modified.IsZero() {
				panic(fmt.Sprintf("files: RecentFiles %q has no time", f.Name))
			}
		}
	})
	col := ui.Column().Style(s.Width(k.D(pixel.Or("RecentFiles Width", o.Width, 220))))
	col.Children(func() {
		opts := data.ListOptions[File]{Height: o.Height, OnSubmit: func(f File) {
			slog.Debug("8bit: recent files open", "label", text, "file", f.ID)
			if o.OnOpen != nil {
				o.OnOpen(f.ID)
			}
		}}
		l := data.List(text, list, fileID, selected, opts, func(f File) string { return f.Name }, func(f File) {
			row(k, f, func() { datetime.RelativeTime(f.Modified, datetime.RelativeTimeOptions{}) })
		})
		l.Style(s.Width(s.Fill))
		l.OnChange(func() { col.SetChanged() })
	})
	return col
}
