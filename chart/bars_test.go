package chart_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var days = []string{"MON", "TUE", "WED", "THU"}

func TestBarChartHeightsAndHover(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.BarChart("Gold", days, []float64{10, 40, 20, 0}, chart.BarChartOptions{})
	})
	img := tt.Dots()
	// Bars stand mid-category, past the 13-dot label gutter.
	var heights []int
	for i := range 4 {
		x := 13 + (2*i+1)*146/8
		_, n := column(img, x, 80, pixel.Accent)
		heights = append(heights, n)
	}
	// Topped at tick 40, that bar spans the 66-dot plot.
	if heights[1] != 66 || heights[2] != 33 || heights[0] < 16 || heights[0] > 17 || heights[3] != 1 {
		t.Fatalf("bar heights %v for 10, 40, 20, 0", heights)
	}
	img.Keep()
	tt.MoveTo(ui.Point{X: 2 * (13 + 3*146/8), Y: 2 * 40})
	if n := tt.Dots().Count(0, 0, 160, 80, pixel.Lit); n == 0 {
		t.Fatal("hovering a bar showed no readout")
	}
	// The value gutter left of the plot reads nothing.
	tt.MoveTo(ui.Point{X: 2 * 8, Y: 2 * 40})
	if n := tt.Dots().Count(0, 0, 160, 80, pixel.Lit); n != 0 {
		t.Fatal("hovering the gutter showed a readout")
	}
	panics(t, `chart: BarChart has 1 labels for 2 values`, func() { chart.BarChart("x", days[:1], []float64{1, 2}, chart.BarChartOptions{}) })
}

func TestStackedBarStacksSeriesInOrder(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.StackedBar("Loot", days[:2], []chart.Series{
			{Name: "Gold", Values: []float64{10, 5}, Slot: pixel.Warn},
			{Name: "Gems", Values: []float64{10, 15}, Slot: pixel.Info},
		}, chart.StackedBarOptions{})
	})
	img := tt.Dots()
	x := 9 + 150/4
	warnTop, warn := column(img, x, 80, pixel.Warn)
	infoTop, info := column(img, x, 80, pixel.Info)
	if warn == 0 || info == 0 || infoTop >= warnTop || warn < info-3 || warn > info+3 {
		t.Fatalf("first stack: gold %d from %d, gems %d from %d", warn, warnTop, info, infoTop)
	}
	img.Keep()
	panics(t, `chart: series "a" stacks a negative -1`, func() {
		chart.StackedBar("x", days[:1], []chart.Series{{Name: "a", Values: []float64{-1}}}, chart.StackedBarOptions{})
	})
}

func TestHorizontalBarLongestReachesTheEdge(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.HorizontalBar("Kills", []string{"Aria", "Brom"}, []float64{50, 100}, chart.HorizontalBarOptions{})
	})
	img := tt.Dots()
	a, b := img.Count(0, 0, 160, 16, pixel.Accent), img.Count(0, 16, 160, 16, pixel.Accent)
	if a == 0 || b < 2*a-10 || b > 2*a+10 {
		t.Fatalf("bar dots %d and %d for 50 and 100", a, b)
	}
	img.Keep()
}

func TestHistogramBinsValues(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.Histogram("Damage", []float64{1, 1, 1, 2, 2, 9}, chart.HistogramOptions{Bins: 2})
	})
	img := tt.Dots()
	_, low := column(img, 40, 80, pixel.Accent)
	_, high := column(img, 120, 80, pixel.Accent)
	if low == 0 || high == 0 || low < 4*high-6 {
		t.Fatalf("bins of 5 and 1 stand %d and %d dots", low, high)
	}
}

func TestWaterfallInksStepsByDirection(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.Waterfall("Gold", []string{"QUEST", "SHOP"}, []float64{30, -10}, chart.WaterfallOptions{})
	})
	img := tt.Dots()
	if img.Count(0, 0, 80, 80, pixel.Good) == 0 || img.Count(80, 0, 80, 80, pixel.Bad) == 0 {
		t.Fatal("the up step is not Good, or the down step not Bad")
	}
	img.Keep()
}
