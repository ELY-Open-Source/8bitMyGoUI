package desk

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type MinesweeperOptions struct {
	// Cols, Rows, Mines: zeros mean 9, 9 and 10.
	Cols, Rows, Mines int
	// Seed lays the mines; zero takes the clock.
	Seed uint64
	// OnEnd hears the game won or lost.
	OnEnd func(won bool)
	// OnFlag hears a flag set or lifted; OnRestart the face.
	OnFlag, OnRestart func()
}

// field is a game: mines, opened and flagged cells, clock.
type field struct {
	mine, open, flag []bool
	laid, over, won  bool
	boom             int
	start, end       time.Time
}

const mcell = 16

// Minesweeper: Enter or click opens; F or right click flags.
func Minesweeper(label string, o MinesweeperOptions) ui.Element {
	k := pixel.K()
	cols, rows, n := pixel.Or("Minesweeper Cols", o.Cols, 9), pixel.Or("Minesweeper Rows", o.Rows, 9), pixel.Or("Minesweeper Mines", o.Mines, 10)
	if n >= cols*rows {
		panic(fmt.Sprintf("desk: Minesweeper %d mines in %d cells", n, cols*rows))
	}
	col := ui.Column().Style(style.Gap(k.D(4)), style.Align(style.Center)).Role(ui.RoleGroup).Label(label)
	f := newField(cols * rows)
	cur, ver := ui.NewSignal(0), ui.NewSignal(0)
	bump := func() { ver.Set(ver.Peek() + 1) }
	flag := func(i int) {
		if f.over || !f.toggle(i) {
			return
		}
		bump()
		slog.Debug("8bit: minesweeper flag", "label", label, "cell", i, "on", f.flag[i])
		if o.OnFlag != nil {
			o.OnFlag()
		}
	}
	pick := func(i int) {
		if f.over || f.flag[i] {
			return
		}
		c := ui.Current()
		if !f.laid {
			f.lay(cols, rows, n, i, o.Seed, c.Now())
		}
		f.reveal(cols, rows, i, c.Now())
		bump()
		if f.over {
			slog.Debug("8bit: minesweeper over", "label", label, "won", f.won)
			if o.OnEnd != nil {
				o.OnEnd(f.won)
			}
		}
	}
	now := pixel.At(func(t time.Time) time.Time {
		ver.Get()
		if !f.laid || f.over {
			return t
		}
		return f.start.Add(time.Duration(f.seconds(t)+1) * time.Second)
	})
	left := ui.NewMemo(func() string {
		ver.Get()
		flags := 0
		for _, on := range f.flag {
			if on {
				flags++
			}
		}
		return fmt.Sprintf("%03d", max(-99, n-flags))
	})
	clock := ui.NewMemo(func() string {
		ver.Get()
		return fmt.Sprintf("%03d", min(999, f.seconds(now.Get())))
	})
	face := func() *pixel.Sprite {
		ver.Get()
		switch {
		case f.over && f.won:
			return cool
		case f.over:
			return dead
		}
		return smile
	}
	return col.Children(func() {
		ui.Row().Style(style.Gap(k.D(12)), style.Align(style.Center)).Children(func() {
			text.SevenSegment(left, text.SevenSegmentOptions{})
			input.IconButton(face, k.Msg("new_game"), func() {
				f = newField(cols * rows)
				bump()
				slog.Debug("8bit: minesweeper reset", "label", label)
				if o.OnRestart != nil {
					o.OnRestart()
				}
			}, input.IconButtonOptions{})
			text.SevenSegment(clock, text.SevenSegmentOptions{})
		})
		el := pixel.Pad(k.Msg("minefield"), pixel.Fixed(pixel.Cells{Cols: cols, N: cols * rows, W: mcell, H: mcell}), cur, pick)
		el.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || ev.Key != ui.KeyF {
				return false
			}
			flag(cur.Peek())
			return true
		})
		el.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind != ui.PointerPress || ev.Button != 1 || ev.X < 0 || ev.Y < 0 {
				return
			}
			if cx, cy := int(ev.X/k.D(mcell)), int(ev.Y/k.D(mcell)); cx < cols && cy < rows {
				cur.Set(cy*cols + cx)
				flag(cur.Peek())
			}
		})
		el.Description(ui.NewMemo(func() string {
			ver.Get()
			return f.say(k, cols, cur.Get())
		}))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			st := g.State(el)
			for i := range f.mine {
				f.drawCell(g, cols, rows, i%cols*mcell, i/cols*mcell, i)
			}
			if st.Focus {
				x, y := cur.Peek()%cols*mcell, cur.Peek()/cols*mcell
				g.Rect(x, y, mcell, 1, pixel.Accent)
				g.Rect(x, y+mcell-1, mcell, 1, pixel.Accent)
				g.Rect(x, y, 1, mcell, pixel.Accent)
				g.Rect(x+mcell-1, y, 1, mcell, pixel.Accent)
			}
			g.Finish(st)
		}, func() {
			cur.Get()
			ver.Get()
		})
		pixel.Show(func() bool { ver.Get(); return f.over && f.won }, func() {
			pixel.Text(k.Msg("stage_clear"), pixel.TextOptions{Slot: pixel.Good})
		})
		pixel.Show(func() bool { ver.Get(); return f.over && !f.won }, func() {
			// GAME OVER, and the face is the CONTINUE.
			pixel.Text(k.Msg("game_over"), pixel.TextOptions{Slot: pixel.Bad})
		})
	})
}

func newField(cells int) field {
	return field{mine: make([]bool, cells), open: make([]bool, cells), flag: make([]bool, cells), boom: -1}
}

