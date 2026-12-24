package data

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Monster is a bestiary entry; unseen ones keep their secrets.
type Monster struct {
	Sprite *pixel.Sprite
	Name   string
	Stats  [][2]string
	Notes  string
	Seen   bool
}

type BestiaryOptions struct {
	// Scale enlarges the sprite, 1–4; zero means 2.
	Scale int
}

// Bestiary is a monster card; unseen ones are silhouettes.
func Bestiary(monster func() Monster, o BestiaryOptions) ui.Element {
	need("Bestiary", "", "monster", monster)
	k := pixel.K()
	sc := pixel.Or("Bestiary Scale", o.Scale, 2)
	check := func(m Monster) {
		if m.Sprite == nil || sc > 4 {
			panic(fmt.Sprintf("data: Bestiary %q needs a Sprite and Scale 1–4", m.Name))
		}
	}
	check(ui.Untrack(monster))
	box := ui.Column()
	box.Children(func() {
		pixel.Dynamic(func() {
			m := monster()
			check(m)
			hide := func(v string) string {
				if m.Seen {
					return v
				}
				return k.Msg("unknown")
			}
			title := hide(m.Name)
			layout.Card(layout.CardOptions{Title: pixel.Fixed(title)}, func() {
				ui.Row().Style(s.Gap(k.D(8))).Children(func() {
					art := ui.Box().Style(s.Width(k.D(m.Sprite.W*sc+8)), s.Height(k.D(m.Sprite.H*sc+8)), s.NoShrink(true)).Role(ui.RoleImage).Label(title)
					pixel.Paint(k, art, func(g pixel.Canvas) {
						g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
						if m.Seen {
							g.Sprite(4, 4, m.Sprite, 0, pixel.Ink, sc)
						} else {
							g.Silhouette(4, 4, m.Sprite, 0, pixel.Shade, sc)
						}
					}, nil)
					ui.Column().Style(s.Grow(1), s.Gap(k.D(2))).Children(func() {
						for _, stat := range m.Stats {
							display.KeyValue(stat[0], hide(stat[1]), display.KeyValueOptions{})
						}
					})
				})
				ui.Box().Style(s.Height(k.D(6)))
				text.Paragraph(hide(m.Notes), text.ParagraphOptions{})
			})
		})
	})
	return box
}
