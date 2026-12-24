package files

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Use is the room one sort of file takes.
type Use struct {
	// ID is unique in the list; it keys the legend.
	ID    string
	Name  string
	Bytes int64
	// Slot colors it; zero picks one by order.
	Slot pixel.Slot
}

type DiskUsageOptions struct {
	// Width is in dots; zero means 200.
	Width int
}

var useSlots = []pixel.Slot{pixel.Info, pixel.Good, pixel.Warn, pixel.Magic, pixel.Bad, pixel.Accent}

// DiskUsage stacks each use in one bar over a legend.
func DiskUsage[V ui.ListValue[Use]](text string, uses V, capacity func() int64, o DiskUsageOptions) ui.Element {
	need("DiskUsage", text, "uses", uses)
	need("DiskUsage", text, "capacity", capacity)
	k, read := pixel.K(), reader[Use](uses)
	type disk struct {
		uses     []Use
		said     []string
		used, of int64
	}
	now := ui.NewMemoFunc(func() disk {
		d := disk{uses: slices.Clone(read()), of: capacity()}
		if d.of <= 0 {
			panic(fmt.Sprintf("files: DiskUsage capacity %d", d.of))
		}
		for i, u := range d.uses {
			// Checked against what is left, so sums cannot overflow.
			if u.Name == "" || u.Bytes < 0 || u.Bytes > d.of-d.used {
				panic(fmt.Sprintf("files: DiskUsage use %q of %d bytes past %d", u.Name, u.Bytes, d.of))
			}
			d.used += u.Bytes
			if u.Slot == 0 {
				d.uses[i].Slot = useSlots[i%len(useSlots)]
			}
			d.said = append(d.said, u.Name+" "+size(u.Bytes))
		}
		return d
	}, nil)
	ui.Effect(func() { now.Get() })
	now.Peek()
	w := pixel.Or("DiskUsage Width", o.Width, 200)
	col := ui.Column().Style(s.Width(k.D(w)), s.Gap(k.D(4)))
	col.Children(func() {
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(k.D(12))).Role(ui.RoleMeter).Label(text).Description(func() string {
			d := now.Get()
			said := append(slices.Clip(d.said), k.Msg("free")+" "+size(d.of-d.used))
			return fmt.Sprintf(k.Msg("used_of"), size(d.used), size(d.of)) + ", " + strings.Join(said, ", ")
		})
		pixel.Paint(k, bar, func(g pixel.Canvas) {
			d := now.Peek()
			g.Frame(0, 0, g.W, 12, pixel.Sunken, pixel.Well)
			// Edges come from running sums, so dots never drift.
			iw, sum, from := g.W-4, int64(0), 2
			for _, u := range d.uses {
				sum += u.Bytes
				to := 2 + int(float64(iw)*float64(sum)/float64(d.of))
				g.Rect(from, 2, to-from, 8, u.Slot)
				from = to
			}
		}, func() { now.Get() })
		items := ui.NewMemoFunc(func() []Use { return now.Get().uses }, nil)
		pixel.For(items, func(u Use) string { return u.ID }, func(u Use) { legend(k, u.Name, func() int64 { return u.Bytes }, u.Slot) })
		legend(k, k.Msg("free"), func() int64 { return now.Get().of - now.Get().used }, pixel.Well)
	})
	return col
}

// legend is a swatch, a name and a size.
func legend(k pixel.Kit, name string, n func() int64, slot pixel.Slot) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
		swatch := ui.Box().Style(s.Width(k.D(7)), s.Height(k.D(7)))
		pixel.Paint(k, swatch, func(g pixel.Canvas) {
			g.Rect(0, 0, 7, 7, pixel.Edge)
			g.Rect(1, 1, 5, 5, slot)
		}, nil)
		pixel.Text(name, pixel.TextOptions{Wrap: true, MaxLines: 1}).Style(s.Grow(1))
		pixel.Text(func() string { return size(n()) }, pixel.TextOptions{Slot: pixel.Faint})
	})
}
