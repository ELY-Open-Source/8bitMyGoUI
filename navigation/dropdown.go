package navigation

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DropdownMenuOptions struct {
	// OnChoose hears the ID of the item taken.
	OnChoose func(id string)
}

// DropdownMenu is a button opening a menu of items.
func DropdownMenu[V ui.ListValue[MenuItem]](text string, items V, o DropdownMenuOptions) ui.Element {
	k, in, all, open := pixel.K(), pixel.Keep(), listed("DropdownMenu", text, items, menuID), ui.NewSignal(false)
	el := input.Button(text+" ▼", func() {}, input.ButtonOptions{Label: text})
	// MenuBase's click replaces the empty one.
	m := el.MenuBase(open)
	shutOver(k, el, open, false)
	popup(k, in, m, open, all.Get, func(it MenuItem) {
		slog.Debug("8bit: dropdown", "label", text, "item", it.Label)
		if o.OnChoose != nil {
			o.OnChoose(it.ID)
		}
	}, nil)
	return el
}
