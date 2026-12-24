package project

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Task is a thing to do.
type Task struct {
	ID       string
	Title    string
	Done     bool
	Priority Level
	// Assignee is a party member's name; empty is nobody.
	Assignee string
}

// TaskItem is a checkbox, title, priority and assignee.
func TaskItem(task *ui.Signal[Task]) ui.Element {
	need("TaskItem", "", "task signal", task)
	k := pixel.K()
	title := ui.NewMemo(func() string {
		t := task.Get().Title
		if t == "" {
			panic("project: TaskItem has no title")
		}
		return t
	})
	title.Peek()
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(6)), s.Align(s.Center))
	return row.Children(func() {
		done := func() bool { return task.Get().Done }
		tick := ui.NewSignal(ui.Untrack(done))
		ui.Watch(done, func(now, _ bool) { tick.Set(now) })
		box := input.Checkbox(title.Get, tick)
		box.OnChange(func() {
			t := task.Peek()
			t.Done = tick.Peek()
			task.Set(t)
			slog.Debug("8bit: task", "done", t.Done)
			row.SetChanged()
		})
		ui.Box().Style(s.Grow(1))
		Priority(func() Level { return task.Get().Priority }, PriorityOptions{})
		// Nobody shows as an empty dotted seat.
		pixel.DynamicOn(func() string { return task.Get().Assignee }, func(who string) {
			if who != "" {
				display.Avatar(who, display.AvatarOptions{})
				return
			}
			seat := ui.Box().Style(s.Width(k.D(16)), s.Height(k.D(16))).Role(ui.RoleImage).Label(k.Msg("nobody"))
			pixel.Paint(k, seat, func(g pixel.Canvas) { g.Veil(0, 0, 16, 16, pixel.Shade, 8) }, nil)
		})
	})
}
