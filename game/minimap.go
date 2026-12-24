package game

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Spot is a map tile, counted from the top left.
type Spot struct{ X, Y int }

// Marker is a colored spot on a map.
type Marker struct {
	Spot
	Slot pixel.Slot
}

type MinimapOptions struct {
	// Cell is a tile's side in dots; zero means 3.
	Cell int
}

// tiles color map runes: wall, floor, water, grass, rock, void.
var tiles = map[rune]pixel.Slot{'#': pixel.Edge, '.': pixel.Well, '~': pixel.Info, '"': pixel.Good, '^': pixel.Faint, ' ': pixel.Back}

// chart is a checked map as it shows.
type chart struct {
	grid   [][]rune
	seen   [][]bool
	player Spot
	marks  []Marker
}

func (m chart) size() (w, h int) {
	if len(m.grid) == 0 {
		return 0, 0
	}
	return len(m.grid[0]), len(m.grid)
}

// survey checks and copies a map.
func survey(rows []string, seen [][]bool, player Spot, marks []Marker) chart {
	m := chart{grid: make([][]rune, len(rows)), player: player, marks: slices.Clone(marks)}
	for y, row := range rows {
		m.grid[y] = []rune(row)
		if len(m.grid[y]) != len(m.grid[0]) {
			panic(fmt.Sprintf("game: Minimap row %d is %d tiles, not %d", y, len(m.grid[y]), len(m.grid[0])))
		}
		for _, r := range m.grid[y] {
			if _, ok := tiles[r]; !ok {
				panic(fmt.Sprintf("game: Minimap tile %q", r))
			}
		}
	}
	w, h := m.size()
	for y := range seen {
		if len(seen) != h || len(seen[y]) != w {
			panic(fmt.Sprintf("game: Minimap fog is not %d×%d", w, h))
		}
		m.seen = append(m.seen, slices.Clone(seen[y]))
	}
	// An emptied map has nowhere to stand.
	if h == 0 {
		return m
	}
	for _, s := range append([]Marker{{Spot: player}}, marks...) {
		if s.X < 0 || s.X >= w || s.Y < 0 || s.Y >= h {
			panic(fmt.Sprintf("game: Minimap spot %v is off the %d×%d map", s.Spot, w, h))
		}
	}
	return m
}

// Minimap draws tiles, fog where unseen, player and marks.
func Minimap[R ui.ListValue[string], M ui.ListValue[Marker]](text string, rows R, seen func() [][]bool, player func() Spot, marks M, o MinimapOptions) ui.Element {
	k := pixel.K()
	cell := pixel.Or("Minimap Cell", o.Cell, 3)
	readRows, readMarks := reader[string]("Minimap", text, rows), reader[Marker]("Minimap", text, marks)
	need("Minimap", text, "non-nil player", player)
	if x, ok := any(rows).([]string); ok && len(x) == 0 {
		panic("game: Minimap has no rows")
	}
	read := ui.NewMemoFunc(func() chart {
		var fog [][]bool
		if seen != nil {
			fog = seen()
		}
		return survey(readRows(), fog, player(), readMarks())
	}, nil)
	read.Peek()
	el := ui.Box().Role(ui.RoleImage).Label(text).Description(func() string {
		at := read.Get().player
		return strconv.Itoa(at.X) + ", " + strconv.Itoa(at.Y)
	})
	sized(k, el, func() int { w, _ := read.Get().size(); return w*cell + 2 },
		func() int { _, h := read.Get().size(); return h*cell + 2 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		m := read.Peek()
		g.Frame(0, 0, g.W, g.H, pixel.Flat, pixel.Back)
		for y, row := range m.grid {
			for x, t := range row {
				if m.seen != nil && !m.seen[y][x] {
					g.Dither(1+x*cell, 1+y*cell, cell, cell, pixel.Back, pixel.Edge, 12)
					continue
				}
				g.Rect(1+x*cell, 1+y*cell, cell, cell, tiles[t])
			}
		}
		for _, s := range m.marks {
			g.Rect(1+s.X*cell, 1+s.Y*cell, cell, cell, s.Slot)
		}
		// The player blinks at 2 Hz; reduced, it holds steady.
		if len(m.grid) > 0 && (g.Reduce() || g.Busy(4)%2 == 0) {
			g.Rect(1+m.player.X*cell, 1+m.player.Y*cell, cell, cell, pixel.Accent)
		}
	}, func() { read.Get() })
	return el
}
