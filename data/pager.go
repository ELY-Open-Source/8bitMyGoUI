package data

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PagerOptions struct {
	// Sizes offered; nil means 10, 20 and 50.
	Sizes []int
}

// Pager pages through total items: "1–20 OF 312".
func Pager(label string, total func() int, page, size *ui.Signal[int], o PagerOptions) ui.Element {
	need("Pager", label, "total", total)
	need("Pager", label, "page signal", page)
	need("Pager", label, "size signal", size)
	k := pixel.K()
	sizes := o.Sizes
	if sizes == nil {
		sizes = []int{10, 20, 50}
	}
	check := func(n, p, sz int) {
		if n < 0 || p < 0 || slices.Index(sizes, sz) < 0 || slices.Min(sizes) < 1 {
			panic(fmt.Sprintf("data: Pager page %d, size %d of %v, total %d", p, sz, sizes, n))
		}
	}
	ui.Untrack(func() bool { check(total(), page.Get(), size.Get()); return true })
	last := func() int { return max(0, (total()-1)/size.Get()) }
	row := ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	changed := func() {
		slog.Debug("8bit: pager", "label", label, "page", page.Peek(), "size", size.Peek())
		row.SetChanged()
	}
	// A shorter total pulls the page back.
	ui.Effect(func() {
		n, p, sz := total(), page.Get(), size.Get()
		check(n, p, sz)
		if end := max(0, (n-1)/sz); p > end {
			ui.Current().Post(func() {
				if end := ui.Untrack(last); page.Peek() > end {
					page.Set(end)
					changed()
				}
			})
		}
	})
	row.Children(func() {
		pixel.Text(k.Msg("per_page"), pixel.TextOptions{Slot: pixel.Faint})
		options := make([]input.Option, len(sizes))
		for i, n := range sizes {
			options[i] = input.Option{ID: strconv.Itoa(n), Label: strconv.Itoa(n)}
		}
		chosen := ui.NewSignal(strconv.Itoa(size.Peek()))
		ui.Watch(size.Get, func(n, _ int) { chosen.Set(strconv.Itoa(n)) })
		seg := input.Segmented(k.Msg("per_page"), options, chosen)
		seg.OnChange(func() {
			i := slices.IndexFunc(options, func(op input.Option) bool { return op.ID == chosen.Peek() })
			size.Set(sizes[i])
			page.Set(0)
			changed()
		})
		shown := func() int { return min(page.Get(), last()) }
		pixel.Text(func() string {
			n, p, sz := total(), shown(), size.Get()
			return fmt.Sprintf(k.Msg("range"), min(p*sz+1, n), min((p+1)*sz, n), n)
		}, pixel.TextOptions{})
		step := func(name string, art *pixel.Sprite, d int, off func() bool) {
			b := input.IconButton(pixel.Fixed(art), k.Msg(name), func() {
				page.Set(ui.Untrack(shown) + d)
				changed()
			}, input.IconButtonOptions{}).Disabled(off)
			pixel.Park(b, off)
		}
		step("prev", icon.ChevronLeft, -1, func() bool { return shown() == 0 })
		step("next", icon.ChevronRight, 1, func() bool { return shown() >= last() })
	})
	return row
}
