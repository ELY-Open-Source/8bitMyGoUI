package text

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var quoteMark = pixel.MustSprite(`
	.##..##.
	#...#...
	##..##..
	##..##..
`)

type QuoteOptions struct {
	Cite string
}

// Quote is a block quote with bar, mark and cite.
func Quote[S ui.StringValue](s S, o QuoteOptions) ui.Element {
	k, read := pixel.K(), words("Quote", s)
	// All of a quote waits for its text.
	waits := func() { read.Get() }
	return ui.Row().Style(style.Gap(k.D(6)), style.Align(style.Stretch)).Role(ui.RoleGroup).Children(func() {
		bar := ui.Box().Style(style.Width(k.D(2)))
		pixel.Paint(k, bar, func(g pixel.Canvas) { g.Rect(0, 0, g.W, g.H, pixel.Accent) }, waits)
		ui.Column().Style(style.Grow(1), style.Gap(k.D(2))).Children(func() {
			mark := ui.Box().Style(style.Width(k.D(quoteMark.W)), style.Height(k.D(quoteMark.H)))
			pixel.Paint(k, mark, func(g pixel.Canvas) { g.Sprite(0, 0, quoteMark, 0, pixel.Accent, 1) }, waits)
			Paragraph(read, ParagraphOptions{})
			if o.Cite != "" {
				cite := func() string {
					waits()
					return "— " + o.Cite
				}
				pixel.Text(cite, pixel.TextOptions{Slot: pixel.Faint})
			}
		})
	})
}
