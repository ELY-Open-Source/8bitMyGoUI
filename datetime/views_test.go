package datetime_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestSunDialDragsHoursAndShowsTheSky(t *testing.T) {
	hour, changes := ui.NewSignal(9), 0
	tt := view(t, 400, 200, start, false, func() { heard(datetime.SunDial("Hour", hour), &changes) })
	r := find(t, tt, "Hour")
	tt.Press(pt(r.X+r.W/2+2, r.Y+20), 0)
	tt.Release(pt(r.X+r.W/2+2, r.Y+20))
	if hour.Peek() != 12 {
		t.Fatalf("a press at the middle set %d", hour.Peek())
	}
	// Noon puts the sun at the top of the arc.
	if n := count(t, tt.Image(), ui.Rect{X: r.X + r.W/2 - 12, Y: r.Y + 2*(56-6-40) - 12, W: 24, H: 24}, pixel.Warn); n == 0 {
		t.Fatal("no sun at the top at noon")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if hour.Peek() != 10 || changes != 3 {
		t.Fatalf("Left, Left gave %d, %d changes", hour.Peek(), changes)
	}
	uitest.Set(tt, hour, 23)
	// At 23:00 the moon sits left of the top.
	moon := ui.Rect{X: r.X + 76 - 12, Y: r.Y + 22 - 12, W: 24, H: 24}
	if count(t, tt.Image(), moon, pixel.Warn) == 0 || count(t, tt.Image(), r, pixel.Shade) < 100 || changes != 3 {
		t.Fatal("no moon at eleven at night")
	}
	keeps(t, tt.Image())
}

func TestSeasonWheelPicksByClickAndKeys(t *testing.T) {
	season, changes := ui.NewSignal(pixel.Spring), 0
	tt := view(t, 300, 200, start, false, func() { heard(datetime.SeasonWheel("Season", season), &changes) })
	r := find(t, tt, "Season")
	tt.ClickAt(pt(r.X+20, r.Y+r.H-20))
	if season.Peek() != pixel.Autumn || changes != 1 {
		t.Fatalf("a click at the bottom left chose %v", season.Peek())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if season.Peek() != pixel.Spring {
		t.Fatalf("Right twice from autumn chose %v", season.Peek())
	}
	keeps(t, tt.Image())
	before := tt.Image()
	uitest.Set(tt, season, pixel.Winter)
	if slices.Equal(before.Pix, tt.Image().Pix) || changes != 3 {
		t.Fatalf("an outside season: %d changes", changes)
	}
}

func TestWeekStripStepsAcrossWeeks(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 10, 17, 0, 0, 0, 0, time.UTC))
	changes := 0
	tt := view(t, 400, 100, start, false, func() { heard(datetime.WeekStrip("Week", date), &changes) })
	r := find(t, tt, "Week")
	tt.ClickAt(pt(r.X+4, r.Y+4))
	if day(date.Peek()) != "2026-10-11" || changes != 1 {
		t.Fatalf("a click on Sunday gave %s", day(date.Peek()))
	}
	tt.Key(0, ui.KeyLeft)
	if day(date.Peek()) != "2026-10-10" {
		t.Fatalf("Left from Sunday gave %s", day(date.Peek()))
	}
	keeps(t, tt.Image())
	before := tt.Image()
	uitest.Set(tt, date, time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC))
	if slices.Equal(before.Pix, tt.Image().Pix) || changes != 2 {
		t.Fatalf("an outside date: %d changes", changes)
	}
}

var raid = time.Date(2026, 10, 11, 9, 0, 0, 0, time.UTC)

func TestAgendaGroupsByDay(t *testing.T) {
	events := []datetime.Event{
		{ID: "shop", Start: raid.Add(26 * time.Hour), Title: "Shop"},
		{ID: "raid", Start: raid, Title: "Raid"},
		{ID: "lunch", Start: raid.Add(3 * time.Hour), Title: "Lunch"},
	}
	tt := view(t, 300, 300, start, false, func() { datetime.Agenda(events, datetime.AgendaOptions{}) })
	a, b, s := find(t, tt, "SU 11 OCT"), find(t, tt, "09:00 Raid"), find(t, tt, "MO 12 OCT")
	l, sh := find(t, tt, "12:00 Lunch"), find(t, tt, "11:00 Shop")
	if !(a.Y < b.Y && b.Y < l.Y && l.Y < s.Y && s.Y < sh.Y) {
		t.Fatalf("order: %q", tt.Texts())
	}
	keeps(t, tt.Image())
}

