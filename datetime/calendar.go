package datetime

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"
)

type CalendarOptions struct {
	// OnPick hears a click, Enter or Space on a day.
	OnPick func()
}

// Calendar moves date through a month grid; today is marked.
func Calendar(text string, date *ui.Signal[time.Time], o CalendarOptions) ui.Element {
	needs("Calendar", text, "date signal", date)
	var root ui.Element
	root, _ = month(text, date, func(d time.Time) look { return look{chosen: sameDay(d, date.Peek())} }, nil, func(changed, picked bool) {
		slog.Debug("8bit: calendar", "label", text, "date", date.Peek().Format("2006-01-02"), "picked", picked)
		if changed {
			root.SetChanged()
		}
		if picked && o.OnPick != nil {
			o.OnPick()
		}
	})
	return root
}
