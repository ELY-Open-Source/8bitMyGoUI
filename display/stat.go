package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var (
	rise = pixel.MustSprite(`
		..#..
		.###.
		#####
	`)
	fall = pixel.MustSprite(`
		#####
		.###.
		..#..
	`)
)

type StatOptions struct {
	// Delta follows, ▲ in Good; empty hides it.
	Delta func() string
	// Down follows: it turns the delta to ▼ in Bad.
	Down func() bool
}

// Stat is a big value with a label and delta.
func Stat[L, V ui.StringValue](label L, value V, o StatOptions) ui.Element {
	k, title := pixel.K(), words("Stat", "label", label)
	big := words(who("Stat", title.Peek()), "value", value)
	delta, down := pixel.Flag(o.Delta), pixel.Flag(o.Down)
	el := ui.Column().Role(ui.RoleGroup).Label(title).Style(s.Gap(k.D(1)))
	return el.Children(func() {
		pixel.Text(title, pixel.TextOptions{Slot: pixel.Faint})
		pixel.Text(big, pixel.TextOptions{Scale: 2})
		pixel.Show(func() bool { return delta.Get() != "" }, func() {
			ui.Row().Style(s.Gap(k.D(3))).Children(func() {
				pixel.Show(down, func() { Icon(fall, IconOptions{Slot: pixel.Bad}) }, func() { Icon(rise, IconOptions{Slot: pixel.Good}) })
				pixel.Text(delta, pixel.TextOptions{Pick: func(*pixel.Palette) pixel.Slot {
					if down.Get() {
						return pixel.Bad
					}
					return pixel.Good
				}})
			})
		})
	})
}
