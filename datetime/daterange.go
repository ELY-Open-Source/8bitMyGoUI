package datetime

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"
)

// DateRange picks a start, then an end; days between dither.
func DateRange(text string, start, end *ui.Signal[time.Time]) ui.Element {
	needs("DateRange", text, "start signal", start)
	needs("DateRange", text, "end signal", end)
	// cur is the keys' day; tail picks the end next.
	cur, tail := ui.NewSignal(start.Peek()), false
	noon := func(d time.Time) time.Time { return time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, time.UTC) }
	mark := func(d time.Time) look {
		s, e, day := start.Peek(), end.Peek(), noon(d)
		return look{chosen: sameDay(d, s) || sameDay(d, e), between: day.Compare(noon(s)) > 0 && day.Before(noon(e))}
	}
	reads := func() {
		start.Get()
		end.Get()
	}
	var root ui.Element
	root, _ = month(text, cur, mark, reads, func(_, picked bool) {
		if !picked {
			return
		}
		d, s, e := cur.Peek(), start.Peek(), end.Peek()
		from, to := s, e
		switch {
		case !tail:
			from, to = onDay(s, d), onDay(e, d)
		case d.Before(s):
			from, to = onDay(s, d), onDay(e, s)
		default:
			to = onDay(e, d)
		}
		// Ending the range is an edit even if nothing moved.
		edit := tail || !from.Equal(s) || !to.Equal(e)
		tail = !tail
		start.Set(from)
		end.Set(to)
		slog.Debug("8bit: date range", "label", text, "start", from.Format("2006-01-02"), "end", to.Format("2006-01-02"))
		if edit {
			root.SetChanged()
		}
	})
	return root
}
