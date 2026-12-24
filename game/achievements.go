package game

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Award is an achievement; locked ones show as silhouettes.
type Award struct {
	ID     string
	Sprite *pixel.Sprite
	Name   string
	// How tells how it is earned.
	How      string
	Unlocked bool
}

func awardID(a Award) string { return a.ID }

type AchievementsOptions struct {
	// Columns is the grid's width; zero means 6.
	Columns int
}

// tile is an award's cell, in dots.
const tile = 24

// Achievements grids awards; arrows read each one's name and how.
func Achievements[V ui.ListValue[Award]](text string, awards V, selected *ui.Signal[string], o AchievementsOptions) ui.Element {
	k := pixel.K()
	need("Achievements", text, "non-nil selected signal", selected)
	cols := pixel.Or("Achievements Columns", o.Columns, 6)
	all := followed(reader[Award]("Achievements", text, awards), func(list []Award) {
		unique("Achievements", text, list, awardID)
		for _, a := range list {
			if a.Sprite == nil {
				panic(fmt.Sprintf("game: award %q has no sprite", a.Name))
			}
		}
	})
	bad := func(at, n int) { panic(fmt.Sprintf("game: Achievements award %d of %d", at, n)) }
	if x, ok := any(awards).([]Award); ok && len(x) == 0 {
		bad(-1, 0)
	}
	at, cur := cursor(all, awardID, selected, bad)
	chosen := func() Award {
		if i := at(); i >= 0 {
			return all.Get()[i]
		}
		return Award{}
	}
	name := func() string {
		if a := chosen(); a.Unlocked {
			return a.Name
		}
		return k.Msg("unknown")
	}
	col := ui.Column().Style(style.Gap(k.D(4)))
	return col.Children(func() {
		pixel.Text(func() string {
			got := 0
			for _, a := range all.Get() {
				if a.Unlocked {
					got++
				}
			}
			return fmt.Sprintf(k.Msg("unlocked"), got, len(all.Get()))
		}, pixel.TextOptions{Slot: pixel.Accent})
		el := pixel.Pad(text, func() pixel.Cells { return pixel.Cells{Cols: cols, N: len(all.Get()), W: tile, H: tile} }, cur, nil)
		// Added first, it sets selected before the caller's OnChange.
		el.OnChange(func() {
			selected.Set(all.Peek()[cur.Peek()].ID)
			slog.Debug("8bit: achievement", "label", text, "award", cur.Peek())
			col.SetChanged()
		})
		el.Description(func() string { return name() + ": " + chosen().How })
		pixel.Paint(k, el, func(g pixel.Canvas) {
			for i, a := range all.Peek() {
				x, y := i%cols*tile, i/cols*tile
				sx, sy := x+(tile-a.Sprite.W)/2, y+(tile-a.Sprite.H)/2
				if a.Unlocked {
					g.Frame(x+1, y+1, tile-2, tile-2, pixel.Raised, pixel.Lit)
					g.Sprite(sx, sy, a.Sprite, 0, pixel.Ink, 1)
				} else {
					g.Frame(x+1, y+1, tile-2, tile-2, pixel.Sunken, pixel.Well)
					g.Silhouette(sx, sy, a.Sprite, 0, pixel.Shade, 1)
				}
				if i == cur.Peek() {
					g.Rect(x, y, tile, 1, pixel.Accent)
					g.Rect(x, y+tile-1, tile, 1, pixel.Accent)
					g.Rect(x, y, 1, tile, pixel.Accent)
					g.Rect(x+tile-1, y, 1, tile, pixel.Accent)
				}
			}
			g.Finish(g.State(el))
		}, func() {
			all.Get()
			cur.Get()
		})
		pixel.Text(name, pixel.TextOptions{})
		pixel.Text(func() string { return chosen().How }, pixel.TextOptions{Slot: pixel.Faint, Wrap: true})
	})
}
