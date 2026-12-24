package game

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Stat is a named number on a sheet.
type Stat struct {
	Name  string
	Value int
}

// Character is who a character sheet describes.
type Character struct {
	Name, Class string
	Level       int
	Portrait    *pixel.Sprite
	Stats       []Stat
}

type CharacterSheetOptions struct{}

// CharacterSheet shows a portrait, name, class, level and stats.
func CharacterSheet(h func() Character, o CharacterSheetOptions) ui.Element {
	k := pixel.K()
	need("CharacterSheet", "", "non-nil h", h)
	read := ui.NewMemoFunc(func() Character {
		who := h()
		if who.Portrait == nil || who.Level < 1 {
			panic(fmt.Sprintf("game: character %q needs a portrait and a level (%d)", who.Name, who.Level))
		}
		who.Stats = slices.Clone(who.Stats)
		return who
	}, nil)
	read.Peek()
	// Stats stand in a column: names Faint, values right-aligned.
	columns := func() (w int) {
		name, value := 0, 0
		for _, s := range read.Get().Stats {
			name, value = max(name, pixel.Measure(s.Name)), max(value, pixel.Measure(strconv.Itoa(s.Value)))
		}
		return name + 8 + value
	}
	root := ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Start)).Role(ui.RoleGroup).Label(func() string { return read.Get().Name })
	return root.Children(func() {
		face := ui.Box()
		sized(k, face, func() int { return 40 }, func() int { return 40 })
		pixel.Paint(k, face, func(g pixel.Canvas) {
			g.Frame(0, 0, 40, 40, pixel.Sunken, pixel.Well)
			g.Sprite(2, 2, read.Peek().Portrait, 0, pixel.Ink, 3)
		}, func() { read.Get() })
		ui.Column().Style(style.Gap(k.D(3))).Children(func() {
			text.ShadowText(func() string { return read.Get().Name }, text.ShadowTextOptions{Scale: 2})
			pixel.Text(func() string {
				who := read.Get()
				return who.Class + "  " + fmt.Sprintf(k.Msg("level"), who.Level)
			}, pixel.TextOptions{Slot: pixel.Faint})
			stats := ui.Box().Role(ui.RoleText).Label(func() string {
				var parts []string
				for _, s := range read.Get().Stats {
					parts = append(parts, s.Name+" "+strconv.Itoa(s.Value))
				}
				return strings.Join(parts, ", ")
			})
			sized(k, stats, columns, func() int { return len(read.Get().Stats) * pixel.LineHeight })
			pixel.Paint(k, stats, func(g pixel.Canvas) {
				for i, s := range read.Peek().Stats {
					n := strconv.Itoa(s.Value)
					g.Text(0, i*pixel.LineHeight, s.Name, pixel.Faint, 1)
					g.Text(g.W-pixel.Measure(n), i*pixel.LineHeight, n, pixel.Ink, 1)
				}
			}, func() { read.Get() })
		})
	})
}
