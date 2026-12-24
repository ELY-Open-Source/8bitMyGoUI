package project

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Sprint is a stretch of work, counted in points.
type Sprint struct {
	Name        string
	Start, End  time.Time
	Done, Total int
}

type SprintPanelOptions struct {
	// Width is in dots; zero means 200.
	Width int
}

const day = 24 * time.Hour

// SprintPanel shows a sprint's points done and days left.
func SprintPanel(sprint func() Sprint, o SprintPanelOptions) ui.Element {
	need("SprintPanel", "", "sprint", sprint)
	k := pixel.K()
	read := ui.NewMemo(func() Sprint {
		s := sprint()
		if s.Name == "" || !s.Start.Before(s.End) || s.Total < 1 || s.Done < 0 || s.Done > s.Total {
			panic(fmt.Sprintf("project: SprintPanel %q from %v to %v, %d of %d", s.Name, s.Start, s.End, s.Done, s.Total))
		}
		return s
	})
	read.Peek()
	w := pixel.Or("SprintPanel Width", o.Width, 200)
	// Room for the percent; a zero bar would mean 120.
	bar := w - 4 - pixel.MicroWidth("100%")
	if bar < 8 {
		panic(fmt.Sprintf("project: SprintPanel Width %d leaves a %d-dot bar", w, bar))
	}
	// The count turns when a whole day runs out.
	now := pixel.At(func(now time.Time) time.Time {
		rest := read.Get().End.Sub(now)
		if rest <= 0 {
			return time.Time{}
		}
		return now.Add(rest - (rest-1)/day*day)
	})
	rest := func() time.Duration { return read.Get().End.Sub(now.Get()) }
	left := func() string {
		switch r := rest(); {
		case r <= 0:
			return k.Msg("over")
		case r <= day:
			return k.Msg("last_day")
		default:
			// Rounded up without adding, so far ends cannot overflow.
			return fmt.Sprintf(k.Msg("days_left"), 1+(r-1)/day)
		}
	}
	ink := func(*pixel.Palette) pixel.Slot {
		switch r := rest(); {
		case r <= 0:
			return pixel.Bad
		case r <= day:
			return pixel.Warn
		}
		return pixel.Faint
	}
	name := func() string { return read.Get().Name }
	// The panel hugs its column instead of the parent's width.
	return layout.Panel(layout.PanelOptions{Style: pixel.Raised}, func() {
		ui.Column().Style(s.Width(k.D(w)), s.Gap(k.D(3))).Role(ui.RoleGroup).Label(name).Children(func() {
			pixel.Text(name, pixel.TextOptions{Wrap: true, MaxLines: 1})
			pixel.Text(func() string {
				s := read.Get()
				return s.Start.Format("01-02") + " → " + s.End.Format("01-02")
			}, pixel.TextOptions{Slot: pixel.Faint})
			pixel.DynamicOn(name, func(n string) {
				feedback.Progress(n, func() float64 { return float64(read.Get().Done) / float64(read.Get().Total) }, feedback.ProgressOptions{Width: bar, Percent: true})
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4))).Children(func() {
				pixel.Text(func() string { return fmt.Sprintf(k.Msg("sprint_points"), read.Get().Done, read.Get().Total) }, pixel.TextOptions{}).Style(s.Grow(1))
				pixel.Text(left, pixel.TextOptions{Pick: ink})
			})
		})
	}).Style(s.AlignSelf(s.Start))
}
