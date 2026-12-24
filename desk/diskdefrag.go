package desk

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DiskDefragOptions struct {
	// Blocks on the disk; zero means 160.
	Blocks int
	// Seed scatters the files; zero takes the clock.
	Seed uint64
	// OnDone hears the last block fall in place.
	OnDone func()
}

// disk is the first layout, its swaps and moves made.
type disk struct {
	from []int
	plan [][2]int
	last int
	done bool
}

// files color the six files on the disk.
var files = []pixel.Slot{pixel.Info, pixel.Good, pixel.Magic, pixel.Accent, pixel.Warn, pixel.Bad}

const dblock, dcols = 6, 32

// DiskDefrag moves scattered blocks into order while running.
func DiskDefrag[V ui.BoolValue](text string, running V, o DiskDefragOptions) ui.Element {
	k := pixel.K()
	n := pixel.Or("DiskDefrag Blocks", o.Blocks, 160)
	need(!pixel.IsNil(running), "DiskDefrag", text, "non-nil running")
	on := pixel.Bool(running)
	seed := o.Seed
	if seed == 0 {
		seed = uint64(ui.Current().Now().UnixNano())
	}
	from := scatter(n, seed)
	d := disk{from: from, plan: swaps(from), last: -1}
	moves := ui.NewSignal(0)
	c := ui.Current()
	// A loader keeps time: it runs on under Reduce Motion.
	busy := func() bool { return on.Get() && moves.Get() < len(d.plan) }
	now := frames(15, busy)
	ui.Watch(func() int {
		if !busy() {
			return -1
		}
		// now is stale as a stopped clock starts anew.
		now.Get()
		return int(c.Now().UnixNano() / int64(time.Second/15))
	}, func(tick, _ int) {
		// A clock stepping back moves nothing; a long gap, four.
		if tick >= 0 && d.last >= 0 {
			moves.Set(min(len(d.plan), moves.Peek()+max(0, min(tick-d.last, 4))))
		}
		d.last = tick
	})
	ui.Watch(func() bool { return moves.Get() == len(d.plan) }, func(done, _ bool) {
		if !done || d.done {
			return
		}
		d.done = true
		slog.Debug("8bit: defrag done", "label", text, "moves", moves.Peek())
		if o.OnDone != nil {
			o.OnDone()
		}
	})
	status := ui.NewMemo(func() string {
		pct := 100
		if len(d.plan) > 0 {
			pct = 100 * moves.Get() / len(d.plan)
		}
		return fmt.Sprintf(k.Msg("percent_done"), pct)
	})
	want := slices.Clone(d.from)
	slices.SortFunc(want, func(a, b int) int { return order(a) - order(b) })
	rows := (n + dcols - 1) / dcols
	w, h := dcols*dblock+4, rows*dblock+4
	e := ui.Box().Role(ui.RoleProgress).Label(text).Description(status).Style(style.Width(k.D(w)), style.Height(k.D(h+pixel.LineHeight+2)))
	pixel.Paint(k, e, func(g pixel.Canvas) {
		at := moves.Peek()
		cells := slices.Clone(d.from)
		for _, s := range d.plan[:at] {
			cells[s[0]], cells[s[1]] = cells[s[1]], cells[s[0]]
		}
		read, write := -1, -1
		if on.Peek() && at > 0 && at < len(d.plan) {
			read, write = d.plan[at-1][0], d.plan[at-1][1]
		}
		g.Frame(0, 0, w, h, pixel.Sunken, pixel.Well)
		for i, f := range cells {
			x, y := 2+i%dcols*dblock, 2+i/dcols*dblock
			switch {
			case i == read:
				g.Rect(x, y, dblock-1, dblock-1, pixel.Lit)
			case i == write:
				g.Rect(x, y, dblock-1, dblock-1, pixel.Ink)
			case f < 0:
				g.Dot(x+2, y+2, pixel.Shade)
			default:
				g.Rect(x, y, dblock-1, dblock-1, files[f])
				// A block not yet in its place is still fragmented.
				if f != want[i] {
					g.Checker(x, y, dblock-1, dblock-1, pixel.Lit)
				}
			}
		}
		g.Text(0, h+2, status.Peek(), pixel.Ink, 1)
	}, func() {
		moves.Get()
		on.Get()
		status.Get()
	})
	return e
}

// order sorts files first, by number, and free blocks last.
func order(f int) int {
	if f < 0 {
		return len(files)
	}
	return f
}

// scatter puts six files on two thirds of n blocks.
func scatter(n int, seed uint64) []int {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	cells := make([]int, n)
	for i := range cells {
		cells[i] = -1
	}
	used := n * 2 / 3
	for j, at := range rng.Perm(n)[:used] {
		cells[at] = j * len(files) / max(1, used)
	}
	return cells
}

// swaps sorts the disk a block at a time.
func swaps(cells []int) [][2]int {
	cur, want := slices.Clone(cells), slices.Clone(cells)
	slices.SortFunc(want, func(a, b int) int { return order(a) - order(b) })
	var plan [][2]int
	for p := range cur {
		if cur[p] == want[p] {
			continue
		}
		for q := p + 1; q < len(cur); q++ {
			if cur[q] == want[p] {
				cur[p], cur[q] = cur[q], cur[p]
				plan = append(plan, [2]int{q, p})
				break
			}
		}
	}
	return plan
}
