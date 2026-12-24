package datetime_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestCalendarMovesByKeysAndPicksByClick(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 1, 31, 8, 15, 0, 0, time.UTC))
	picks, changes := 0, 0
	tt := view(t, 400, 300, start, false, func() {
		heard(datetime.Calendar("Date", date, datetime.CalendarOptions{OnPick: func() { picks++ }}), &changes)
	})
	r := find(t, tt, "Date")
	// The grid sits under the header and the day names.
	grid := ui.Rect{X: r.X, Y: r.Y + r.H - 6*32, W: 7 * 32, H: 6 * 32}
	tt.ClickAt(pt(grid.X+3*32+4, grid.Y+4))
	if day(date.Peek()) != "2025-12-31" || picks != 1 || changes != 1 {
		t.Fatalf("a click on the first row's Wednesday chose %s, %d picks, %d changes", day(date.Peek()), picks, changes)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyPageDown)
	if day(date.Peek()) != "2026-02-01" {
		t.Fatalf("Right, Page Down gave %s", day(date.Peek()))
	}
	before := changes
	uitest.Set(tt, date, time.Date(2026, 1, 31, 8, 15, 0, 0, time.UTC))
	if changes != before || !shows(tt, "JAN 2026") {
		t.Fatalf("an outside set: %d changes, %q", changes-before, tt.Texts())
	}
	tt.Key(0, ui.KeyPageDown)
	if day(date.Peek()) != "2026-02-28" {
		t.Fatalf("Page Down from January 31 gave %s", day(date.Peek()))
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyHome)
	if day(date.Peek()) != "2026-03-01" || date.Peek().Hour() != 8 {
		t.Fatalf("Page Down, Down, Home gave %s %d:00", day(date.Peek()), date.Peek().Hour())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if day(date.Peek()) != "2026-03-31" || picks != 2 {
		t.Fatalf("End, Enter gave %s, %d picks", day(date.Peek()), picks)
	}
	keeps(t, tt.Image())
}

func TestCalendarMarksTodayAndTheChosenDay(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC))
	tt := view(t, 400, 300, start, false, func() {
		datetime.Calendar("Date", date, datetime.CalendarOptions{})
	})
	r := find(t, tt, "Date")
	top := r.Y + r.H - 6*32
	// October 2026 starts Thursday: the 11th is row 2.
	today := ui.Rect{X: r.X + 6, Y: top + 2*32 + 28, W: 20, H: 2}
	if n := count(t, tt.Image(), today, pixel.Accent); n == 0 {
		t.Fatal("today is not marked")
	}
	chosen := ui.Rect{X: r.X + 3*32, Y: top + 2*32, W: 32, H: 32}
	if n := count(t, tt.Image(), chosen, pixel.Shade); n == 0 {
		t.Fatal("the chosen day is not sunken")
	}
}

func TestOffCalendarStaysPut(t *testing.T) {
	for _, inert := range []bool{false, true} {
		date := ui.NewSignal(time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC))
		tt := view(t, 400, 300, start, inert, func() {
			datetime.Calendar("Date", date, datetime.CalendarOptions{}).Disabled(!inert)
		})
		r := find(t, tt, "Date")
		tt.ClickAt(pt(r.X+4, r.Y+r.H-4))
		tt.Key(0, ui.KeyRight)
		click(t, tt, "NEXT")
		if day(date.Peek()) != "2026-10-14" {
			t.Fatalf("inert %v: an off calendar moved to %s", inert, day(date.Peek()))
		}
	}
}

func TestDateInputOpensACalendar(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 10, 11, 0, 0, 0, 0, time.UTC))
	disabled, changes := ui.NewSignal(false), 0
	tt := view(t, 400, 400, start, false, func() {
		el := datetime.DateInput("Birthday", date).Disabled(disabled)
		heard(el, &changes)
	})
	click(t, tt, "Birthday")
	if !shows(tt, "OCT 2026") {
		t.Fatalf("no calendar: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if day(date.Peek()) != "2026-10-12" || shows(tt, "OCT 2026") || changes != 1 {
		t.Fatalf("Right, Enter gave %s, %d changes", day(date.Peek()), changes)
	}
	uitest.Set(tt, date, time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC))
	click(t, tt, "Birthday")
	if !shows(tt, "NOV 2026") || changes != 1 {
		t.Fatalf("an outside set: %q, %d changes", tt.Texts(), changes)
	}
	uitest.Set(tt, disabled, true)
	tt.Frame()
	if shows(tt, "NOV 2026") {
		t.Fatal("the calendar stayed open as its field turned off")
	}
	keeps(t, tt.Image())
}

