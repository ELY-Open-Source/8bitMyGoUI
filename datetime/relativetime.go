package datetime

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type RelativeTimeOptions struct {
	// Slot inks the text; zero means Faint.
	Slot pixel.Slot
}

// minutes since t; ahead of it, rounded up and negative.
func minutes(d time.Duration) int {
	if d >= 0 {
		return int(d / time.Minute)
	}
	return -int((-d + time.Minute - 1) / time.Minute)
}

// RelativeTime says how long since or until t, each minute.
func RelativeTime(t time.Time, o RelativeTimeOptions) ui.Element {
	k := pixel.K()
	ink := o.Slot
	if ink == 0 {
		ink = pixel.Faint
	}
	now := pixel.At(func(now time.Time) time.Time {
		return t.Add(time.Duration(minutes(now.Sub(t))+1) * time.Minute)
	})
	return pixel.Text(func() string { return words(k, minutes(now.Get().Sub(t))) }, pixel.TextOptions{Slot: ink})
}

// words says m minutes: ago when positive, ahead when negative.
func words(k pixel.Kit, m int) string {
	n := max(m, -m)
	h, days := n/60, n/(24*60)
	pick := func(past, future string) string {
		if m > 0 {
			return past
		}
		return future
	}
	switch {
	case n == 0:
		return k.Msg("just_now")
	case h == 0:
		return fmt.Sprintf(k.Msg(pick("min_ago", "in_min")), n)
	case days == 0:
		return fmt.Sprintf(k.Msg(pick("hours_ago", "in_hours")), h)
	case days == 1:
		return k.Msg(pick("yesterday", "tomorrow"))
	}
	return fmt.Sprintf(k.Msg(pick("days_ago", "in_days")), days)
}
