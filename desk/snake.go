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

type SnakeOptions struct {
	// Cols and Rows are zeros for 16 by 12.
	Cols, Rows int
	// Seed places the food; zero takes the clock.
	Seed uint64
	// OnStart hears it start; OnScore food eaten; OnOver a crash.
	OnStart         func()
	OnScore, OnOver func(score int)
}

// pit is a game: body head first, heading, food, score.
type pit struct {
	body          [][2]int
	dir, next     [2]int
	food          [2]int
	score, last   int
	playing, dead bool
	rng           *rand.Rand
}

const scell = 8

// Snake: arrows steer, food grows it; crashes are GAME OVER.
func Snake(text string, o SnakeOptions) ui.Element {
	k := pixel.K()
	cols, rows := pixel.Or("Snake Cols", o.Cols, 16), pixel.Or("Snake Rows", o.Rows, 12)
	if cols < 6 || rows < 4 {
		panic(fmt.Sprintf("desk: Snake %d×%d is too small", cols, rows))
	}
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text))
	c := ui.Current()
	var s pit
	ver := ui.NewSignal(0)
	bump := func() { ver.Set(ver.Peek() + 1) }
	reset := func() { s.reset(cols, rows, o.Seed, uint64(c.Now().UnixNano())) }
	reset()
	start := func() {
		if s.playing {
			return
		}
		s.playing = true
		slog.Debug("8bit: snake start", "label", text)
		if o.OnStart != nil {
			o.OnStart()
		}
	}
	// Enter, Space or a click starts it, or CONTINUEs.
	again := func() {
		if s.dead {
			reset()
		}
		start()
		bump()
	}
	el.OnClick(again)
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		var d [2]int
		switch ev.Key {
		case ui.KeyUp:
			d = [2]int{0, -1}
		case ui.KeyDown:
			d = [2]int{0, 1}
		case ui.KeyLeft:
			d = [2]int{-1, 0}
		case ui.KeyRight:
			d = [2]int{1, 0}
		case ui.KeyEnter, ui.KeySpace:
			again()
			return true
		default:
			return false
		}
		// A turn back onto its own neck is ignored.
		if d != [2]int{-s.dir[0], -s.dir[1]} && !s.dead {
			s.next = d
			start()
			bump()
		}
		return true
	})
	// It runs 8 steps a second, only while focused.
	running := func() bool {
		ver.Get()
		return el.Focused() && s.playing && !s.dead
	}
	now := frames(8, running)
	ui.Watch(func() int {
		if !running() {
			return -1
		}
		// now is stale as a stopped clock starts anew.
		now.Get()
		return int(c.Now().UnixNano() / int64(time.Second/8))
	}, func(tick, _ int) {
		if tick < 0 {
			s.last = -1
			return
		}
		score, crashed := s.score, false
		if s.last >= 0 {
			for range min(tick-s.last, 3) {
				if crashed = s.step(cols, rows); crashed {
					break
				}
			}
		}
		s.last = tick
		bump()
		if s.score != score && o.OnScore != nil {
			o.OnScore(s.score)
		}
		if crashed {
			slog.Debug("8bit: snake over", "label", text, "score", s.score)
			if o.OnOver != nil {
				o.OnOver(s.score)
			}
		}
	})
	word := func() string {
		switch {
		case s.dead:
			return k.Msg("game_over")
		case !s.playing:
			return k.Msg("press_start")
		case !el.Focused():
			return k.Msg("paused")
		}
		return ""
	}
	score := func() string { return fmt.Sprintf("%s %d", k.Msg("score"), s.score) }
	el.Description(ui.NewMemo(func() string {
		ver.Get()
		return score() + ", " + word()
	}))
	w, h := cols*scell+4, rows*scell+4
	el.Style(style.Width(k.D(w)), style.Height(k.D(h+pixel.LineHeight)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		body, food, dead, score, word := s.body, s.food, s.dead, score(), word()
		g.Text(0, 0, pixel.Wrap(score, w, 1)[0], pixel.Ink, 1)
		g.Frame(0, pixel.LineHeight, w, h, pixel.Sunken, pixel.Well)
		at := func(c [2]int) (int, int) { return 2 + c[0]*scell, pixel.LineHeight + 2 + c[1]*scell }
		fx, fy := at(food)
		g.Rect(fx+2, fy+2, scell-4, scell-4, pixel.Bad)
		g.Dot(fx+4, fy+1, pixel.Good)
		for i, b := range body {
			x, y := at(b)
			ink := pixel.Good
			if dead {
				ink = pixel.Faint
			}
			g.Rect(x+1, y+1, scell-2, scell-2, ink)
			if i == 0 {
				g.Rect(x+2, y+2, 2, 2, pixel.Ink)
				g.Rect(x+5, y+2, 2, 2, pixel.Ink)
			}
		}
		// The word sits on top, clear of the snake.
		if word != "" {
			word := pixel.Wrap(word, w-8, 1)[0]
			ww := pixel.Measure(word)
			g.Rect((w-ww)/2-3, pixel.LineHeight+3, ww+6, pixel.LineHeight+2, pixel.Face)
			g.Text((w-ww)/2, pixel.LineHeight+4, word, pixel.Ink, 1)
		}
		g.Finish(g.State(el))
	}, func() {
		ver.Get()
		el.Focused()
	})
	return el
}

// reset lays a three-long snake mid-left, heading right.
func (s *pit) reset(cols, rows int, seed, clock uint64) {
	if seed == 0 {
		seed = clock
	}
	y := rows / 2
	*s = pit{body: [][2]int{{3, y}, {2, y}, {1, y}}, dir: [2]int{1, 0}, next: [2]int{1, 0}, last: -1,
		rng: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))}
	s.feed(cols, rows)
}

// feed drops food on a free cell.
func (s *pit) feed(cols, rows int) {
	var free [][2]int
	for y := range rows {
		for x := range cols {
			if !slices.Contains(s.body, [2]int{x, y}) {
				free = append(free, [2]int{x, y})
			}
		}
	}
	if len(free) > 0 {
		s.food = free[s.rng.IntN(len(free))]
	}
}

// step moves the head on; it reports a crash.
func (s *pit) step(cols, rows int) bool {
	s.dir = s.next
	head := [2]int{s.body[0][0] + s.dir[0], s.body[0][1] + s.dir[1]}
	grow := head == s.food
	rest := s.body
	if !grow {
		rest = s.body[:len(s.body)-1]
	}
	if head[0] < 0 || head[0] >= cols || head[1] < 0 || head[1] >= rows || slices.Contains(rest, head) {
		s.dead = true
		return true
	}
	s.body = append([][2]int{head}, rest...)
	if grow {
		s.score++
		s.feed(cols, rows)
	}
	return false
}
