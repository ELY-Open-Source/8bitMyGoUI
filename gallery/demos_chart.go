package gallery

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var chartEntries = []Entry{
	{216, "BarChart", "柱状图", "chart", "Gold earned per day. Point at a bar to read it.", demoBarChart},
	{217, "StackedBar", "堆叠柱图", "chart", "Gold under gems, stacked day by day.", demoStackedBar},
	{218, "HorizontalBar", "条形图", "chart", "Slimes slain, by hero. Brom is not sharing.", demoHorizontalBar},
	{219, "LineChart", "折线图", "chart", "HP and MP down a dungeon, joined dot by dot.", demoLineChart},
	{220, "AreaChart", "面积图", "chart", "Gold over a week; the ground under the line dithers.", demoAreaChart},
	{221, "Sparkline", "迷你图", "chart", "A chart one text line tall. It fits in a sentence.", demoSparkline},
	{222, "PieChart", "饼图", "chart", "Where the loot went, sector by sector, dot by dot.", demoPieChart},
	{223, "DonutChart", "环形图", "chart", "A pie with a hole; the total waits inside.", demoDonutChart},
	{224, "RadarChart", "雷达图", "chart", "Six stats on a hexagon web. LEVEL UP and watch it grow.", demoRadarChart},
	{225, "Histogram", "直方图", "chart", "Damage rolls in bins. ROLL throws ten more.", demoHistogram},
	{226, "ScatterPlot", "散点图", "chart", "Every hit by distance and damage, one 2×2 dot each.", demoScatterPlot},
	{227, "BubbleChart", "气泡图", "chart", "Towns by trade and danger, sized by how many live there.", demoBubbleChart},
	{228, "Heatmap", "密度图", "chart", "Raids by day and hour. Hot cells dither red.", demoHeatmap},
	{229, "CalendarHeatmap", "日历密度图", "chart", "A year of play, a square a day. A commit graph for slimes.", demoCalendarHeatmap},
	{230, "Gauge", "仪表", "chart", "Push the throttle; the needle follows.", demoGauge},
}

// chartDice is the seeded dice and its first rolls.
func chartDice() (*rand.Rand, []float64) {
	dice := rand.New(rand.NewPCG(1, 2))
	rolls := make([]float64, 30)
	for i := range rolls {
		rolls[i] = roll(dice)
	}
	return dice, rolls
}

// roll throws two dice.
func roll(r *rand.Rand) float64 { return float64(r.IntN(6) + r.IntN(6) + 2) }

var week = []string{"MON", "TUE", "WED", "THU", "FRI"}

// heroes are three HP series with fixed colors.
var heroes = []chart.Series{
	{ID: "aria", Name: "Aria", Values: []float64{30, 26, 28, 18, 24}, Slot: pixel.Good},
	{ID: "brom", Name: "Brom", Values: []float64{40, 34, 22, 26, 12}, Slot: pixel.Warn},
	{ID: "cid", Name: "Cid", Values: []float64{18, 20, 16, 22, 20}, Slot: pixel.Info},
}

func demoBarChart(log func(string)) {
	chart.BarChart("Gold per day", week, []float64{120, 340, 90, 260, 410}, chart.BarChartOptions{Width: 200, Height: 90})
}

func demoStackedBar(log func(string)) {
	chart.StackedBar("Loot per day", week, []chart.Series{
		{ID: "gold", Name: "Gold", Values: []float64{12, 30, 8, 22, 18}, Slot: pixel.Warn},
		{ID: "gems", Name: "Gems", Values: []float64{4, 6, 12, 2, 9}, Slot: pixel.Magic},
	}, chart.StackedBarOptions{Width: 200, Height: 90})
}

func demoHorizontalBar(log func(string)) {
	chart.HorizontalBar("Slimes slain", []string{"Aria", "Brom", "Cid", "Dax"}, []float64{48, 112, 37, 64}, chart.HorizontalBarOptions{Width: 200})
}

func demoLineChart(log func(string)) {
	floors := []string{"B1", "B2", "B3", "B4", "B5", "B6"}
	chart.LineChart("Dungeon run", floors, []chart.Series{
		{ID: "hp", Name: "HP", Values: []float64{50, 44, 47, 30, 36, 12}, Slot: pixel.Good},
		{ID: "mp", Name: "MP", Values: []float64{20, 16, 8, 12, 4, 6}, Slot: pixel.Info},
	}, chart.LineChartOptions{Width: 200, Height: 90})
}

func demoAreaChart(log func(string)) {
	chart.AreaChart("Gold", week, []float64{120, 180, 150, 260, 310}, chart.AreaChartOptions{Width: 200, Height: 90, Slot: pixel.Warn})
}

func demoSparkline(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(2))).Children(func() {
		for _, r := range []struct {
			name, now string
			values    []float64
			slot      pixel.Slot
		}{
			{"Ping", "42 ms", []float64{40, 44, 39, 61, 45, 42, 38, 42}, pixel.Info},
			{"FPS", "60", []float64{60, 60, 58, 41, 59, 60, 60, 60}, pixel.Good},
			{"Gold", "1.2K", []float64{300, 420, 380, 650, 700, 980, 1100, 1200}, pixel.Warn},
		} {
			ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(k.D(36))).Children(func() { pixel.Text(r.name, pixel.TextOptions{Slot: pixel.Faint}) })
				chart.Sparkline(r.name, r.values, chart.SparklineOptions{Slot: r.slot})
				pixel.Text(r.now, pixel.TextOptions{})
			})
		}
	})
}

