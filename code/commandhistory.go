package code

import (
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Command is a past command; ID stays with it.
type Command struct{ ID, Text string }

type CommandHistoryOptions struct {
	// Width and Height are dots; zeros mean 200 by 120.
	Width, Height int
	// OnRerun hears Enter or a double click on a command.
	OnRerun func(cmd Command)
}

// CommandHistory numbers past commands; Enter reruns one.
func CommandHistory[V ui.ListValue[Command]](text string, commands V, selected *ui.Signal[string], o CommandHistoryOptions) ui.Element {
	need("CommandHistory", text, "commands", commands)
	need("CommandHistory", text, "selected signal", selected)
	k, all := pixel.K(), list[Command](commands)
	number := ui.NewMemoFunc(func() map[string]int {
		out := map[string]int{}
		for i, cmd := range all() {
			out[cmd.ID] = i + 1
		}
		return out
	}, nil)
	root := ui.Box().Style(style.Width(k.D(pixel.Or("CommandHistory Width", o.Width, 200))))
	return root.Children(func() {
		inner := data.List(text, commands, func(cmd Command) string { return cmd.ID }, selected, data.ListOptions[Command]{
			Height: o.Height,
			OnSubmit: func(cmd Command) {
				slog.Debug("8bit: command history rerun", "label", text, "index", number.Peek()[cmd.ID]-1)
				if o.OnRerun != nil {
					o.OnRerun(cmd)
				}
			},
		}, func(cmd Command) string { return cmd.Text }, func(cmd Command) {
			ui.Row().Style(style.Gap(k.D(4))).Children(func() {
				pixel.Text(func() string { return strconv.Itoa(number.Get()[cmd.ID]) }, pixel.TextOptions{Slot: pixel.Faint})
				pixel.Text(cmd.Text, pixel.TextOptions{MaxLines: 1})
			})
		})
		inner.OnChange(func() { root.SetChanged() })
	})
}
