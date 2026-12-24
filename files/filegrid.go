package files

import (
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FileGridOptions struct {
	// Height is in dots; zero means 140.
	Height int
	// OnOpen hears the ID on Enter or a double click.
	OnOpen func(id string)
}

const gridCellW, gridCellH = 64, 64

// FileGrid shows files as big icons over their names.
func FileGrid[V ui.ListValue[File]](text string, files V, selected *ui.Signal[string], o FileGridOptions) ui.Element {
	need("FileGrid", text, "files", files)
	need("FileGrid", text, "selected signal", selected)
	k := pixel.K()
	list := checked(reader[File](files), func(all []File) {
		for _, f := range all {
			check("FileGrid", f)
		}
	})
	opts := data.GridViewOptions[File]{CellWidth: gridCellW, CellHeight: gridCellH, Height: o.Height, OnSubmit: func(f File) {
		slog.Debug("8bit: file grid open", "label", text, "file", f.ID)
		if o.OnOpen != nil {
			o.OnOpen(f.ID)
		}
	}}
	return data.GridView(text, list, fileID, selected, opts, func(f File) {
		ui.Column().Style(s.Width(s.Fill), s.Padding(k.D(4), 0, 0, 0), s.Gap(k.D(2)), s.Align(s.Center)).Children(func() {
			FileIcon(f.Kind, FileIconOptions{Scale: 2})
			lines := label(f.Name, gridCellW-4)
			name := ui.Box().Style(s.Width(k.D(gridCellW)), s.Height(k.D(2*pixel.LineHeight))).Role(ui.RoleText).Label(f.Name)
			pixel.Paint(k, name, func(g pixel.Canvas) {
				for j, l := range lines {
					g.Text((gridCellW-pixel.Measure(l))/2, j*pixel.LineHeight, l, pixel.Ink, 1)
				}
			}, nil)
		})
	})
}

// label fits a name in two lines, extension whole.
func label(name string, w int) []string {
	if pixel.Measure(name) <= w {
		return []string{name}
	}
	if i := strings.LastIndex(name, "."); i > 0 {
		return []string{pixel.Wrap(name[:i], w, 1)[0], pixel.Wrap(name[i:], w, 1)[0]}
	}
	return pixel.Wrap(name, w, 2)
}
