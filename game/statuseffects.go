package game

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Effect is a buff, or a debuff, with turns left.
type Effect struct {
	Sprite *pixel.Sprite
	Name   string
	// Turns left; zero hides the count.
	Turns  int
	Debuff bool
}

type StatusEffectsOptions struct{}

// StatusEffects rows effect icons: buffs edged Good, debuffs Bad.
func StatusEffects[V ui.ListValue[Effect]](text string, effects V, o StatusEffectsOptions) ui.Element {
	k := pixel.K()
	all := followed(reader[Effect]("StatusEffects", text, effects), func(list []Effect) {
		for _, ef := range list {
			if ef.Sprite == nil || ef.Turns < 0 {
				panic(fmt.Sprintf("game: effect %q has no sprite or %d turns", ef.Name, ef.Turns))
			}
		}
	})
	all.Peek()
	el := ui.Box().Role(ui.RoleImage).Label(text).Description(func() string {
		var parts []string
		for _, ef := range all.Get() {
			s := ef.Name
			if ef.Turns > 0 {
				s += " " + strconv.Itoa(ef.Turns)
			}
			parts = append(parts, s)
		}
		return strings.Join(parts, ", ")
	})
	sized(k, el, func() int { return len(all.Get()) * 17 }, func() int { return 16 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i, ef := range all.Peek() {
			x, edge := i*17, pixel.Good
			if ef.Debuff {
				edge = pixel.Bad
			}
			g.Frame(x, 0, 16, 16, pixel.Flat, pixel.Well)
			g.Rect(x+1, 1, 14, 1, edge)
			g.Sprite(x+(16-ef.Sprite.W)/2, (16-ef.Sprite.H)/2, ef.Sprite, 0, pixel.Ink, 1)
			if ef.Turns > 0 {
				n := strconv.Itoa(ef.Turns)
				g.Rect(x+15-pixel.MicroWidth(n)-2, 9, pixel.MicroWidth(n)+2, 7, edge)
				g.Micro(x+14-pixel.MicroWidth(n), 10, n, pixel.AccentInk, 1)
			}
		}
	}, func() { all.Get() })
	return el
}
