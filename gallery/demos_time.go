package gallery

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var timeEntries = []Entry{
	{206, "Timer", "定时器", "datetime", "Set minutes and seconds, START, PAUSE. Zero flashes.", demoTimer},
	{207, "SunDial", "日晷", "datetime", "Drag across the sky: the sun by day, the moon by night.", demoSunDial},
	{208, "SeasonWheel", "四季轮", "datetime", "Four seasons on a wheel. Click one, or turn it with the arrows.", demoSeasonWheel},
	{209, "WeekStrip", "周条", "datetime", "Seven days in a row. Left and Right walk into the next week.", demoWeekStrip},
	{210, "Agenda", "日程", "datetime", "Events under the day they fall on.", demoAgenda},
	{211, "EventChip", "事件块", "datetime", "A small chip: time, title, and a colored edge.", demoEventChip},
	{212, "RelativeTime", "相对时间", "datetime", "3 MIN AGO, IN 2 H, TOMORROW. It keeps itself up to date.", demoRelativeTime},
	{213, "Alarm", "闹钟", "datetime", "Alarm rows: time, days, and a lever to arm each one.", demoAlarm},
	{214, "YearView", "年视图", "datetime", "Twelve tiny months; today is lit.", demoYearView},
	{215, "DaySchedule", "日程表", "datetime", "Hour rows with blocks placed by start and length. Overlaps share.", demoDaySchedule},
}

func demoTimer(log func(string)) {
	egg := ui.NewSignal(3 * time.Minute)
	datetime.Timer("Egg timer", egg, datetime.TimerOptions{OnDone: func() { log("ding! the egg is ready") }})
}

func demoSunDial(log func(string)) {
	hour := ui.NewSignal(ui.Current().Now().Hour())
	datetime.SunDial("Hour", hour).OnChange(func() { log(fmt.Sprintf("%02d:00", hour.Peek())) })
}

func demoSeasonWheel(log func(string)) {
	season := ui.NewSignal(pixel.Autumn)
	datetime.SeasonWheel("Season", season).OnChange(func() { log([]string{"spring", "summer", "autumn", "winter"}[season.Peek()]) })
}

func demoWeekStrip(log func(string)) {
	week := ui.NewSignal(ui.Current().Now())
	datetime.WeekStrip("Week", week).OnChange(func() { log(week.Peek().Format("Mon 2006-01-02")) })
}

// today returns now's date at h:m.
func today(h, m int) time.Time {
	n := ui.Current().Now()
	return time.Date(n.Year(), n.Month(), n.Day(), h, m, 0, 0, n.Location())
}

func demoAgenda(log func(string)) {
	datetime.Agenda([]datetime.Event{
		{ID: "patrol", Start: today(9, 0), Title: "Slime patrol"}, {ID: "lunch", Start: today(13, 30), Title: "Lunch at the inn"},
		{ID: "raid", Start: today(10, 0).AddDate(0, 0, 1), Title: "Boss raid"}, {ID: "fireworks", Start: today(18, 0).AddDate(0, 0, 2), Title: "Fireworks"},
	}, datetime.AgendaOptions{})
}

func demoEventChip(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		datetime.EventChip(datetime.Event{Start: today(9, 0), Title: "Slime patrol"}, datetime.EventChipOptions{})
		datetime.EventChip(datetime.Event{Start: today(20, 0), Title: "Boss raid"}, datetime.EventChipOptions{Slot: pixel.Bad})
		datetime.EventChip(datetime.Event{Start: today(12, 0), Title: "Picnic"}, datetime.EventChipOptions{Slot: pixel.Good})
	})
}

func demoRelativeTime(log func(string)) {
	k := pixel.K()
	now := ui.Current().Now()
	ui.Column().Style(s.Gap(k.D(2))).Children(func() {
		for _, r := range []struct {
			what string
			at   time.Time
		}{{"Saved", now.Add(-3 * time.Minute)}, {"Boss respawns", now.Add(2 * time.Hour)}, {"Last login", now.Add(-30 * time.Hour)}, {"Festival", now.Add(52 * time.Hour)}} {
			ui.Row().Style(s.Gap(k.D(6))).Children(func() {
				pixel.Text(r.what, pixel.TextOptions{})
				datetime.RelativeTime(r.at, datetime.RelativeTimeOptions{})
			})
		}
	})
}

func demoAlarm(log func(string)) {
	alarms := ui.NewSignalFunc([]datetime.AlarmEntry{{ID: "weekdays", Hour: 7, Minute: 30, Days: [7]bool{1: true, 2: true, 3: true, 4: true, 5: true}, On: true},
		{ID: "weekend", Hour: 10, Days: [7]bool{0: true, 6: true}}}, nil)
	datetime.Alarm("Alarms", alarms).OnChange(func() {
		log(fmt.Sprintf("7:30 %v, 10:00 %v", alarms.Peek()[0].On, alarms.Peek()[1].On))
	})
}

func demoYearView(log func(string)) {
	datetime.YearView(ui.Current().Now().Year(), datetime.YearViewOptions{})
}

func demoDaySchedule(log func(string)) {
	ui.Box().Style(s.Width(pixel.K().D(220))).Children(func() {
		datetime.DaySchedule([]datetime.Event{
			{ID: "patrol", Start: today(9, 0), Length: 2 * time.Hour, Title: "Slime patrol"},
			{ID: "mom", Start: today(10, 0), Length: time.Hour, Title: "Call mom"},
			{ID: "lunch", Start: today(13, 0), Length: 90 * time.Minute, Title: "Inn lunch"},
			{ID: "training", Start: today(16, 30), Length: time.Hour, Title: "Training"},
		}, datetime.DayScheduleOptions{})
	})
}
