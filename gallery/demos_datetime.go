package gallery

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var datetimeEntries = []Entry{
	{196, "Calendar", "日历", "datetime", "Arrows walk the days, Page Up and Down the months. Today wears a line.", demoCalendar},
	{197, "DateInput", "日期框", "datetime", "YYYY-MM-DD. Click it and a calendar drops down.", demoDateInput},
	{198, "TimeInput", "时间框", "datetime", "HH:MM. Type 0730, or nudge with Up and Down.", demoTimeInput},
	{199, "DateRange", "日期区间", "datetime", "Pick a start, then an end. The days between dither.", demoDateRange},
	{200, "MonthPicker", "月份选择", "datetime", "A year of months; ◀ ▶ turn the year.", demoMonthPicker},
	{201, "YearPicker", "年份选择", "datetime", "A decade at a glance; ◀ ▶ turn decades.", demoYearPicker},
	{202, "AnalogClock", "指针钟", "datetime", "Hands drawn dot by dot with Bresenham lines. It ticks.", demoAnalogClock},
	{203, "DigitalClock", "数字钟", "datetime", "Seven-segment HH:MM:SS. The colons blink, like a VCR.", demoDigitalClock},
	{204, "Countdown", "倒计时", "datetime", "Time left; it turns red for the last ten seconds.", demoCountdown},
	{205, "Stopwatch", "秒表", "datetime", "START, STOP, LAP, RESET. Speedrunners, warm up.", demoStopwatch},
}

func demoCalendar(log func(string)) {
	date := ui.NewSignal(ui.Current().Now())
	o := datetime.CalendarOptions{OnPick: func() { log("picked " + date.Peek().Format("2006-01-02")) }}
	datetime.Calendar("Date", date, o).OnChange(func() { log(date.Peek().Format("2006-01-02")) })
}

func demoDateInput(log func(string)) {
	due := ui.NewSignal(ui.Current().Now().AddDate(0, 0, 7))
	datetime.DateInput("Quest due", due).OnChange(func() { log("due " + due.Peek().Format("2006-01-02")) })
}

func demoTimeInput(log func(string)) {
	now := ui.Current().Now()
	wake := ui.NewSignal(time.Date(now.Year(), now.Month(), now.Day(), 7, 30, 0, 0, now.Location()))
	datetime.TimeInput("Wake up", wake).OnChange(func() { log("wake at " + wake.Peek().Format("15:04")) })
}

func demoDateRange(log func(string)) {
	now := ui.Current().Now()
	from, to := ui.NewSignal(now), ui.NewSignal(now.AddDate(0, 0, 4))
	datetime.DateRange("Vacation", from, to).OnChange(func() { log(from.Peek().Format("01-02") + " to " + to.Peek().Format("01-02")) })
}

func demoMonthPicker(log func(string)) {
	month := ui.NewSignal(ui.Current().Now())
	datetime.MonthPicker("Month", month).OnChange(func() { log(month.Peek().Format("2006-01")) })
}

func demoYearPicker(log func(string)) {
	year := ui.NewSignal(ui.Current().Now().Year())
	datetime.YearPicker("Year", year).OnChange(func() { log(fmt.Sprint(year.Peek())) })
}

func demoAnalogClock(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(8))).Children(func() {
		datetime.AnalogClock(datetime.AnalogClockOptions{Size: 64})
		datetime.AnalogClock(datetime.AnalogClockOptions{Size: 32})
	})
}

func demoDigitalClock(log func(string)) {
	datetime.DigitalClock(datetime.DigitalClockOptions{})
}

func demoCountdown(log func(string)) {
	k, c := pixel.K(), ui.Current()
	deadline := ui.NewSignal(c.Now().Add(30 * time.Second))
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		datetime.Countdown("Bomb", deadline.Get, datetime.CountdownOptions{OnDone: func() { log("boom") }})
		input.Button("DEFUSE", func() {
			deadline.Set(c.Now().Add(30 * time.Second))
			log("thirty more seconds")
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoStopwatch(log func(string)) {
	said := func(name string) func() { return func() { log(name) } }
	datetime.Stopwatch("Speedrun", datetime.StopwatchOptions{OnStart: said("start"), OnStop: said("stop"), OnLap: said("lap"), OnReset: said("reset")})
}
