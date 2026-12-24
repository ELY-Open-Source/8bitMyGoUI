package data

import (
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type Column struct {
	ID, Title string
	// Width is in dots; zero means 60.
	Width int
}

// Sort is the sorting column's ID and its direction.
type Sort struct {
	Column string
	Desc   bool
}

type TableOptions[T any] struct {
	// Height is the rows' in dots; zero means 120.
	Height int
	// OnSubmit hears Enter, or a double click on a row.
	OnSubmit func(item T)
	// OnSort hears a header click; sort the rows by it.
	OnSort func(by Sort)
}

// Table sorts by its headers over virtual, dithered zebra rows.
func Table[T any, K comparable, V ui.ListValue[T]](label string, cols []Column, rows V, key func(T) K, sort *ui.Signal[Sort], selected *ui.Signal[K], o TableOptions[T], cell func(item T, column string) string) ui.Element {
	if len(cols) == 0 {
		need("Table", label, "columns", nil)
	}
	need("Table", label, "rows", rows)
	needKey("Table", label, key)
	need("Table", label, "sort signal", sort)
	need("Table", label, "selected signal", selected)
	need("Table", label, "cell", cell)
	k := pixel.K()
	high := pixel.Or("Table Height", o.Height, 120)
	ws, total, seen := make([]int, len(cols)), 0, map[string]bool{}
	for i, col := range cols {
		unique("Table", label, seen, col.ID)
		ws[i] = pixel.Or("Column Width", col.Width, 60)
		total += ws[i]
	}
	cols = slices.Clone(cols)
	texts := func(it T) []string {
		out := make([]string, len(cols))
		for j, col := range cols {
			out[j] = cell(it, col.ID)
		}
		return out
	}
	box := ui.Column().Style(s.Width(k.D(total+2*rim)), s.Padding(k.D(rim)), s.NoShrink(true))
	pixel.Paint(k, box, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well) }, nil)
	box.Children(func() {
		ui.Row().FocusGroup(ui.Horizontal).Role(ui.RoleRow).Children(func() {
			for i, col := range cols {
				head := pixel.Shell(ui.ButtonBase().Role(ui.RoleColumnHeader).Label(col.Title))
				head.Style(s.Width(k.D(ws[i])), s.Height(k.D(pixel.LineHeight+4)))
				head.OnClick(func() {
					now := sort.Peek()
					next := Sort{Column: col.ID, Desc: now.Column == col.ID && !now.Desc}
					sort.Set(next)
					slog.Debug("8bit: table sorted", "label", label, "column", next.Column, "desc", next.Desc)
					if o.OnSort != nil {
						o.OnSort(next)
					}
				})
				head.Description(func() string {
					switch by := sort.Get(); {
					case by.Column != col.ID:
						return ""
					case by.Desc:
						return k.Msg("down")
					}
					return k.Msg("up")
				})
				pixel.Paint(k, head, func(g pixel.Canvas) {
					g.Frame(0, 0, g.W, g.H, pixel.Raised, pixel.Face)
					g.Clip(0, 0, g.W-10, g.H, func() { g.Text(4, 2, col.Title, pixel.Ink, 1) })
					if by := sort.Peek(); by.Column == col.ID {
						arrow := up
						if by.Desc {
							arrow = down
						}
						g.Sprite(g.W-9, 7, arrow, 0, pixel.Accent, 1)
					}
					g.Finish(g.State(head))
				}, func() { sort.Get() })
			}
		})
		var l *ui.ListElement[T, K]
		l = pixel.List(rows, key, func(it T, r ui.ListRow) {
			on, odd := ui.NewMemo(r.Selected), ui.NewMemo(func() bool { return r.Index()%2 == 1 })
			values := ui.NewMemoFunc(func() []string { return texts(it) }, nil)
			r.Element().Role(ui.RoleRow)
			row := ui.Row().Style(s.Height(k.D(pixel.LineHeight)))
			pixel.Paint(k, row, func(g pixel.Canvas) {
				ink, x := pixel.Ink, 0
				switch {
				case on.Peek():
					g.Rect(0, 0, g.W, g.H, pixel.Accent)
					ink = pixel.AccentInk
				case odd.Peek():
					g.Veil(0, 0, g.W, g.H, pixel.Shade, 4)
				}
				for j, v := range ui.Untrack(values.Get) {
					g.Clip(x, 0, ws[j], g.H, func() { g.Text(x+4, 0, v, ink, 1) })
					x += ws[j]
				}
			}, func() {
				on.Get()
				odd.Get()
				values.Get()
			})
			row.Children(func() {
				for j := range cols {
					ui.Box().Style(s.Width(k.D(ws[j]))).Role(ui.RoleCell).Label(func() string { return values.Get()[j] })
				}
			})
		}).Select(selected).SelectionColor(s.Transparent).RowLabel(func(it T) string { return strings.Join(texts(it), ", ") })
		l.Role(ui.RoleTable).Label(label).ColumnCount(len(cols))
		all := reader[T](rows)
		count := ui.NewMemo(func() int { return len(all()) })
		ui.Effect(func() { l.RowCount(count.Get()) })
		l.OnActivate(func(it T) {
			if o.OnSubmit != nil {
				o.OnSubmit(it)
			}
		})
		l.OnChange(func() {
			slog.Debug("8bit: table chose", "label", label)
			box.SetChanged()
		})
		pixel.Shell(l.Element).Style(s.Height(k.D(high)), s.NoShrink(true))
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			g := k.Canvas(p, r)
			st := g.State(box)
			st.Focus = l.FocusVisible()
			g.Finish(st)
		})
		ui.Effect(func() {
			l.FocusVisible()
			box.Repaint()
		})
	})
	return box
}
