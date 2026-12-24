package datetime

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type AgendaOptions struct{}

// Agenda groups events by day, earliest first.
func Agenda[V ui.ListValue[Event]](events V, o AgendaOptions) ui.Element {
	needs("Agenda", "", "events", events)
	k, read := pixel.K(), listed[Event](events)
	// entry is an event, under a day's head if first.
	type entry struct {
		Event
		head string
	}
	entries := ui.NewMemoFunc(func() []entry {
		sorted := slices.Clone(read())
		slices.SortStableFunc(sorted, func(a, b Event) int { return a.Start.Compare(b.Start) })
		out := make([]entry, len(sorted))
		for i, e := range sorted {
			out[i].Event = e
			if i == 0 || !sameDay(e.Start, sorted[i-1].Start) {
				out[i].head = fmt.Sprintf("%s %d %s", weekdays(k)[e.Start.Weekday()], e.Start.Day(), monthName(k, e.Start.Month()))
			}
		}
		return out
	}, nil)
	return ui.Column().Style(style.Gap(k.D(2))).Role(ui.RoleList).Children(func() {
		pixel.For(entries, func(e entry) string { return e.ID }, func(e entry) {
			if e.head != "" {
				ui.Box().Style(style.Padding(k.D(4), 0, 0, 0)).Children(func() {
					pixel.Text(e.head, pixel.TextOptions{Slot: pixel.Faint})
				})
			}
			EventChip(e.Event, EventChipOptions{})
		})
	})
}
