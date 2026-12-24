package chat

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Conversation is a ChatList row; Unread counts new lines.
type Conversation struct {
	ID         string
	Name, Last string
	Unread     int
}

type ChatListOptions struct {
	// Width and Height are dots; zeros mean 200 by 120.
	Width, Height int
	// OnSubmit hears Enter, or a double click on a row.
	OnSubmit func(id string)
}

// ChatList lists conversations: avatar, last line, unread badge.
func ChatList[V ui.ListValue[Conversation]](text string, convs V, selected *ui.Signal[string], o ChatListOptions) ui.Element {
	need("ChatList", text, "convs", convs)
	need("ChatList", text, "selected signal", selected)
	k := pixel.K()
	w := pixel.Or("ChatList Width", o.Width, 200)
	// Rows lose the ▶ gutter, the avatar and the badge.
	room := w - 14 - 16 - 4 - 22
	read := reader[Conversation](convs)
	checked := func() []Conversation {
		all := read()
		for _, cv := range all {
			if cv.Unread < 0 {
				panic("chat: ChatList unread count is negative")
			}
		}
		return all
	}
	name := func(cv Conversation) string {
		if cv.Unread > 0 {
			return fmt.Sprintf("%s: %s, "+k.Msg("unread"), cv.Name, cv.Last, cv.Unread)
		}
		return cv.Name + ": " + cv.Last
	}
	lo := data.ListOptions[Conversation]{Height: pixel.Or("ChatList Height", o.Height, 120), OnSubmit: func(cv Conversation) {
		if o.OnSubmit != nil {
			o.OnSubmit(cv.ID)
		}
	}}
	return list(text, checked, func(cv Conversation) string { return cv.ID }, selected, w, lo, name, func(cv Conversation) {
		ui.Row().Style(style.Gap(k.D(4)), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
			display.Avatar(cv.Name, display.AvatarOptions{})
			ui.Column().Style(style.Grow(1)).Children(func() {
				pixel.Text(line(cv.Name, room), pixel.TextOptions{})
				pixel.Text(line(cv.Last, room), pixel.TextOptions{Slot: pixel.Faint})
			})
			if cv.Unread > 0 {
				display.Badge(func() int { return cv.Unread }, display.BadgeOptions{})
			}
		})
	})
}
