package navigation

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CommandMenuOptions struct {
	// AutoFocus takes the focus when the menu appears.
	AutoFocus bool
	// OnChoose hears the ID of the item taken.
	OnChoose func(id string)
	// OnCancel hears Escape.
	OnCancel func()
}

// CommandMenu is a JRPG command window with a bobbing ▶.
func CommandMenu[V ui.ListValue[MenuItem]](text string, items V, o CommandMenuOptions) ui.Element {
	k, all := pixel.K(), listed("CommandMenu", text, items, menuID)
	if x, ok := any(items).([]MenuItem); ok {
		needs("CommandMenu", text, len(x) > 0, "non-empty items")
	}
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleList).Label(text))
	// An off menu never takes the focus.
	if o.AutoFocus && !k.Inert().Peek() {
		el.AutoFocus()
	}
	cur := ui.NewSignal(0)
	// at is the lit row, held inside the list.
	at := func() int { return max(0, min(cur.Get(), len(all.Get())-1)) }
	width := ui.NewMemo(func() int {
		w := 0
		for _, it := range all.Get() {
			w = max(w, pixel.Measure(it.Label))
		}
		return w + 28
	})
	el.Style(style.Width(func() float32 { return k.D(width.Get()) }), style.Height(func() float32 { return k.D(len(all.Get())*pixel.LineHeight + 8) }))
	pick := func(i int) {
		list := all.Peek()
		if i < 0 || i >= len(list) || list[i].Disabled {
			return
		}
		slog.Debug("8bit: command", "label", text, "item", list[i].Label)
		if o.OnChoose != nil {
			o.OnChoose(list[i].ID)
		}
	}
	lit := func() int { return max(0, min(cur.Peek(), len(all.Peek())-1)) }
	el.OnKey(func(ev ui.KeyEvent) bool {
		n := len(all.Peek())
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyDown, ui.KeyUp:
			d := 1
			if ev.Key == ui.KeyUp {
				d = n - 1
			}
			if n > 0 {
				cur.Set((lit() + d) % n)
			}
		case ui.KeyEnter, ui.KeySpace:
			pick(lit())
		case ui.KeyEscape:
			slog.Debug("8bit: command canceled", "label", text)
			if o.OnCancel != nil {
				o.OnCancel()
			}
		default:
			return false
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 || ev.X >= k.D(width.Peek()) {
			return
		}
		if i := int(ev.Y/k.Dot()-4) / pixel.LineHeight; i >= 0 && i < len(all.Peek()) {
			cur.Set(i)
			pick(i)
		}
	})
	ui.Effect(func() {
		if list := all.Get(); len(list) > 0 {
			el.Description(list[at()].Label)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, on := g.State(el), lit()
		g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Face)
		for i, it := range all.Peek() {
			y, ink := 4+i*pixel.LineHeight, pixel.Ink
			if it.Disabled {
				ink = pixel.Faint
			}
			if i == on {
				g.Sprite(6+g.Step(4)%2, y+5, pointer, 0, pixel.Accent, 1)
			}
			g.Text(16, y, it.Label, ink, 1)
		}
		g.Finish(st)
	}, func() {
		all.Get()
		cur.Get()
	})
	return el
}
