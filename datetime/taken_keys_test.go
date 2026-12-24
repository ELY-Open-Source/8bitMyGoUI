package datetime_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestKeysDoNotClickWhereThePointerRests(t *testing.T) {
	day := time.Date(2026, 10, 12, 9, 30, 0, 0, time.UTC)
	ran := 0
	for name, tc := range map[string]struct {
		// build shows the control and tells what a click changed.
		build func() func() string
		// fx is where, across the control, the pointer rests.
		fx    float32
		after ui.Key
	}{
		"WeekStrip": {func() func() string {
			d := ui.NewSignal(day)
			datetime.WeekStrip("Week", d)
			return func() string {
				if !d.Peek().Equal(day) {
					return d.Peek().Format("Jan 2")
				}
				return ""
			}
		}, 0.95, 0},
		"SeasonWheel": {func() func() string {
			s := ui.NewSignal(pixel.Spring)
			datetime.SeasonWheel("Week", s)
			return func() string {
				if s.Peek() != pixel.Spring {
					return "turned"
				}
				return ""
			}
		}, 0.9, 0},
		"TimeInput": {func() func() string {
			tm := ui.NewSignal(day)
			datetime.TimeInput("Week", tm)
			// Up after the keys must step the hours.
			return func() string {
				if tm.Peek().Minute() != day.Minute() {
					return tm.Peek().Format("15:04")
				}
				return ""
			}
		}, 0.9, ui.KeyUp},
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			var got func() string
			tt := view(t, 400, 300, start, false, func() { got = tc.build() })
			r := find(t, tt, "Week")
			tt.MoveTo(pt(r.X+r.W*tc.fx, r.Y+r.H/2))
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			tt.Key(0, ui.KeyEnter)
			if tc.after != 0 {
				tt.Key(0, tc.after)
			}
			if v := got(); v != "" {
				t.Errorf("Space and Enter clicked where the pointer rests: %s", v)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}
