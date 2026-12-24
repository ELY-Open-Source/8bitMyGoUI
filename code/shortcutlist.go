package code

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Shortcut is an action and its keys, pressed together.
type Shortcut struct {
	ID, Action string
	Keys       []string
}

type ShortcutListOptions struct {
	// Width is in dots; zero means 220.
	Width int
}

// ShortcutList pairs actions with their keycaps.
func ShortcutList[V ui.ListValue[Shortcut]](label string, items V, o ShortcutListOptions) ui.Element {
	need("ShortcutList", label, "items", items)
	k, read := pixel.K(), list[Shortcut](items)
	checked := ui.NewMemoFunc(func() []Shortcut {
		all := read()
		for _, it := range all {
			if len(it.Keys) == 0 {
				panic(fmt.Sprintf("code: ShortcutList action %q has no keys", it.Action))
			}
		}
		return all
	}, nil)
	checked.Peek()
	col := ui.Column().Style(style.Width(k.D(pixel.Or("ShortcutList Width", o.Width, 220))), style.Gap(k.D(3))).Role(ui.RoleGroup).Label(label)
	return col.Children(func() {
		pixel.For(checked, func(it Shortcut) string { return it.ID }, func(it Shortcut) {
			ui.Row().Style(style.Width(style.Fill), style.Gap(k.D(4)), style.Align(style.Center)).Role(ui.RoleText).Label(it.Action + ", " + strings.Join(it.Keys, "+")).Children(func() {
				pixel.Text(it.Action, pixel.TextOptions{}).Style(style.Grow(1))
				// Long chords wrap rather than run off the edge.
				ui.Row().Style(style.Wrap(true), style.Gap(k.D(2)), style.Align(style.Center)).Children(func() {
					for i, key := range it.Keys {
						if i > 0 {
							pixel.Text("+", pixel.TextOptions{Slot: pixel.Faint})
						}
						text.Kbd(key, text.KbdOptions{})
					}
				})
			})
		})
	})
}