func TestTimeInputTypesAndSteps(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 10, 11, 0, 0, 0, 0, time.UTC))
	changes := 0
	tt := view(t, 300, 100, start, false, func() {
		heard(datetime.TimeInput("Wake", tm), &changes)
	})
	click(t, tt, "Wake")
	tt.Key(0, ui.KeyLeft)
	for _, k := range []ui.Key{ui.Key0, ui.Key7, ui.Key3, ui.Key0} {
		tt.Key(0, k)
	}
	if got := tm.Peek().Format("15:04"); got != "07:30" || changes == 0 {
		t.Fatalf("0730 typed %s, %d changes", got, changes)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyDown)
	if got := tm.Peek().Format("15:04"); got != "06:31" || day(tm.Peek()) != "2026-10-11" {
		t.Fatalf("Up, Left, Down gave %s", got)
	}
	tt.Key(0, ui.Key2)
	tt.Key(0, ui.Key9)
	if got := tm.Peek().Format("15:04"); got != "09:31" {
		t.Fatalf("29 on hours gave %s", got)
	}
	keeps(t, tt.Image())
	before, drawn := changes, tt.Image()
	uitest.Set(tt, tm, time.Date(2026, 10, 11, 23, 45, 0, 0, time.UTC))
	if changes != before || slices.Equal(drawn.Pix, tt.Image().Pix) {
		t.Fatal("an outside set was heard or not drawn")
	}
}

func TestDateRangePicksAndDithersBetween(t *testing.T) {
	from := ui.NewSignal(time.Date(2026, 10, 11, 0, 0, 0, 0, time.UTC))
	to := ui.NewSignal(from.Peek())
	changes := 0
	tt := view(t, 400, 300, start, false, func() {
		heard(datetime.DateRange("Trip", from, to), &changes)
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if day(from.Peek()) != "2026-10-11" || day(to.Peek()) != "2026-10-14" || changes != 1 {
		t.Fatalf("Enter, 3×Right, Enter gave %s to %s, %d changes", day(from.Peek()), day(to.Peek()), changes)
	}
	r := find(t, tt, "Trip")
	top := r.Y + r.H - 6*32
	between := ui.Rect{X: r.X + 32, Y: top + 2*32, W: 32, H: 32}
	if n := count(t, tt.Image(), between, pixel.Accent); n == 0 {
		t.Fatal("the days between are not dithered")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if day(from.Peek()) != "2026-10-07" || day(to.Peek()) != "2026-10-14" {
		t.Fatalf("a start, then an end before it, gave %s to %s", day(from.Peek()), day(to.Peek()))
	}
	before := changes
	uitest.Set(tt, to, from.Peek())
	if n := count(t, tt.Image(), between, pixel.Accent); n != 0 || changes != before {
		t.Fatalf("an outside set left %d dots, %d changes", n, changes-before)
	}
}

func TestMonthAndYearPickers(t *testing.T) {
	month, year := ui.NewSignal(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)), ui.NewSignal(2026)
	months, years := 0, 0
	tt := view(t, 400, 300, start, false, func() {
		heard(datetime.MonthPicker("Month", month), &months)
		heard(datetime.YearPicker("Year", year), &years)
	})
	if !shows(tt, "2026") || !shows(tt, "2020–2029") {
		t.Fatalf("texts %q", tt.Texts())
	}
	r := find(t, tt, "Month")
	tt.ClickAt(pt(r.X+16, r.Y-20))
	tt.ClickAt(pt(r.X+2*r.W/4+4, r.Y+4))
	if got := month.Peek().Format("2006-01"); got != "2025-03" || months != 1 {
		t.Fatalf("◀ then MAR gave %s, %d changes", got, months)
	}
	y := find(t, tt, "Year")
	tt.ClickAt(pt(y.X+3*56+4, y.Y+32+4))
	if year.Peek() != 2028 || years != 1 {
		t.Fatalf("a click on the second row's fourth year gave %d, %d changes", year.Peek(), years)
	}
	keeps(t, tt.Image())
	m := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
	shade := count(t, tt.Image(), m, pixel.Shade)
	uitest.Set(tt, month, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	if count(t, tt.Image(), m, pixel.Shade) >= shade || months != 1 {
		t.Fatal("an outside month did not leave the page")
	}
	shade = count(t, tt.Image(), y, pixel.Shade)
	uitest.Set(tt, year, 1999)
	if count(t, tt.Image(), y, pixel.Shade) >= shade || years != 1 {
		t.Fatal("an outside year did not leave the decade")
	}
}

func TestDateInputParksFocusAsItTurnsOff(t *testing.T) {
	date, disabled := ui.NewSignal(raid), ui.NewSignal(false)
	tt := view(t, 400, 400, start, false, func() {
		datetime.DateInput("Due", date).Disabled(disabled)
		pixel.Text("elsewhere", pixel.TextOptions{})
	})
	click(t, tt, "Due")
	uitest.Set(tt, disabled, true)
	tt.Frame()
	// Focused counts containers: root focus would light "elsewhere" too.
	if tt.Focused("Due") && !tt.Focused("elsewhere") {
		t.Fatal("the focus came back to the field as it turned off")
	}
}

func TestDateInputGetsItsFocusBackAfterAVeil(t *testing.T) {
	date := ui.NewSignal(raid)
	tt := view(t, 400, 400, start, false, func() {
		datetime.DateInput("Due", date)
		pixel.Text("elsewhere", pixel.TextOptions{})
	})
	click(t, tt, "Due")
	uitest.Set(tt, tt.Inert, true)
	tt.Frame()
	uitest.Set(tt, tt.Inert, false)
	tt.Frame()
	if !tt.Focused("Due") || tt.Focused("elsewhere") {
		t.Fatal("the field did not get its focus back after the veil")
	}
	tt.Key(0, ui.KeyEnter)
	if !shows(tt, "OCT 2026") {
		t.Fatal("Enter did not reopen the calendar")
	}
}
