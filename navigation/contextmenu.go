package navigation

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ContextMenuOptions struct {
	// OnChoose hears the ID of the item taken.
	OnChoose func(id string)
}

// ContextMenu opens on right click or the menu key.
func ContextMenu[V ui.ListValue[MenuItem]](text string, items V, o ContextMenuOptions, content func()) ui.Element {
	k, in, all, open := pixel.K(), pixel.Keep(), listed("ContextMenu", text, items, menuID), ui.NewSignal(false)
	// The area takes focus, so the menu key reaches it.
	area := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text))
	m := ui.ContextMenuBase(area, open)
	ui.Effect(func() {
		why := ""
		if k.Inert().Get() {
			why = k.Msg("disabled")
		}
		area.Description(why)
	})
	shutOver(k, area, open, true)
	area.Children(content)
	popup(k, in, m, open, all.Get, func(it MenuItem) {
		slog.Debug("8bit: context menu", "item", it.Label)
		if o.OnChoose != nil {
			o.OnChoose(it.ID)
		}
	}, nil)
	return area
}
