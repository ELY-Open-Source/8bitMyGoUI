package desk

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DesktopIconOptions struct {
	// Chosen inverts it, as a chosen icon does.
	Chosen func() bool
	// OnClick chooses it; OnOpen is a double click or Enter.
	OnClick, OnOpen func()
}

const iconW, iconH = 72, 60

// DesktopIcon is an icon over its label; chosen, it inverts.
func DesktopIcon(label string, icon *pixel.Sprite, o DesktopIconOptions) ui.Element {
	k := pixel.K()
	sp := sprite("DesktopIcon", icon)
	if label == "" {
		panic("desk: DesktopIcon has no label")
	}
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleButton).Label(label))
	open := func() {
		slog.Debug("8bit: desktop icon chosen", "label", label, "opened", true)
		if o.OnOpen != nil {
			o.OnOpen()
		}
	}
	el.OnClick(func() {
		slog.Debug("8bit: desktop icon chosen", "label", label, "opened", false)
		if o.OnClick != nil {
			o.OnClick()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
			open()
		}
	})
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEnter {
			return false
		}
		open()
		return true
	})
	lines := pixel.Wrap(label, iconW-4, 2)
	chosen := pixel.Flag(o.Chosen)
	el.Style(style.Width(k.D(iconW)), style.Height(k.D(iconH)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		tile(g, 0, 0, iconW, sp, lines, chosen.Peek())
		g.Finish(g.State(el))
	}, func() { chosen.Get() })
	return el
}
