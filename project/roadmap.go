package project

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Bar is work on a lane from Start to End.
type Bar struct {
	ID         string
	Title      string
	Start, End time.Time
	// Slot colors the bar's cap; zero picks one by order.
	Slot pixel.Slot
}

// Lane is a row of bars: a team or theme.
type Lane struct {
	ID   string
	Name string
	Bars []Bar
}

type RoadmapOptions struct {
	// Months shown; zero means 6.
	Months int
	// MonthWidth is in dots; zero means 44.
	MonthWidth int
}

var capSlots = []pixel.Slot{pixel.Info, pixel.Good, pixel.Warn, pixel.Magic, pixel.Bad}

const laneH = pixel.LineHeight + 8

type plan struct {
	lanes []Lane
	nameW int
	said  string
}

// Roadmap lays bars on lanes under months, from from's.
func Roadmap[V ui.ListValue[Lane]](text string, from time.Time, lanes V, o RoadmapOptions) ui.Element {
	need("Roadmap", text, "lanes", lanes)
	k, read := pixel.K(), reader[Lane](lanes)
	months, mw := pixel.Or("Roadmap Months", o.Months, 6), pixel.Or("Roadmap MonthWidth", o.MonthWidth, 44)
	if fixedEmpty[Lane](lanes) || months > 120 {
		panic(fmt.Sprintf("project: Roadmap of %d lanes over %d months", len(ui.Untrack(read)), months))
	}
	view := ui.NewMemoFunc(func() plan {
		p, seen := plan{lanes: read()}, map[string]bool{}
		said := make([]string, len(p.lanes))
		for i, l := range p.lanes {
			var bs []string
			bars := map[string]bool{}
			for _, b := range l.Bars {
				if b.Title == "" || !b.Start.Before(b.End) {
					panic(fmt.Sprintf("project: Roadmap bar %q runs %v to %v", b.Title, b.Start, b.End))
				}
				unique("Roadmap", text, bars, b.ID)
				bs = append(bs, b.Title+" "+b.Start.Format("01-02")+"–"+b.End.Format("01-02"))
			}
			if l.Name == "" {
				panic("project: Roadmap has a lane with no name")
			}
			unique("Roadmap", text, seen, l.ID)
			p.nameW, said[i] = max(p.nameW, pixel.Measure(l.Name)), l.Name+": "+strings.Join(bs, ", ")
		}
		p.nameW += 8
		p.said = strings.Join(said, "; ")
		return p
	}, nil)
	view.Peek()
	start := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, from.Location())
	end := start.AddDate(0, months, 0)
	// x places a time in its month's column, within view.
	x := func(nameW int, t time.Time) int {
		if !start.Before(t) {
			return nameW
		}
		if !t.Before(end) {
			return nameW + months*mw
		}
		m := (t.Year()-start.Year())*12 + int(t.Month()-start.Month())
		from := start.AddDate(0, m, 0)
		f := float64(t.Sub(from)) / float64(from.AddDate(0, 1, 0).Sub(from))
		return nameW + m*mw + int(f*float64(mw))
	}
	top := pixel.LineHeight + 4
	el := ui.Box().Role(ui.RoleImage).Label(text).Description(func() string { return view.Get().said })
	el.Style(
		s.Width(func() float32 { return k.D(view.Get().nameW + months*mw) }),
		s.Height(func() float32 { return k.D(top + len(view.Get().lanes)*laneH) }),
	)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		p, now := view.Peek(), g.Now()
		nameW, h := p.nameW, top+len(p.lanes)*laneH
		for m := range months {
			mx := nameW + m*mw
			g.Text(mx+3, 0, month(k, start.AddDate(0, m, 0).Month()), pixel.Faint, 1)
			for y := top; y < h; y += 2 {
				g.Dot(mx, y, pixel.Shade)
			}
		}
		g.HLine(nameW, top-2, months*mw, pixel.Shade)
		for i, l := range p.lanes {
			y := top + i*laneH
			g.Text(0, y+4, l.Name, pixel.Ink, 1)
			for j, b := range l.Bars {
				// Bars outside the months shrink to nothing.
				x0, x1 := x(nameW, b.Start), x(nameW, b.End)
				if x1-x0 < 4 {
					continue
				}
				slot := b.Slot
				if slot == 0 {
					slot = capSlots[j%len(capSlots)]
				}
				g.Frame(x0, y+2, x1-x0, laneH-4, pixel.Raised, pixel.Face)
				g.Rect(x0+2, y+4, 3, laneH-8, slot)
				g.Clip(x0+7, y+2, x1-x0-9, laneH-4, func() { g.Text(x0+7, y+4, b.Title, pixel.Ink, 1) })
			}
		}
		// Today is a dashed Accent line, while in view.
		if !now.Before(start) && now.Before(end) {
			for tx, y := x(nameW, now), top-2; y < h; y += 3 {
				g.Rect(tx, y, 1, 2, pixel.Accent)
			}
		}
	}, func() { view.Get() })
	return el
}
