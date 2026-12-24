package project

import (
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TaskListOptions struct {
	// Width is in dots; zero means 240.
	Width int
}

// TaskList shows tasks under OPEN, DONE and URGENT filters.
func TaskList(text string, tasks *ui.Signal[[]Task], o TaskListOptions) ui.Element {
	need("TaskList", text, "tasks signal", tasks)
	k := pixel.K()
	col := ui.Column().Style(s.Width(k.D(pixel.Or("TaskList Width", o.Width, 240))), s.Gap(k.D(4))).Role(ui.RoleGroup).Label(text)
	on := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	var filters []input.Option
	words := strings.Fields(k.Msg("task_filters"))
	for i, id := range []string{"open", "done", "urgent"} {
		filters = append(filters, input.Option{ID: id, Label: words[i]})
	}
	shown := ui.NewMemoFunc(func() []string {
		seen, ids, f := map[string]bool{}, []string(nil), on.Get()
		// OPEN and DONE alone narrow; both or neither keep all.
		open, done, urgent := slices.Contains(f, "open"), slices.Contains(f, "done"), slices.Contains(f, "urgent")
		for _, t := range tasks.Get() {
			unique("TaskList", text, seen, t.ID)
			if open != done && t.Done != done || urgent && t.Priority < High {
				continue
			}
			ids = append(ids, t.ID)
		}
		return ids
	}, slices.Equal[[]string])
	shown.Peek()
	find := func(list []Task, id string) int {
		return slices.IndexFunc(list, func(t Task) bool { return t.ID == id })
	}
	return col.Children(func() {
		bar := data.FilterBar(k.Msg("filters"), filters, on)
		bar.OnChange(func() {
			slog.Debug("8bit: task list filters", "label", text, "on", on.Peek())
			col.SetChanged()
		})
		pixel.For(shown.Get, func(id string) string { return id }, func(id string) {
			one := ui.NewSignal(ui.Untrack(func() Task { return tasks.Get()[find(tasks.Get(), id)] }))
			ui.Watch(func() Task {
				list := tasks.Get()
				if i := find(list, id); i >= 0 {
					return list[i]
				}
				// A task gone keeps its last look.
				return one.Peek()
			}, func(t, _ Task) { one.Set(t) })
			TaskItem(one).OnChange(func() {
				list := slices.Clone(tasks.Peek())
				if i := find(list, id); i >= 0 {
					list[i] = one.Peek()
					tasks.Set(list)
					col.SetChanged()
				}
			})
		})
		pixel.Show(func() bool { return len(shown.Get()) == 0 }, func() {
			pixel.Text(k.Msg("empty"), pixel.TextOptions{Slot: pixel.Faint})
		})
	})
}
