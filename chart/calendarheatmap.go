package chart

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CalendarHeatmapOptions struct {
	// Slot is the busiest days' color; zero means Good.
	Slot pixel.Slot
}

// day is a 4×4 square plus its gap, in dots.
const day = 5

// yearly holds a year's levels by day, sums by month.
type yearly struct {
	year, skip int
	levels     []int
	sums       []float64
}

// weeks is how many columns the year takes.
func (y yearly) weeks() int { return (y.skip + len(y.levels) + 6) / 7 }

// rated asks level for each day of year.
func rated(year int, level func(d time.Time) int) yearly {
	first := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	levels := make([]int, first.AddDate(1, 0, 0).Sub(first)/(24*time.Hour))
	sums := make([]float64, 12)
	for i := range levels {
		d := first.AddDate(0, 0, i)
		l := level(d)
		if l < 0 || l > 4 {
			panic(fmt.Sprintf("chart: CalendarHeatmap level %d outside 0–4", l))
		}
		levels[i], sums[d.Month()-1] = l, sums[d.Month()-1]+float64(l)
	}
	return yearly{year, int(first.Weekday()), levels, sums}
}

// CalendarHeatmap rates a year's UTC days 0–4, week by week.
func CalendarHeatmap(text string, year func() int, level func(d time.Time) int, o CalendarHeatmapOptions) ui.Element {
	given("CalendarHeatmap", text, "year", year)
	given("CalendarHeatmap", text, "level", level)
	checkSlot("CalendarHeatmap", text, o.Slot)
	ink := o.Slot
	if ink == 0 {
		ink = pixel.Good
	}
	drawn := ui.NewMemoFunc(func() yearly { return rated(year(), level) }, nil)
	months := strings.Fields(pixel.K().Msg("months"))
	sm := small(months...)
	head := labelH(months)
	name := func() string { return text + " " + strconv.Itoa(drawn.Get().year) }
	// Assistive technology hears each month's summed levels.
	told := func() string { return read(months, drawn.Get().sums) }
	return picture(name, 0, head+7*day, told, func(g pixel.Canvas) {
		y := drawn.Peek()
		// Month names top their first week, room permitting.
		next := 0
		for m, name := range months {
			x := (y.skip + time.Date(y.year, time.Month(m+1), 1, 0, 0, 0, 0, time.UTC).YearDay() - 1) / 7 * day
			if x >= next {
				mark(g, x, 1, name, sm, pixel.Faint)
				next = x + markW(name, sm) + 3
			}
		}
		for i, l := range y.levels {
			n := y.skip + i
			g.Dither(n/7*day, head+n%7*day, day-1, day-1, pixel.Shade, ink, l*4)
		}
	}, func() { drawn.Get() }).Style(wide(func() int { return drawn.Get().weeks() * day }))
}