// seconds since the first click, frozen at the end.
func (f *field) seconds(now time.Time) int {
	switch {
	case !f.laid:
		return 0
	case f.over:
		now = f.end
	}
	// A clock stepping back holds the count at zero.
	return max(0, int(now.Sub(f.start)/time.Second))
}

// toggle flags or unflags a shut cell, reporting a change.
func (f *field) toggle(i int) bool {
	if f.open[i] {
		return false
	}
	f.flag[i] = !f.flag[i]
	return true
}

// lay hides mines, none at the first click or beside.
func (f *field) lay(cols, rows, n, first int, seed uint64, now time.Time) {
	if seed == 0 {
		seed = uint64(now.UnixNano())
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	var spots []int
	for i := range f.mine {
		if abs(i%cols-first%cols) > 1 || abs(i/cols-first/cols) > 1 {
			spots = append(spots, i)
		}
	}
	// Too few spots left? Then only the click is safe.
	if len(spots) < n {
		spots = spots[:0]
		for i := range f.mine {
			if i != first {
				spots = append(spots, i)
			}
		}
	}
	rng.Shuffle(len(spots), func(a, b int) { spots[a], spots[b] = spots[b], spots[a] })
	for _, i := range spots[:n] {
		f.mine[i] = true
	}
	f.laid, f.start = true, now
}

// near counts the mines around a cell.
func (f *field) near(cols, rows, i int) int {
	safe := func(j int) bool { return !f.mine[j] }
	return len(slices.DeleteFunc(around(cols, rows, i), safe))
}

// around lists a cell's neighbors on the board.
func around(cols, rows, i int) []int {
	var out []int
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			x, y := i%cols+dx, i/cols+dy
			if (dx != 0 || dy != 0) && x >= 0 && x < cols && y >= 0 && y < rows {
				out = append(out, y*cols+x)
			}
		}
	}
	return out
}

// reveal opens a cell; empties spread, a mine ends it.
func (f *field) reveal(cols, rows, i int, now time.Time) {
	if f.mine[i] {
		f.over, f.boom, f.end = true, i, now
		return
	}
	todo := []int{i}
	for len(todo) > 0 {
		j := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if f.open[j] || f.flag[j] {
			continue
		}
		f.open[j] = true
		if f.near(cols, rows, j) == 0 {
			todo = append(todo, around(cols, rows, j)...)
		}
	}
	for j := range f.mine {
		if !f.mine[j] && !f.open[j] {
			return
		}
	}
	f.over, f.won, f.end = true, true, now
	copy(f.flag, f.mine)
}

// say reads a cell out: where, and what shows.
func (f *field) say(k pixel.Kit, cols, i int) string {
	at := fmt.Sprintf("%d,%d ", i%cols+1, i/cols+1)
	switch {
	case f.open[i]:
		return at + fmt.Sprint(f.near(cols, len(f.mine)/cols, i))
	case f.flag[i]:
		return at + k.Msg("flag")
	case f.over && f.mine[i]:
		return at + k.Msg("mine")
	}
	return at + k.Msg("unknown")
}

// numbers ink the mine counts, one to eight.
var numbers = [...]pixel.Slot{pixel.Info, pixel.Good, pixel.Bad, pixel.Magic, pixel.Warn, pixel.Accent, pixel.Ink, pixel.Faint}

// drawCell draws a cell: raised, flagged, counted or mined.
func (f *field) drawCell(g pixel.Canvas, cols, rows, x, y, i int) {
	switch {
	case f.open[i]:
		g.Rect(x, y, mcell, mcell, pixel.Well)
		g.Rect(x, y, mcell, 1, pixel.Shade)
		g.Rect(x, y, 1, mcell, pixel.Shade)
		if n := f.near(cols, rows, i); n > 0 {
			g.Micro(x+7, y+6, fmt.Sprint(n), numbers[n-1], 1)
		}
	case f.over && f.mine[i] && !f.flag[i]:
		back := pixel.Well
		if i == f.boom {
			back = pixel.Bad
		}
		g.Rect(x, y, mcell, mcell, back)
		g.Sprite(x+2, y+2, icon.Bomb, 0, pixel.Warn, 1)
	default:
		g.Frame(x, y, mcell, mcell, pixel.Raised, pixel.Face)
		if f.flag[i] {
			g.Sprite(x+2, y+2, icon.Flag, 0, pixel.Bad, 1)
		}
	}
}

var (
	smile = pixel.MustSprite(`
		...eeeeee...
		..eyyyyyye..
		.eyyyyyyyye.
		eyyykyykyyye
		eyyykyykyyye
		eyyyyyyyyyye
		eykyyyyyykye
		eyykyyyykyye
		eyyykkkkyyye
		.eyyyyyyyye.
		..eyyyyyye..
		...eeeeee...`)
	dead = pixel.MustSprite(`
		...eeeeee...
		..eyyyyyye..
		.eyyyyyyyye.
		eykykyykykye
		eyykyyyykyye
		eykykyykykye
		eyyyyyyyyyye
		eyyykkkkyyye
		eyykyyyykyye
		.eyyyyyyyye.
		..eyyyyyye..
		...eeeeee...`)
	cool = pixel.MustSprite(`
		...eeeeee...
		..eyyyyyye..
		.eyyyyyyyye.
		ekkkkkkkkkke
		eykkkyykkkye
		eyykyyyykyye
		eyyyyyyyyyye
		eykyyyyyykye
		eyykkkkkkyye
		.eyyyyyyyye.
		..eyyyyyye..
		...eeeeee...`)
)
