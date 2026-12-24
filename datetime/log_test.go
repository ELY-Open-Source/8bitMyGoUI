package datetime_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
)

func TestPopupsAndPagesAreLogged(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	date, month, year := ui.NewSignal(raid), ui.NewSignal(raid), ui.NewSignal(2026)
	tt := view(t, 600, 500, start, false, func() {
		ui.Row().Style(style.Gap(8)).Children(func() {
			datetime.DateInput("Due", date)
			datetime.MonthPicker("Month", month)
			datetime.YearPicker("Year", year)
		})
	})
	click(t, tt, "Due")
	tt.Key(0, ui.KeyEscape)
	for _, l := range []string{"Month", "Year"} {
		r := find(t, tt, l)
		tt.ClickAt(pt(r.X+16, r.Y-20))
	}
	out := buf.String()
	for _, want := range []string{"date input popup", "month picker turned", "year picker turned"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in the logs:\n%s", want, out)
		}
	}
}

func TestInertTimerKeepsItsSetting(t *testing.T) {
	set := ui.NewSignal(time.Minute)
	tt := view(t, 400, 200, start, true, func() { datetime.Timer("Egg", set, datetime.TimerOptions{}) })
	r := find(t, tt, "MIN")
	tt.Press(pt(r.X+r.W+12, r.Y+8), 0)
	tt.Release(pt(r.X+r.W+12, r.Y+8))
	if set.Peek() != time.Minute {
		t.Fatalf("an inert timer was set to %v", set.Peek())
	}
}
