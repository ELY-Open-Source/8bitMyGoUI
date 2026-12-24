package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DayScheduleOptions struct {
	// From and To bound the hours; zeros mean 8–18.
	From, To int
}

// hourH is an hour row's height; gutter holds labels.
const hourH, gutter = pixel.LineHeight + 4, 24

// block is a placed event: its lane, top and height.
type block struct {
	Event
	lane, shared, y, h int
}

// blocks places events on the hours shown.
func blocks(events []Event, from, to int) []block {
	sorted := slices.Clone(events)
	slices.SortStableFunc(sorted, func(a, b Event) int { return a.Start.Compare(b.Start) })
	// Chains of overlapping events share the width in lanes.
	lanes, shared := make([]int, len(sorted)), make([]int, len(sorted))
	var ends []time.Time
	var last time.Time
	head := 0
	for i, e := range sorted {
		if i > 0 && e.Start.Compare(last) >= 0 {
			for j := head; j < i; j++ {
				shared[j] = len(ends)
			}
			head, ends = i, nil
		}
		lane := slices.IndexFunc(ends, func(end time.Time) bool { return end.Compare(e.Start) <= 0 })
		if lane < 0 {
			lane, ends = len(ends), append(ends, time.Time{})
		}
		lanes[i], ends[lane] = lane, e.Start.Add(e.Length)
		if end := ends[lane]; end.Compare(last) > 0 || i == head {
			last = end
		}
	}
	for j := head; j < len(sorted); j++ {
		shared[j] = len(ends)
	}
	var out []block
	for i, e := range sorted {
		// Minutes from the top row, cut to the hours shown.
		top := e.Start.Hour()*60 + e.Start.Minute() - from*60
		end := min(top+int(e.Length/time.Minute), (to-from)*60)
		if top = max(0, top); end <= top {
			continue
		}
		h := max(3, (end-top)*hourH/60)
		out = append(out, block{Event: e, lane: lanes[i], shared: shared[i], y: min(top*hourH/60, (to-from)*hourH-h), h: h})
	}
	return out
}

// DaySchedule places events on hour rows by start and length.
func DaySchedule[V ui.ListValue[Event]](events V, o DayScheduleOptions) ui.Element {
	needs("DaySchedule", "", "events", events)
	k, read := pixel.K(), listed[Event](events)
	from, to := o.From, o.To
	if from == 0 && to == 0 {
		from, to = 8, 18
	}
	if from < 0 || to > 24 || from >= to {
		panic(fmt.Sprintf("datetime: DaySchedule hours %d to %d", from, to))
	}
	placed := ui.NewMemoFunc(func() []block { return blocks(read(), from, to) }, nil)
	box := ui.Box().Role(ui.RoleList).Style(style.Width(style.Fill), style.Height(k.D((to-from)*hourH)))
	size := box.Size()
	pixel.Paint(k, box, func(g pixel.Canvas) {
		for h := from; h < to; h++ {
			y := (h - from) * hourH
			g.Micro(0, y+1, fmt.Sprintf("%02d:00", h), pixel.Faint, 1)
			g.Checker(gutter, y, g.W-gutter, 1, pixel.Edge)
		}
	}, nil)
	return box.Children(func() {
		pixel.For(placed, func(b block) string { return b.ID }, func(b block) {
			lane := func() int { return max(4, (int(size.Get().Width/k.Dot())-gutter)/b.shared) }
			el := ui.Box().Role(ui.RoleListItem).Label(b.Start.Format("15:04")+" "+b.Title).Style(
				style.Position(style.Absolute),
				style.Left(func() float32 { return k.D(gutter + b.lane*lane()) }),
				style.Top(k.D(b.y)),
				style.Width(func() float32 { return k.D(lane() - 1) }),
				style.Height(k.D(b.h)),
			)
			pixel.Paint(k, el, func(g pixel.Canvas) {
				g.Frame(0, 0, g.W, g.H, pixel.Raised, pixel.AccentLit)
				g.Clip(1, 1, g.W-2, g.H-2, func() { g.Text(3, 0, b.Title, pixel.Ink, 1) })
			}, nil)
		})
	})
}
