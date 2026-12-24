package data

import (
	"fmt"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Score is a leaderboard entry.
type Score struct {
	ID, Name string
	Score    int
}

type LeaderboardOptions struct {
	// Player is your row, marked; -1 marks none.
	Player int
}

// Leaderboard ranks scores; the top three wear medals.
func Leaderboard[V ui.ListValue[Score]](scores V, o LeaderboardOptions) ui.Element {
	need("Leaderboard", "", "scores", scores)
	k := pixel.K()
	all := reader[Score](scores)
	check := func(n int) {
		if o.Player < -1 || o.Player >= n {
			panic(fmt.Sprintf("data: Leaderboard Player %d of %d", o.Player, n))
		}
	}
	count := ui.NewMemo(func() int { return len(all()) })
	check(ui.Untrack(count.Get))
	// An emptied list is no fault of Player's.
	ui.Effect(func() {
		if n := count.Get(); n > 0 {
			check(n)
		}
	})
	col := ui.Column().Role(ui.RoleTable)
	col.Children(func() {
		pixel.For(scores, func(sc Score) string { return sc.ID }, func(sc Score) {
			rank := ui.NewMemo(func() int {
				return slices.IndexFunc(all(), func(x Score) bool { return x.ID == sc.ID })
			})
			you := ui.NewMemo(func() bool { return rank.Get() == o.Player })
			ink := func(p *pixel.Palette) pixel.Slot {
				if you.Get() {
					return pixel.AccentInk
				}
				return pixel.Ink
			}
			row := ui.Row().Style(s.Height(k.D(pixel.LineHeight+4)), s.Gap(k.D(6)), s.Padding(0, k.D(4)), s.Align(s.Center)).
				Role(ui.RoleRow).Label(func() string { return fmt.Sprintf("%d %s %d", rank.Get()+1, sc.Name, sc.Score) })
			pixel.Paint(k, row, func(g pixel.Canvas) {
				if you.Peek() {
					g.Rect(0, 0, g.W, g.H, pixel.Accent)
				} else if rank.Peek()%2 == 1 {
					g.Veil(0, 0, g.W, g.H, pixel.Shade, 4)
				}
			}, func() {
				you.Get()
				rank.Get()
			})
			row.Children(func() {
				ui.Box().Style(s.Width(k.D(14)), s.NoShrink(true), s.Align(s.Center)).Children(func() {
					pixel.DynamicOn(func() [2]any { return [2]any{rank.Get(), you.Get()} }, func([2]any) {
						if i := rank.Peek(); i >= 0 && i < 3 {
							display.Medal(display.Rank(i), display.MedalOptions{})
						} else {
							slot := pixel.Ink
							if you.Peek() {
								slot = pixel.AccentInk
							}
							text.MicroText(strconv.Itoa(i+1), text.MicroTextOptions{Slot: slot})
						}
					})
				})
				pixel.Text(sc.Name, pixel.TextOptions{Pick: ink})
				ui.Box().Style(s.Grow(1))
				pixel.Dynamic(func() {
					slot := pixel.Ink
					if you.Get() {
						slot = pixel.AccentInk
					}
					text.MicroText(fmt.Sprintf("%07d", sc.Score), text.MicroTextOptions{Slot: slot})
				})
			})
		})
	})
	return col
}
