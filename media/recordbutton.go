package media

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var (
	recDot = pixel.MustSprite(`
		..rrr..
		.rrrrr.
		rrrrrrr
		rrrrrrr
		rrrrrrr
		.rrrrr.
		..rrr..
	`)
	recOff = pixel.MustSprite(`
		..sss..
		.s...s.
		s.....s
		s.....s
		s.....s
		.s...s.
		..sss..
	`)
)

// RecordButton toggles rec; the dot blinks, time runs.
func RecordButton(text string, rec *ui.Signal[bool]) ui.Element {
	need("RecordButton", text, "rec", rec)
	k, c := pixel.K(), ui.Current()
	// since is when recording began; took is the last take.
	since, took := ui.NewSignal(time.Time{}), ui.NewSignal(time.Duration(0))
	const quarter = time.Second / 4
	// The next blink or second, whichever comes first.
	now := pixel.At(func(now time.Time) time.Time {
		from := since.Get()
		if from.IsZero() {
			return time.Time{}
		}
		second := from.Add(max(0, now.Sub(from)).Truncate(time.Second) + time.Second)
		blink := time.Unix(0, (now.UnixNano()/int64(quarter)+1)*int64(quarter))
		if !k.Reduce().Get() && blink.Before(second) {
			return blink
		}
		return second
	})
	ui.Watch(rec.Get, func(on, _ bool) {
		switch from := since.Peek(); {
		case on && from.IsZero():
			since.Set(c.Now())
			took.Set(0)
		case !on && !from.IsZero():
			took.Set(max(0, c.Now().Sub(from)))
			since.Set(time.Time{})
		}
	})
	// A clock stepping back rebases the take.
	ui.Watch(now.Get, func(t, _ time.Time) {
		if from := since.Peek(); !from.IsZero() && t.Before(from) {
			since.Set(t)
		}
	})
	length := ui.NewMemo(func() string {
		if from := since.Get(); !from.IsZero() {
			return mmss(max(0, now.Get().Sub(from)))
		}
		return mmss(took.Get())
	})
	dot := func() *pixel.Sprite {
		if rec.Get() && !k.Reduce().Get() && now.Get().UnixNano()/int64(quarter)%4 >= 2 {
			return recOff
		}
		return recDot
	}
	row := ui.Row()
	return row.Children(func() {
		el := input.Toggle(func() string { return k.Msg("rec") + " " + length.Get() }, rec, input.ToggleOptions{Icon: dot})
		el.Label(func() string { return text + ", " + length.Get() })
		el.OnChange(func() {
			slog.Debug("8bit: record button", "label", text, "rec", rec.Peek(), "time", length.Peek())
			row.SetChanged()
		})
	})
}
