package navigation

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type Menu struct {
	ID    string
	Title string
	Items []MenuItem
}

func barID(m Menu) string { return m.ID }

type MenuBarOptions struct {
	// OnChoose hears the menu's ID and the item's.
	OnChoose func(menu, item string)
}

// MenuBar is a bar of menus; arrows go across, down.
func MenuBar[V ui.ListValue[Menu]](text string, menus V, o MenuBarOptions) ui.Element {
	k, in, all := pixel.K(), pixel.Keep(), listed("MenuBar", text, menus, barID)
	root := ui.Row().Style(style.Gap(k.D(2)), style.Padding(k.D(2), k.D(4)), style.Align(style.Center)).
		FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(text)
	pixel.Paint(k, root, func(g pixel.Canvas) {
		g.Rect(0, 0, g.W, g.H, pixel.Face)
		g.HLine(0, g.H-1, g.W, pixel.Edge)
	}, nil)
	opens := map[string]*ui.Signal[bool]{}
	// shown is the ID of the open menu, if any.
	shown := func() (string, bool) {
		for id, open := range opens {
			if open.Peek() {
				return id, true
			}
		}
		return "", false
	}
	turn := func(to string) {
		if from, ok := shown(); ok && from != to {
			opens[from].Set(false)
			opens[to].Set(true)
		}
	}
	// Left and Right hand an open menu to its neighbor.
	across := func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyLeft && ev.Key != ui.KeyRight {
			return false
		}
		list := all.Peek()
		from, _ := shown()
		if i, n := place(list, from, barID), len(list); i >= 0 {
			d := 1
			if ev.Key == ui.KeyLeft {
				d = n - 1
			}
			turn(list[(i+d)%n].ID)
		}
		return true
	}
	root.Children(func() {
		pixel.For(func() []string {
			var ids []string
			for _, m := range all.Get() {
				ids = append(ids, m.ID)
			}
			return ids
		}, func(id string) string { return id }, func(id string) {
			open := ui.NewSignal(false)
			opens[id] = open
			ui.OnCleanup(func() { delete(opens, id) })
			menu := func() Menu {
				list := all.Get()
				if i := place(list, id, barID); i >= 0 {
					return list[i]
				}
				return Menu{}
			}
			title := ui.NewMemo(func() string { return menu().Title })
			el := input.Button(title, func() {}, input.ButtonOptions{Variant: pixel.Fixed(input.Ghost), Size: input.Small})
			// MenuBase's click replaces the empty one.
			m := el.MenuBase(open)
			// Only a moving pointer hands the bar to another title.
			el.OnPointerMove(func(_, _ float32) { turn(id) })
			shutOver(k, el, open, false)
			popup(k, in, m, open, func() []MenuItem { return menu().Items }, func(it MenuItem) {
				slog.Debug("8bit: menu bar", "menu", title.Peek(), "item", it.Label)
				if o.OnChoose != nil {
					o.OnChoose(id, it.ID)
				}
			}, across)
		})
	})
	return root
}
