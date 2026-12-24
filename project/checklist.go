package project

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ChecklistOptions struct {
	// Width is in dots; zero means 200.
	Width int
}

// Checklist ticks off subtasks under a progress bar.
func Checklist[V ui.ListValue[input.Option]](text string, items V, done *ui.Signal[[]string], o ChecklistOptions) ui.Element {
	need("Checklist", text, "items", items)
	need("Checklist", text, "done signal", done)
	k, read := pixel.K(), reader[input.Option](items)
	if fixedEmpty[input.Option](items) {
		panic(fmt.Sprintf("project: Checklist has %d items and %d marks", 0, len(done.Peek())))
	}
	w := pixel.Or("Checklist Width", o.Width, 200)
	// The bar leaves room for the widest count, "9/9".
	bar := ui.NewMemo(func() int {
		seen, list := map[string]bool{}, read()
		for _, it := range list {
			unique("Checklist", text, seen, it.ID)
		}
		bar := w - 4 - pixel.Measure(fmt.Sprintf("%d/%d", len(list), len(list)))
		if bar < 8 {
			panic(fmt.Sprintf("project: Checklist Width %d leaves a %d-dot bar", w, bar))
		}
		return bar
	})
	bar.Peek()
	count := ui.NewMemo(func() (n int) {
		for _, it := range read() {
			if slices.Contains(done.Get(), it.ID) {
				n++
			}
		}
		return n
	})
	share := func() float64 { return float64(count.Get()) / float64(max(1, len(read()))) }
	col := ui.Column().Style(s.Width(k.D(w)), s.Gap(k.D(3))).Role(ui.RoleGroup).Label(text)
	return col.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
			pixel.DynamicOn(bar.Get, func(wide int) {
				feedback.Progress(text, share, feedback.ProgressOptions{Width: wide})
			})
			pixel.Text(func() string { return fmt.Sprintf("%d/%d", count.Get(), len(read())) }, pixel.TextOptions{Slot: pixel.Faint})
		})
		pixel.For(items, func(it input.Option) string { return it.ID }, func(it input.Option) {
			has := func() bool { return slices.Contains(done.Get(), it.ID) }
			tick := ui.NewSignal(ui.Untrack(has))
			ui.Watch(has, func(now, _ bool) { tick.Set(now) })
			el := input.Checkbox(it.Label, tick)
			el.OnChange(func() {
				next := slices.DeleteFunc(slices.Clone(done.Peek()), func(id string) bool { return id == it.ID })
				if tick.Peek() {
					next = append(next, it.ID)
				}
				done.Set(next)
				slog.Debug("8bit: checklist", "label", text)
				col.SetChanged()
			})
		})
		// A full list says so, as a quest log would.
		pixel.Show(func() bool { return len(read()) > 0 && count.Get() == len(read()) }, func() {
			pixel.Text(k.Msg("quest_complete"), pixel.TextOptions{Slot: pixel.Good})
		})
	})
}
