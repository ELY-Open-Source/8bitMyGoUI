package chat

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type UnreadDividerOptions struct {
	// Width is in dots; zero means 200.
	Width int
}

// UnreadDivider rules NEW MESSAGES in Bad above the first unread.
func UnreadDivider(o UnreadDividerOptions) ui.Element {
	k := pixel.K()
	return rule(k, pixel.Fixed(k.Msg("new_messages")), pixel.Or("UnreadDivider Width", o.Width, 200), pixel.Bad, pixel.Bad)
}
