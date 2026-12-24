package tabletop

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ScoreTrackOptions struct {
	// Spaces on the track; zero means 30.
	Spaces int
}

const space = 20

// ScoreTrack winds a path; player meeples mark their scores.
func ScoreTrack[V ui.ListValue[int]](text string, scores V, o ScoreTrackOptions) ui.Element {
	need("ScoreTrack", text, "scores", scores)
	k, read := pixel.K(), items[int](scores)
	n := pixel.Or("ScoreTrack Spaces", o.Spaces, 30)
	// A space prints three digits at most.
	bad := func(count int) {
		panic(fmt.Sprintf("tabletop: ScoreTrack for %d players on %d spaces", count, n))
	}
	// Pending scores are not yet empty.
	_, pending := any(scores).(*ui.Async[[]int])
	if first := ui.Untrack(read); n > 999 || !pending && len(first) == 0 {
		bad(len(first))
	}
	seats := ui.NewMemoFunc(func() []int {
		list := read()
		if len(list) > len(players) {
			bad(len(list))
		}
		for _, v := range list {
			if v < 0 {
				panic(fmt.Sprintf("tabletop: ScoreTrack score %d", v))
			}
		}
		return slices.Clone(list)
	}, nil)
	ui.Untrack(seats.Get)
	ui.Effect(func() { seats.Get() })
	said := func() string {
		var all []string
		for i, v := range seats.Get() {
			all = append(all, fmt.Sprintf(k.Msg("player_score"), i+1, v))
		}
		return strings.Join(all, ", ")
	}
	cols := min(n, 10)
	rows := (n + cols - 1) / cols
	// at places space i; rows snake back and forth.
	at := func(i int) (int, int) {
		x, y := i%cols, i/cols
		if y%2 == 1 {
			x = cols - 1 - x
		}
		return x * space, y * space
	}
	el := ui.Box().Style(s.Width(k.D(cols*space)), s.Height(k.D(rows*space))).Role(ui.RoleImage).Label(text).Description(said)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		scores := seats.Peek()
		for i := range n {
			x, y := at(i)
			fill := pixel.Face
			if i%5 == 0 {
				fill = pixel.Lit
			}
			g.Frame(x, y, space, space, pixel.Flat, fill)
			g.Micro(x+2, y+2, strconv.Itoa(i), pixel.Faint, 1)
		}
		// A lone player stands as a meeple; crowds, small pawns.
		crowd := map[int]int{}
		for _, s := range scores {
			crowd[s%n]++
		}
		seen := map[int]int{}
		for i, s := range scores {
			x, y := at(s % n)
			if crowd[s%n] == 1 {
				g.Silhouette(x+3, y+7, icon.Meeple, 0, pixel.Edge, 1)
				g.Sprite(x+4, y+7, icon.Meeple, 0, players[i], 1)
				continue
			}
			j := seen[s%n]
			seen[s%n]++
			g.Rect(x+2+j%3*6, y+8+j/3*6, 5, 5, pixel.Edge)
			g.Rect(x+3+j%3*6, y+9+j/3*6, 3, 3, players[i])
		}
	}, func() { seats.Get() })
	return el
}
