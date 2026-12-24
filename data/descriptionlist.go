package data

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type DescriptionListOptions struct {
	// TermWidth is the terms' column in dots; zero means 80.
	TermWidth int
}

// DescriptionList sets terms beside their descriptions.
func DescriptionList[K comparable, V ui.ListValue[[2]string]](pairs V, key func([2]string) K, o DescriptionListOptions) ui.Element {
	need("DescriptionList", "", "pairs", pairs)
	needKey("DescriptionList", "", key)
	k := pixel.K()
	tw := pixel.Or("DescriptionList TermWidth", o.TermWidth, 80)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(k.D(4)))
	col.Children(func() {
		pixel.For(pairs, key, func(p [2]string) {
			ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(8))).Children(func() {
				ui.Box().Style(s.Width(k.D(tw)), s.NoShrink(true)).Children(func() {
					text.Paragraph(p[0], text.ParagraphOptions{Slot: pixel.Faint})
				})
				ui.Column().Style(s.Grow(1)).Children(func() { text.Paragraph(p[1], text.ParagraphOptions{}) })
			})
		})
	})
	return col
}
