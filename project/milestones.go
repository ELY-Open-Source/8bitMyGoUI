package project

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Milestone is a stop on the way, by date.
type Milestone struct {
	ID    string
	Title string
	Date  time.Time
	Done  bool
}

type MilestonesOptions struct {
	// Width is in dots; zero means 260.
	Width int
}

var (
	// A flag in two frames, to wave.
	flag = pixel.MustSprite(`
		.ee.........
		.e####......
		.e######....
		.e########..
		.e######....
		.e####......
		.e..........
		.e..........
		.e..........
		.e..........
		.e..........
		eee.........

		.ee.........
		.e##........
		.e#####.....
		.e#######...
		.e#######...
		.e#####.....
		.e##........
		.e..........
		.e..........
		.e..........
		.e..........
		eee.........`)
	hero = pixel.MustSprite(`
		..yyyy..
		.yyyyyy.
		.ylkllk.
		..llll..
		.aaaaaa.
		laaaaaal
		.aaaaaa.
		.ee..ee.
		.ee..ee.
		.kk..kk.`)
)

type road struct {
	list      []Milestone
	next, gap int
	said      string
}

// Milestones plants flags on a path; a hero marks today.
func Milestones[V ui.ListValue[Milestone]](text string, ms V, o MilestonesOptions) ui.Element {
	need("Milestones", text, "milestones", ms)
	k, read := pixel.K(), reader[Milestone](ms)
	if fixedEmpty[Milestone](ms) {
		panic("project: Milestones has none")
	}
	w := pixel.Or("Milestones Width", o.Width, 260)
	// x places a date on the path; one sits mid-way.
	x := func(list []Milestone, t time.Time) int {
		first, span := list[0].Date, list[len(list)-1].Date.Sub(list[0].Date)
		if span == 0 {
			return w / 2
		}
		f := max(0, min(1, float64(t.Sub(first))/float64(span)))
		return 8 + int(f*float64(w-16))
	}
	view := ui.NewMemoFunc(func() road {
		list, seen := read(), map[string]bool{}
		for i, m := range list {
			if m.Title == "" || m.Date.IsZero() || i > 0 && m.Date.Before(list[i-1].Date) {
				panic(fmt.Sprintf("project: Milestones %q is untitled, undated or out of order", m.Title))
			}
			unique("Milestones", text, seen, m.ID)
		}
		r := road{list: list, next: len(list), gap: w}
		said := make([]string, len(list))
		for i, m := range list {
			state := ""
			switch {
			case m.Done:
				state = ", " + k.Msg("done")
			case r.next == len(list):
				r.next, state = i, ", "+k.Msg("next")
			}
			said[i] = m.Title + " " + m.Date.Format("01-02") + state
			if i > 0 {
				r.gap = min(r.gap, x(list, m.Date)-x(list, list[i-1].Date))
			}
		}
		r.said = strings.Join(said, "; ")
		return r
	}, nil)
	view.Peek()
	el := ui.Box().Style(s.Width(k.D(w)), s.Height(k.D(58))).Role(ui.RoleImage).Label(text).
		Description(func() string { return view.Get().said })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		r := view.Peek()
		for px := 2; px < w-2; px += 2 {
			g.Dot(px, 16, pixel.Shade)
		}
		wave := g.Step(4) % 2
		if len(r.list) == 0 {
			return
		}
		// Titles alternate rows, so each gets two gaps.
		room := max(24, min(w/2, 2*r.gap-4))
		for i, m := range r.list {
			fx, ink, frame := x(r.list, m.Date), pixel.Faint, 0
			switch {
			case m.Done:
				ink = pixel.Good
			case i == r.next:
				ink, frame = pixel.Accent, wave
			}
			g.Sprite(fx-1, 4, flag, frame, ink, 1)
			d := m.Date.Format("01-02")
			g.Micro(fx-pixel.MicroWidth(d)/2, 19, d, pixel.Faint, 1)
			t := pixel.Wrap(m.Title, room, 1)[0]
			g.Text(max(0, min(w-pixel.Measure(t), fx-pixel.Measure(t)/2)), 26+i%2*16, t, pixel.Ink, 1)
		}
		// The hero bobs where today falls, unless motion is reduced.
		g.Sprite(max(0, min(w-8, x(r.list, g.Now())-4)), 6-wave, hero, 0, pixel.Ink, 1)
	}, func() { view.Get() })
	return el
}