func TestAlarmLeverAndBadTimes(t *testing.T) {
	alarms := ui.NewSignalFunc([]datetime.AlarmEntry{{ID: "a", Hour: 7, Minute: 30, Days: [7]bool{1: true, 2: true}}}, nil)
	changes := 0
	tt := view(t, 400, 100, start, false, func() { heard(datetime.Alarm("Alarms", alarms), &changes) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !alarms.Peek()[0].On || changes != 1 {
		t.Fatalf("the lever left On %v, %d changes", alarms.Peek()[0].On, changes)
	}
	// The row stays, so the lever keeps the focus.
	tt.Key(0, ui.KeySpace)
	if alarms.Peek()[0].On || changes != 2 {
		t.Fatalf("a second press left On %v, %d changes", alarms.Peek()[0].On, changes)
	}
	before := tt.Image()
	uitest.Set(tt, alarms, []datetime.AlarmEntry{{ID: "a", Hour: 7, Minute: 30, Days: [7]bool{1: true, 2: true}, On: true}})
	if slices.Equal(before.Pix, tt.Image().Pix) || changes != 2 {
		t.Fatalf("an outside On: %d changes", changes)
	}
	uitest.MustPanic(t, "datetime: alarm 25:00 is no time", func() {
		view(t, 100, 100, start, false, func() {
			datetime.Alarm("x", ui.NewSignalFunc([]datetime.AlarmEntry{{Hour: 25}}, nil))
		})
	})
}

func TestYearViewMarksToday(t *testing.T) {
	tt := view(t, 600, 400, start, false, func() { datetime.YearView(2026, datetime.YearViewOptions{}) })
	r := find(t, tt, "2026")
	if n := count(t, tt.Image(), r, pixel.Accent); n == 0 {
		t.Fatal("today is not marked")
	}
	keeps(t, tt.Image())
}

func TestDaySchedulePlacesAndSplitsOverlaps(t *testing.T) {
	events := []datetime.Event{
		{ID: "raid", Start: raid, Length: 2 * time.Hour, Title: "Raid"},
		{ID: "call", Start: raid.Add(time.Hour), Length: time.Hour, Title: "Call"},
		{ID: "lunch", Start: raid.Add(4 * time.Hour), Length: 30 * time.Minute, Title: "Lunch"},
	}
	tt := view(t, 400, 500, start, false, func() { datetime.DaySchedule(events, datetime.DayScheduleOptions{}) })
	tt.Frame()
	a, b, l := find(t, tt, "09:00 Raid"), find(t, tt, "10:00 Call"), find(t, tt, "13:00 Lunch")
	// Hours are 40 pixels; nine o'clock is the second row.
	if a.Y != 40 || b.Y != 80 || b.X <= a.X || l.X != a.X || a.H != 80 || l.W < 2*a.W {
		t.Fatalf("raid %v, call %v, lunch %v", a, b, l)
	}
	keeps(t, tt.Image())
}

func TestEventChipReadsTimeAndTitle(t *testing.T) {
	tt := view(t, 300, 60, start, false, func() {
		datetime.EventChip(datetime.Event{Start: raid, Title: "Raid"}, datetime.EventChipOptions{})
	})
	if !shows(tt, "09:00 Raid") {
		t.Fatalf("texts %q", tt.Texts())
	}
	keeps(t, tt.Image())
}

func TestOffDateTimeControlsStayPut(t *testing.T) {
	for _, inert := range []bool{false, true} {
		off := !inert
		tm, week, month := ui.NewSignal(raid), ui.NewSignal(raid), ui.NewSignal(raid)
		year, hour, season := ui.NewSignal(2026), ui.NewSignal(9), ui.NewSignal(pixel.Spring)
		alarms := ui.NewSignalFunc([]datetime.AlarmEntry{{ID: "a", Hour: 7}}, nil)
		started := 0
		tt := view(t, 800, 600, start, inert, func() {
			ui.Row().Style(style.Gap(8)).Children(func() {
				ui.Column().Style(style.Gap(8)).Children(func() {
					datetime.TimeInput("Time", tm).Disabled(off)
					datetime.WeekStrip("Week", week).Disabled(off)
					datetime.MonthPicker("Month", month).Disabled(off)
					datetime.YearPicker("Year", year).Disabled(off)
				})
				ui.Column().Style(style.Gap(8)).Children(func() {
					datetime.SunDial("Hour", hour).Disabled(off)
					datetime.SeasonWheel("Season", season).Disabled(off)
					datetime.Alarm("Alarms", alarms).Disabled(off)
					datetime.Stopwatch("Run", datetime.StopwatchOptions{OnStart: func() { started++ }}).Disabled(off)
				})
			})
		})
		for _, l := range []string{"Time", "Week", "Month", "Year", "Season", "START"} {
			r := find(t, tt, l)
			tt.ClickAt(pt(r.X+r.W-4, r.Y+r.H-4))
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyUp)
			tt.Key(0, ui.KeyEnter)
		}
		h := find(t, tt, "Hour")
		tt.Press(pt(h.X+4, h.Y+4), 0)
		tt.Release(pt(h.X+4, h.Y+4))
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeySpace)
		if !tm.Peek().Equal(raid) || !week.Peek().Equal(raid) || !month.Peek().Equal(raid) || year.Peek() != 2026 || hour.Peek() != 9 || season.Peek() != pixel.Spring || alarms.Peek()[0].On || started != 0 {
			t.Fatalf("inert %v: off controls changed", inert)
		}
	}
}

