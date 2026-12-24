package files

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Entry is a file packed in an archive.
type Entry struct {
	// ID is unique in the archive; it keys the row.
	ID   string
	Path string
	// Size and Packed are bytes before and after packing.
	Size, Packed int64
}

type ArchiveViewerOptions struct {
	// Height is the rows' in dots; zero means 120.
	Height int
	// OnSort hears a header click.
	OnSort func()
}

// ArchiveViewer lists entries and sizes; headers sort them.
func ArchiveViewer[V ui.ListValue[Entry]](text string, entries V, selected *ui.Signal[string], o ArchiveViewerOptions) ui.Element {
	need("ArchiveViewer", text, "entries", entries)
	need("ArchiveViewer", text, "selected signal", selected)
	k := pixel.K()
	list := checked(reader[Entry](entries), func(all []Entry) {
		var total, packed int64
		for _, e := range all {
			// Checked against what is left, so sums cannot overflow.
			if e.Path == "" || e.Size < 0 || e.Packed < 0 || e.Size > math.MaxInt64-total || e.Packed > math.MaxInt64-packed {
				panic(fmt.Sprintf("files: ArchiveViewer entry %q of %d, %d bytes", e.Path, e.Size, e.Packed))
			}
			total, packed = total+e.Size, packed+e.Packed
		}
	})
	sort := ui.NewSignal(data.Sort{Column: "name"})
	// The view sorts; the caller's choice stays on its entry.
	sorted := ui.NewMemoFunc(func() []Entry {
		out, by := slices.Clone(list.Get()), sort.Get()
		slices.SortStableFunc(out, func(a, b Entry) int {
			var n int
			switch by.Column {
			case "name":
				n = cmp.Compare(a.Path, b.Path)
			case "size":
				n = cmp.Compare(a.Size, b.Size)
			case "packed":
				n = cmp.Compare(a.Packed, b.Packed)
			}
			if by.Desc {
				return -n
			}
			return n
		})
		return out
	}, nil)
	cols := []data.Column{
		{ID: "name", Title: k.Msg("name"), Width: 112},
		{ID: "size", Title: k.Msg("size"), Width: 56},
		{ID: "packed", Title: k.Msg("packed"), Width: 64},
	}
	col := ui.Column().Style(s.Gap(k.D(3)))
	col.Children(func() {
		opts := data.TableOptions[Entry]{Height: o.Height, OnSort: func(data.Sort) {
			if o.OnSort != nil {
				o.OnSort()
			}
		}}
		t := data.Table(text, cols, sorted, func(e Entry) string { return e.ID }, sort, selected, opts, func(e Entry, column string) string {
			switch column {
			case "name":
				return e.Path
			case "size":
				return size(e.Size)
			}
			return size(e.Packed)
		})
		t.OnChange(func() {
			slog.Debug("8bit: archive viewer", "label", text, "entry", selected.Peek())
			col.SetChanged()
		})
		pixel.Text(func() string {
			var total, packed int64
			for _, e := range list.Get() {
				total, packed = total+e.Size, packed+e.Packed
			}
			return fmt.Sprintf(k.Msg("archive_total"), len(list.Get()), size(total), size(packed))
		}, pixel.TextOptions{Slot: pixel.Faint})
	})
	return col
}
