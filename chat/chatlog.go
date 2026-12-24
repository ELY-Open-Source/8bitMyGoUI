package chat

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ChatLogOptions struct {
	// Width and Height are dots; zeros mean 220 by 140.
	Width, Height int
}

// ChatLog scrolls messages and follows the end while there.
func ChatLog(text string, o ChatLogOptions, content func()) ui.Element {
	need("ChatLog", text, "content", content)
	k := pixel.K()
	w, h := pixel.Or("ChatLog Width", o.Width, 220), pixel.Or("ChatLog Height", o.Height, 140)
	box := ui.Box().Style(style.Width(k.D(w)), style.Height(k.D(h)))
	return box.Children(func() {
		layout.ScrollArea(ui.NewScrollState(), layout.ScrollAreaOptions{Label: text, Follow: true}, func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(k.D(4)), style.Gap(k.D(4))).Children(content)
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	})
}