func TestDayScheduleKeepsLateBlocksInside(t *testing.T) {
	late := time.Date(2026, 10, 11, 17, 55, 0, 0, time.UTC)
	tt := view(t, 400, 500, start, false, func() {
		datetime.DaySchedule([]datetime.Event{{ID: "bell", Start: late, Length: 5 * time.Minute, Title: "Bell"}}, datetime.DayScheduleOptions{})
	})
	tt.Frame()
	// Five minutes take the three-dot least: six pixels.
	if b := find(t, tt, "17:55 Bell"); b.Y+b.H > 400 || b.H != 6 {
		t.Fatalf("a late five-minute block is %v", b)
	}
}

func TestMonthPickerFitsChineseNames(t *testing.T) {
	month := ui.NewSignal(raid)
	tt := uitest.Open(t, 600, 300, uitest.Options{Now: start, Locale: pixel.Zh}, func() { datetime.MonthPicker("Month", month) })
	if w := find(t, tt, "Month").W; w < 4*float32(pixel.Measure("十二月")+2)*2 {
		t.Fatalf("cells of %v pixels for four 十二月", w/4)
	}
	keeps(t, tt.Image())
}

func TestTodayMarksMoveAtMidnight(t *testing.T) {
	eve := time.Date(2026, 10, 11, 23, 59, 59, 0, time.UTC)
	ran := 0
	for name, build := range map[string]func(){
		"calendar": func() { datetime.Calendar("Date", ui.NewSignal(eve), datetime.CalendarOptions{}) },
		"week":     func() { datetime.WeekStrip("Week", ui.NewSignal(eve)) },
		"year":     func() { datetime.YearView(2026, datetime.YearViewOptions{}) },
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			tt := view(t, 600, 400, eve, false, build)
			wait, ok := tt.NextTimer()
			if !ok || wait > 2*time.Second {
				t.Fatalf("no repaint asked for midnight, due in %v", wait)
			}
			marks := accents(t, tt)
			tt.Advance(2 * time.Second)
			after := accents(t, tt)
			if len(marks) == 0 || len(after) == 0 || slices.Equal(marks, after) {
				t.Fatal("the today mark did not move at midnight")
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestRelativeTimeRoundsTheFutureUp(t *testing.T) {
	for _, tc := range []struct {
		ahead time.Duration
		words string
		wait  time.Duration
	}{{30 * time.Second, "IN 1 MIN", 30 * time.Second}, {90 * time.Second, "IN 2 MIN", 30 * time.Second}, {2 * time.Minute, "IN 2 MIN", time.Minute}} {
		at := start.Add(tc.ahead)
		tt := view(t, 300, 60, start, false, func() { datetime.RelativeTime(at, datetime.RelativeTimeOptions{}) })
		wait, ok := tt.NextTimer()
		if !ok || !shows(tt, tc.words) || wait < tc.wait-time.Second || wait > tc.wait+time.Second {
			t.Fatalf("%v ahead: %q, next repaint in %v", tc.ahead, tt.Texts(), wait)
		}
	}
}

// accents lists where Accent dots are.
func accents(t *testing.T, tt *uitest.Window) []int {
	t.Helper()
	img, out := tt.Image(), []int{}
	for y := 0; y < img.Bounds().Dy(); y += 2 {
		for x := 0; x < img.Bounds().Dx(); x += 2 {
			if slot(t, img, x, y) == pixel.Accent {
				out = append(out, y*img.Bounds().Dx()+x)
			}
		}
	}
	return out
}
