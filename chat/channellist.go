package chat

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Channel is a # channel; Unread marks new messages.
type Channel struct {
	ID     string
	Name   string
	Unread bool
}

type ChannelListOptions struct {
	// Width and Height are dots; zeros mean 140 by 120.
	Width, Height int
	// OnSubmit hears Enter, or a double click on a row.
	OnSubmit func(id string)
}

// ChannelList lists # channels; unread ones glow with a dot.
func ChannelList[V ui.ListValue[Channel]](text string, chans V, selected *ui.Signal[string], o ChannelListOptions) ui.Element {
	need("ChannelList", text, "chans", chans)
	need("ChannelList", text, "selected signal", selected)
	k := pixel.K()
	w := pixel.Or("ChannelList Width", o.Width, 140)
	room := w - 14 - 8 - 10
	name := func(ch Channel) string {
		if ch.Unread {
			return ch.Name + ", " + k.Msg("new_messages")
		}
		return ch.Name
	}
	lo := data.ListOptions[Channel]{Height: pixel.Or("ChannelList Height", o.Height, 120), OnSubmit: func(ch Channel) {
		if o.OnSubmit != nil {
			o.OnSubmit(ch.ID)
		}
	}}
	return list(text, reader[Channel](chans), func(ch Channel) string { return ch.ID }, selected, w, lo, name, func(ch Channel) {
		ink := pixel.Faint
		if ch.Unread {
			ink = pixel.Ink
		}
		shown := "# " + line(ch.Name, room)
		el := ui.Box().Style(style.Width(style.Fill), style.Height(k.D(pixel.LineHeight)))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			g.Text(0, 0, shown, ink, 1)
			if ch.Unread {
				g.Disc(g.W-5, pixel.LineHeight/2, 2, pixel.Accent)
			}
		}, nil)
	})
}
