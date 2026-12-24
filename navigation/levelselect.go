package navigation

import (
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var star5 = pixel.MustSprite(`
	..#..
	.###.
	#####
	.###.
	.#.#.
`)

type Stage struct {
	ID   string
	Name string
	// Locked stages cannot be entered.
	Locked bool
	// Cleared stages show Stars, 0 to 3.
	Cleared bool
	Stars   int
}

func stageID(s Stage) string { return s.ID }

type LevelSelectOptions struct {
	// Columns is the grid's width; zero means 5.
	Columns int
	// OnChoose hears Enter or a click on an open stage.
	OnChoose func(id string)
}

// LevelSelect is a grid of locked, open or starred stages.
func LevelSelect[V ui.ListValue[Stage]](text string, stages V, selected *ui.Signal[string], o LevelSelectOptions) ui.Element {
	needs("LevelSelect", text, selected != nil, "non-nil selected signal")
	k, all := pixel.K(), listed("LevelSelect", text, stages, stageID)
	if x, ok := any(stages).([]Stage); ok {
		needs("LevelSelect", text, len(x) > 0, "non-empty stages")
	}
	cols := pixel.Or("LevelSelect Columns", o.Columns, 5)
	at := func() int { return place(all.Get(), selected.Get(), stageID) }
	cur := ui.NewSignal(place(all.Peek(), selected.Peek(), stageID))
	ui.Watch(at, func(i, _ int) { cur.Set(i) })
	el := pixel.Pad(text, func() pixel.Cells { return pixel.Cells{Cols: cols, N: len(all.Get()), W: 30, H: 30} }, cur, func(i int) {
		s := all.Peek()[i]
		if s.Locked {
			return
		}
		slog.Debug("8bit: stage chosen", "label", text, "stage", s.Name)
		if o.OnChoose != nil {
			o.OnChoose(s.ID)
		}
	})
	// Added first, it sets selected before the caller's OnChange.
	el.OnChange(func() { selected.Set(all.Peek()[cur.Peek()].ID) })
	ui.Effect(func() {
		if i := at(); i >= 0 {
			el.Description(all.Get()[i].Name)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i, s := range all.Peek() {
			x, y := i%cols*30, i/cols*30
			fill := pixel.Face
			if s.Locked {
				fill = pixel.Shade
			}
			if i == cur.Peek() {
				g.Cursor(x, y, 30, 30)
			}
			g.Frame(x+2, y+2, 26, 26, pixel.Raised, fill)
			if s.Locked {
				g.Sprite(x+9, y+8, icon.Lock, 0, pixel.Faint, 1)
				continue
			}
			n := strconv.Itoa(i + 1)
			g.Micro(x+15-pixel.MicroWidth(n), y+5, n, pixel.Ink, 2)
			if s.Cleared {
				for j := range 3 {
					ink := pixel.Shade
					if j < s.Stars {
						ink = pixel.Warn
					}
					g.Sprite(x+5+j*7, y+20, star5, 0, ink, 1)
				}
			}
		}
		g.Finish(g.State(el))
	}, func() {
		all.Get()
		cur.Get()
	})
	return el
}