func demoPieChart(log func(string)) {
	chart.PieChart("Loot", []chart.Slice{{Name: "Gold", Value: 52, Slot: pixel.Warn}, {Name: "Gems", Value: 23, Slot: pixel.Magic},
		{Name: "Potions", Value: 15, Slot: pixel.Bad}, {Name: "Junk", Value: 10, Slot: pixel.Faint}}, chart.PieChartOptions{Size: 80})
}

func demoDonutChart(log func(string)) {
	chart.DonutChart("Party gold", []chart.Slice{{Name: "Aria", Value: 120}, {Name: "Brom", Value: 340}, {Name: "Cid", Value: 90}}, chart.DonutChartOptions{Size: 80})
}

func demoRadarChart(log func(string)) {
	k := pixel.K()
	stats := ui.NewSignalFunc([]float64{4, 3, 2, 4, 3, 2}, nil)
	maxed := func() bool { return slices.Min(stats.Get()) >= 10 }
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		chart.RadarChart("Hero", []string{"STR", "DEX", "INT", "VIT", "AGI", "LUK"}, stats, chart.RadarChartOptions{Max: 10, Size: 96, Slot: pixel.Accent})
		up := input.Button("LEVEL UP", func() {
			next := slices.Clone(stats.Peek())
			for i := range next {
				next[i] = min(10, next[i]+float64(1+i%2))
			}
			stats.Set(next)
			log(fmt.Sprintf("STR %g, DEX %g", next[0], next[1]))
		}, input.ButtonOptions{}).Disabled(maxed)
		pixel.Park(up, maxed)
	})
}

func demoHistogram(log func(string)) {
	k := pixel.K()
	dice, first := chartDice()
	rolls := ui.NewSignalFunc(first, nil)
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		chart.Histogram("2d6 rolls", rolls, chart.HistogramOptions{Bins: 11, Width: 200, Height: 90})
		input.Button("ROLL", func() {
			next := slices.Clone(rolls.Peek())
			for range 10 {
				next = append(next, roll(dice))
			}
			rolls.Set(next)
			log(fmt.Sprintf("%d rolls", len(next)))
		}, input.ButtonOptions{})
	})
}

func demoScatterPlot(log func(string)) {
	hits := []chart.Point{{X: 1, Y: 12}, {X: 2, Y: 10}, {X: 2, Y: 14}, {X: 3, Y: 9}, {X: 4, Y: 8}, {X: 5, Y: 8}, {X: 5, Y: 3},
		{X: 6, Y: 6}, {X: 7, Y: 5}, {X: 8, Y: 4}, {X: 8, Y: 9}, {X: 9, Y: 2}}
	chart.ScatterPlot("Hits", hits, chart.ScatterPlotOptions{Width: 200, Height: 90, Slot: pixel.Bad})
}

func demoBubbleChart(log func(string)) {
	towns := []chart.Point{{X: 2, Y: 8, Size: 120}, {X: 5, Y: 3, Size: 900}, {X: 7, Y: 6, Size: 300}, {X: 9, Y: 9, Size: 40}}
	chart.BubbleChart("Towns", towns, chart.BubbleChartOptions{Width: 200, Height: 90, Slot: pixel.Info})
}

func demoHeatmap(log func(string)) {
	chart.Heatmap("Raids", []string{"MON", "TUE", "WED", "THU", "FRI", "SAT", "SUN"}, []string{"AM", "NOON", "PM", "NIGHT"}, [][]float64{
		{1, 2, 3, 6}, {0, 2, 4, 7}, {1, 1, 3, 5}, {0, 3, 5, 8}, {2, 4, 7, 12}, {5, 8, 10, 14}, {6, 7, 9, 4},
	}, chart.HeatmapOptions{Cell: 12})
}

func demoCalendarHeatmap(log func(string)) {
	// Tomorrow's square lights up at midnight.
	now := pixel.At(func(now time.Time) time.Time {
		return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	})
	// Days come as UTC dates; today is the local date.
	today := func() time.Time {
		y, m, d := now.Get().Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}
	chart.CalendarHeatmap("Play days", func() int { return now.Get().Year() }, func(d time.Time) int {
		if today().Before(d) {
			return 0
		}
		// Weekends run hotter; the rest is a made-up habit.
		n := (d.YearDay()*d.YearDay()*7 + d.YearDay()*3) % 10
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			n += 4
		}
		return min(4, n/3)
	}, chart.CalendarHeatmapOptions{})
}

func demoGauge(log func(string)) {
	k := pixel.K()
	throttle := ui.NewSignal(40.0)
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		chart.Gauge("Speed", throttle, chart.GaugeOptions{Size: 80})
		input.Slider("Throttle", throttle, input.SliderOptions{Max: 100}).OnChange(func() {
			log(fmt.Sprintf("speed %.0f", throttle.Peek()))
		})
	})
}
