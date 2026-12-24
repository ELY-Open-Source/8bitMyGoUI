// Package feedback tells the player what is going on.
package feedback

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// pingpong runs n back and forth over 0…span.
func pingpong(n, span int) int {
	if span <= 0 {
		return 0
	}
	n %= 2 * span
	if n > span {
		return 2*span - n
	}
	return n
}

// level is Good, then Warn past warn, Bad past bad.
func level(v, warn, bad float64) pixel.Slot {
	switch {
	case bad != 0 && v > bad:
		return pixel.Bad
	case warn != 0 && v > warn:
		return pixel.Warn
	}
	return pixel.Good
}

// fmtNum prints a number without trailing zeros.
func fmtNum(v float64) string { return strconv.FormatFloat(v, 'g', 4, 64) }

// who names a component, with any label it has.
func who(name, label string) string {
	if label == "" {
		return name
	}
	return fmt.Sprintf("%s %q", name, label)
}

// need panics for a nil required part.
func need(name, part string, v any) {
	if pixel.IsNil(v) {
		panic(fmt.Sprintf("feedback: %s requires non-nil %s", name, part))
	}
}

// within panics for a number past its domain.
func within(name, part string, v, most int) {
	if v > most {
		panic(fmt.Sprintf("feedback: %s invalid %s %d", name, part, v))
	}
}

// size is a box of w by h dots.
func size(k pixel.Kit, w, h int) style.Attr {
	return style.Of(style.Width(k.D(w)), style.Height(k.D(h)))
}

// stepAt counts fps steps from at; zero at reads done.
func stepAt(at, now time.Time, fps, done int) int {
	if at.IsZero() {
		return done
	}
	// A clock stepping back holds at zero.
	return int(min(max(0, now.Sub(at))/(time.Second/time.Duration(fps)), time.Duration(done)))
}

// run follows the steps from start, up to done.
func run(start func() time.Time, fps, done int) *ui.Memo[int] {
	now := pixel.At(func(now time.Time) time.Time {
		at := start()
		n := stepAt(at, now, fps, done)
		if n == done {
			return time.Time{}
		}
		return at.Add(time.Duration(n+1) * (time.Second / time.Duration(fps)))
	})
	return ui.NewMemo(func() int { return stepAt(start(), now.Get(), fps, done) })
}

// cued is when value last changed so that hit holds.
func cued(value func() int, hit func(now, was int) bool) *ui.Signal[time.Time] {
	c := ui.Current()
	at, first := ui.NewSignal(time.Time{}), true
	ui.Watch(value, func(now, was int) {
		if !first && hit(now, was) {
			at.Set(c.Now())
		}
		first = false
	})
	return at
}

func changed(now, was int) bool { return now != was }

func rose(now, was int) bool { return now > was }

// secondsLeft is what is left of n seconds from start.
func secondsLeft(n int, start, now time.Time) int {
	return max(0, n-max(0, int(now.Sub(start)/time.Second)))
}

// countdown follows the seconds left of n from now.
func countdown(n int) *ui.Memo[int] {
	start := ui.Current().Now()
	now := pixel.At(func(now time.Time) time.Time {
		if secondsLeft(n, start, now) == 0 {
			return time.Time{}
		}
		return start.Add((max(0, now.Sub(start))/time.Second + 1) * time.Second)
	})
	return ui.NewMemo(func() int { return secondsLeft(n, start, now.Get()) })
}
