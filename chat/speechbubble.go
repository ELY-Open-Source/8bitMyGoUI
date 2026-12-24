package chat

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type SpeechBubbleOptions struct {
	// Width wraps the text; zero means 140.
	Width int
}

// SpeechBubble shows who said what, when; tail their side.
func SpeechBubble(m Message, o SpeechBubbleOptions) ui.Element {
	k := pixel.K()
	w := pixel.Or("SpeechBubble Width", o.Width, 140)
	// Yours sit right on Accent, written in AccentInk.
	side, tail, fill, ink := style.Start, display.Left, pixel.Lit, pixel.Ink
	if m.Mine {
		side, tail, fill, ink = style.End, display.Right, pixel.Accent, pixel.AccentInk
	}
	return ui.Column().Style(style.AlignSelf(side), style.Align(side), style.Gap(k.D(1))).Children(func() {
		pixel.Text(line(m.From, w), pixel.TextOptions{Slot: pixel.Faint})
		display.Bubble(display.BubbleOptions{Tail: pixel.Fixed(tail), At: pixel.Fixed(4), Fill: fill}, func() {
			para(k, m.Text, w, 0, ink)
		})
		text.MicroText(clock(m.At), text.MicroTextOptions{Slot: pixel.Faint})
	})
}
