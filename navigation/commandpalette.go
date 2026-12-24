package navigation

import (
	"log/slog"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CommandPaletteOptions struct {
	// Disabled follows: it closes the palette and ignores Cmd+K.
	Disabled func() bool
	// OnRun hears the ID of the command run.
	OnRun func(id string)
}

// paletteRows is how many matches show at once.
const paletteRows = 8

// CommandPalette filters commands as you type; Cmd+K opens it.
func CommandPalette[V ui.ListValue[MenuItem]](text string, commands V, open *ui.Signal[bool], o CommandPaletteOptions) {
	needs("CommandPalette", text, open != nil, "non-nil open signal")
	k, all := pixel.K(), listed("CommandPalette", text, commands, menuID)
	disabled := pixel.Flag(o.Disabled)
	off := ui.NewMemo(func() bool { return disabled.Get() || k.Inert().Get() })
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		if !off.Peek() {
			open.Set(!open.Peek())
		}
	})
	ui.Watch(func() bool { return off.Get() && open.Get() }, func(shut, _ bool) {
		if shut {
			open.Set(false)
		}
	})
	pixel.DialogBase(open, func(back, panel ui.Element) {
		pixel.Paint(k, back, func(g pixel.Canvas) { g.Checker(0, 0, g.W, g.H, pixel.Back) }, nil)
		panel.Label(text).Style(style.Width(k.D(240)), style.Padding(k.D(6)), style.Gap(k.D(4)))
		pixel.Paint(k, panel, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Face) }, nil)
		panel.Children(func() { matches(k, text, all, open, o.OnRun) })
	})
}

// matches is the open palette's field and rows.
func matches(k pixel.Kit, text string, all *ui.Memo[[]MenuItem], open *ui.Signal[bool], onRun func(string)) {
	query, lit, top := ui.NewSignal(""), ui.NewSignal(0), ui.NewSignal(0)
	shown := ui.NewMemoFunc(func() []MenuItem { return filter(all.Get(), query.Get()) }, nil)
	run := func(id string) {
		list := all.Peek()
		i := place(list, id, menuID)
		if i < 0 || list[i].Disabled {
			return
		}
		slog.Debug("8bit: command palette", "label", text, "ran", list[i].Label)
		open.Set(false)
		if onRun != nil {
			onRun(id)
		}
	}
	// at is the lit match, held inside the list.
	at := func() int { return max(0, min(lit.Get(), len(shown.Get())-1)) }
	move := func(d int) {
		n := len(shown.Peek())
		to := max(0, min(min(lit.Peek(), n-1)+d, n-1))
		lit.Set(to)
		top.Set(max(0, min(top.Peek(), to, n-paletteRows), to-paletteRows+1))
	}
	root, editor := input.TextInput(text, query, input.TextInputOptions{Placeholder: "> …", Width: 228})
	editor.AutoFocus()
	root.OnChange(func() {
		lit.Set(0)
		top.Set(0)
	})
	editor.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyDown:
			move(1)
		case ui.KeyUp:
			move(-1)
		case ui.KeyEnter:
			if list := shown.Peek(); len(list) > 0 {
				run(list[max(0, min(lit.Peek(), len(list)-1))].ID)
			}
		default:
			return false
		}
		return true
	})
	window := func() []MenuItem {
		list := shown.Get()
		from := max(0, min(top.Get(), len(list)-paletteRows))
		return list[from:min(len(list), from+paletteRows)]
	}
	ui.Column().Style(style.Align(style.Stretch)).Children(func() {
		each(window, menuID, func(id string, it *ui.Memo[MenuItem]) {
			on := ui.NewMemo(func() bool {
				list := shown.Get()
				return len(list) > 0 && list[at()].ID == id
			})
			row := ui.Row().Role(ui.RoleListItem).Label(ui.NewMemo(func() string { return it.Get().Label })).Style(style.Height(k.D(pixel.LineHeight)))
			ui.Effect(func() {
				why := ""
				if it.Get().Disabled {
					why = k.Msg("disabled")
				}
				row.Description(why)
			})
			row.OnClick(func() { run(id) })
			pixel.Paint(k, row, func(g pixel.Canvas) { menuRow(g, it.Peek(), on.Peek()) }, func() {
				it.Get()
				on.Get()
			})
		})
	})
}

// filter keeps commands holding q, prefix matches first.
func filter(commands []MenuItem, q string) []MenuItem {
	q = strings.ToLower(strings.TrimSpace(q))
	var starts, holds []MenuItem
	for _, it := range commands {
		switch l := strings.ToLower(it.Label); {
		case it.Separator:
		case strings.HasPrefix(l, q):
			starts = append(starts, it)
		case strings.Contains(l, q):
			holds = append(holds, it)
		}
	}
	return append(starts, holds...)
}
