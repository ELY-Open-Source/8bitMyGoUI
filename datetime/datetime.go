// Package datetime picks, shows and counts dates and times.
package datetime

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Event is a timed entry of a day.
type Event struct {
	ID     string
	Start  time.Time
	Length time.Duration
	Title  string
}

// monthName is m's short name in the frame's locale.
func monthName(k pixel.Kit, m time.Month) string {
	return strings.Fields(k.Msg("months"))[m-1]
}

// weekdays are the day names, Sunday first.
func weekdays(k pixel.Kit) []string { return strings.Fields(k.Msg("weekdays")) }

// clock prints d as MM:SS, or H:MM:SS past an hour.
func clock(d time.Duration) string {
	s := int(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

// sameDay reports whether a and b share a date.
func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// onDay moves t to d's date, keeping clock and place.
func onDay(t, d time.Time) time.Time {
	y, m, day := d.Date()
	h, mi, s := t.Clock()
	return time.Date(y, m, day, h, mi, s, t.Nanosecond(), t.Location())
}

// today is now, moving as the day turns.
func today() ui.Reader[time.Time] {
	return pixel.At(func(n time.Time) time.Time {
		return time.Date(n.Year(), n.Month(), n.Day()+1, 0, 0, 0, 0, n.Location())
	})
}

// every is now, moving each multiple of d while on.
func every(d time.Duration, on func() bool) ui.Reader[time.Time] {
	return pixel.At(func(now time.Time) time.Time {
		if on != nil && !on() {
			return now
		}
		return now.Truncate(d).Add(d)
	})
}

// elapsed is time since *t; a step back moves *t.
func elapsed(now time.Time, t *time.Time) time.Duration {
	if now.Before(*t) {
		*t = now
	}
	return now.Sub(*t)
}

// needs panics on a nil signal, func or list.
func needs(name, label, part string, v any) {
	if pixel.IsNil(v) {
		panic(fmt.Sprintf("datetime: %s %q requires non-nil %s", name, label, part))
	}
}

// listed reads any list of items.
func listed[T any, V ui.ListValue[T]](items V) func() []T {
	switch x := any(items).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	}
	return any(items).(interface{ Get() []T }).Get
}
