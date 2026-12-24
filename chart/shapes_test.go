package chart_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var loot = []chart.Slice{{Name: "Gold", Value: 3, Slot: pixel.Warn}, {Name: "Gems", Value: 1, Slot: pixel.Info}}

func TestPieAndDonutShareBySlice(t *testing.T) {
	tt := open(t, 300, 200, func() {
		ui.Row().Children(func() {
			chart.PieChart("Pie", loot, chart.PieChartOptions{})
			chart.DonutChart("Donut", loot, chart.DonutChartOptions{})
		})
	})
	img := tt.Dots()
	gold, gems := img.Count(0, 0, 64, 64, pixel.Warn), img.Count(0, 0, 64, 64, pixel.Info)
	if share := float64(gold) / float64(gold+gems); share < 0.72 || share > 0.78 {
		t.Fatalf("pie dots %d and %d for 3:1", gold, gems)
	}
	// The donut's middle is hollow.
	if img.At(64+32, 26) == pixel.Warn || img.Count(64, 0, 64, 64, pixel.Warn) == 0 {
		t.Fatal("the donut has no hole, or no ring")
	}
	img.Keep()
	panics(t, `chart: slices sum to zero`, func() { chart.PieChart("x", []chart.Slice{{Name: "a"}}, chart.PieChartOptions{}) })
}

func TestPolarAreaReachesByValue(t *testing.T) {
	tt := open(t, 200, 200, func() {
		chart.PolarArea("Stats", []chart.Slice{{Name: "A", Value: 4, Slot: pixel.Warn}, {Name: "B", Value: 2, Slot: pixel.Info}}, chart.PolarAreaOptions{})
	})
	img := tt.Dots()
	a, b := img.Count(0, 0, 64, 64, pixel.Warn), img.Count(0, 0, 64, 64, pixel.Info)
	// Twice the reach is four times the area.
	if a < 3*b || a > 5*b {
		t.Fatalf("polar dots %d and %d for reaches 2:1", a, b)
	}
	tt = open(t, 200, 200, func() {
		chart.PolarArea("Stats", []chart.Slice{{Name: "A", Value: 4, Slot: pixel.Warn}, {Name: "B", Slot: pixel.Info}}, chart.PolarAreaOptions{})
	})
	if n := tt.Dots().Count(0, 0, 64, 64, pixel.Info); n != 0 {
		t.Fatalf("a zero slice drew %d dots", n)
	}
}

func TestProgressRingFillsClockwise(t *testing.T) {
	tt := open(t, 200, 100, func() {
		chart.ProgressRing("Load", 0.25, chart.ProgressRingOptions{Slot: pixel.Good})
	})
	img := tt.Dots()
	if right, left := img.Count(20, 0, 20, 20, pixel.Good), img.Count(0, 0, 20, 40, pixel.Good); right == 0 || left != 0 {
		t.Fatalf("a quarter lit %d dots top right, %d on the left", right, left)
	}
	panics(t, `chart: ProgressRing value 2 outside 0–1`, func() { chart.ProgressRing("x", 2, chart.ProgressRingOptions{}) })
}

func TestGaugeNeedlePoints(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		x, y int
	}{{0, 6, 32}, {100, 58, 32}, {50, 32, 6}} {
		tt := open(t, 200, 100, func() { chart.Gauge("Speed", tc.v, chart.GaugeOptions{}) })
		if s := tt.Dots().At(tc.x, tc.y); s != pixel.Ink {
			t.Fatalf("value %v: no needle at %d,%d (%v)", tc.v, tc.x, tc.y, s)
		}
	}
}

func TestRadarChartReachesTheRim(t *testing.T) {
	for _, tc := range []struct {
		axes []string
		rim  int
	}{
		// 11-dot labels on the 60° axes leave a 30 rim.
		{[]string{"STR", "DEX", "INT", "VIT", "AGI", "LUK"}, 30},
		// Pixel-font labels, 24 wide, shrink it to 15.
		{[]string{"力量", "敏捷", "智力", "体力", "速度", "运气"}, 15},
	} {
		tt := open(t, 200, 200, func() {
			chart.RadarChart("Hero", tc.axes, []float64{10, 5, 5, 5, 5, 5}, chart.RadarChartOptions{Slot: pixel.Magic})
		})
		if top, _ := column(tt.Dots(), 40, 80, pixel.Magic); top != 40-tc.rim-1 {
			t.Fatalf("%s: the largest value's marker tops row %d", tc.axes[0], top)
		}
		tt.Dots().Keep()
	}
	panics(t, `chart: RadarChart values 1–12 outside 0–10`, func() {
		chart.RadarChart("x", []string{"A", "B", "C"}, []float64{1, 2, 12}, chart.RadarChartOptions{Max: 10})
	})
	panics(t, `chart: RadarChart Size 30 leaves no room inside its labels`, func() {
		chart.RadarChart("x", []string{"STRENGTH", "B", "C"}, []float64{1, 2, 3}, chart.RadarChartOptions{Size: 30})
	})
}

func TestHeatmapsShadeByLevel(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.Heatmap("Heat", []string{"A"}, []string{"X", "Y"}, [][]float64{{0, 10}}, chart.HeatmapOptions{})
		chart.CalendarHeatmap("Raids", pixel.Fixed(2026), func(d time.Time) int {
			if d.Month() == time.January {
				return 4
			}
			return 0
		}, chart.CalendarHeatmapOptions{})
	})
	img := tt.Dots()
	r := tt.Find("Heat")
	ox, oy := int(r.X)/2, int(r.Y)/2
	// Labels take six dots left, eight on top.
	low, high := img.Count(ox+6, oy+8, 9, 9, pixel.Bad), img.Count(ox+16, oy+8, 9, 9, pixel.Bad)
	if low != 0 || high != 81 {
		t.Fatalf("cells of 0 and 10 hold %d and %d Bad dots", low, high)
	}
	cal := tt.Find("Raids 2026")
	cx, cy := int(cal.X)/2, int(cal.Y)/2
	if jan, jun := img.Count(cx, cy, 16, 28, pixel.Good), img.Count(cx+100, cy, 16, 28, pixel.Good); jan == 0 || jun != 0 {
		t.Fatalf("January lit %d dots, June %d", jan, jun)
	}
	panics(t, `chart: CalendarHeatmap level 5 outside 0–4`, func() {
		chart.CalendarHeatmap("x", pixel.Fixed(2026), func(time.Time) int { return 5 }, chart.CalendarHeatmapOptions{})
	})
}

func TestTreemapAreasFollowValues(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.Treemap("Bag", []chart.Slice{{Name: "a", Value: 1, Slot: pixel.Info}, {Name: "b", Value: 3, Slot: pixel.Warn}}, chart.TreemapOptions{})
	})
	img := tt.Dots()
	a, b := img.Count(0, 0, 160, 80, pixel.Info), img.Count(0, 0, 160, 80, pixel.Warn)
	if b < 3*a-200 || b > 3*a+200 {
		t.Fatalf("treemap dots %d and %d for 1:3", a, b)
	}
	img.Keep()
}

func TestBulletFunnelCandlesBoxes(t *testing.T) {
	tt := open(t, 400, 400, func() {
		chart.BulletChart("Goal", 60, 80, []float64{50, 100}, chart.BulletChartOptions{Width: 100})
		chart.Funnel("Sales", []chart.Slice{{Name: "SEEN", Value: 100, Slot: pixel.Info}, {Name: "BOUGHT", Value: 25, Slot: pixel.Info}}, chart.FunnelOptions{Width: 100})
		chart.Candlestick("Gold", []chart.Candle{{Label: "A", Open: 10, High: 20, Low: 5, Close: 15}, {Label: "B", Open: 15, High: 16, Low: 2, Close: 4}}, chart.CandlestickOptions{})
	})
	img := tt.Dots()
	if bar := img.Count(0, 7, 100, 1, pixel.Ink); bar < 58 || bar > 62 {
		t.Fatalf("a 60 of 100 bar is %d dots", bar)
	}
	if mark := img.At(79, 7); mark != pixel.Accent {
		t.Fatalf("no target mark at 80: %v", mark)
	}
	f := tt.Find("Sales")
	fy := int(f.Y) / 2
	if top, bottom := img.Count(0, fy+2, 100, 1, pixel.Info), img.Count(0, fy+18, 100, 1, pixel.Info); top < 3*bottom {
		t.Fatalf("funnel rows %d and %d dots", top, bottom)
	}
	cs := tt.Find("Gold")
	cx, cy := int(cs.X)/2, int(cs.Y)/2
	if img.Count(cx, cy, 80, 80, pixel.Good) == 0 || img.Count(cx+80, cy, 80, 80, pixel.Bad) == 0 {
		t.Fatal("candles are not inked by direction")
	}
	img.Keep()
	panics(t, `chart: candle "" has open 1 and close 3 outside 0–2`, func() {
		chart.Candlestick("x", []chart.Candle{{Open: 1, High: 2, Low: 0, Close: 3}}, chart.CandlestickOptions{})
	})
}

func TestBoxPlotMedianAndWhiskers(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.BoxPlot("Rolls", []chart.Series{{Name: "D6", Values: []float64{1, 2, 3, 4, 5, 6, 7}}}, chart.BoxPlotOptions{})
	})
	img := tt.Dots()
	if img.Count(0, 0, 160, 80, pixel.Accent) == 0 || img.Count(0, 0, 160, 80, pixel.Edge) < 40 {
		t.Fatal("no box or no whiskers")
	}
	img.Keep()
}

func TestScatterAndBubblesPlacePoints(t *testing.T) {
	tt := open(t, 400, 400, func() {
		chart.ScatterPlot("Hits", []chart.Point{{X: 1, Y: 1}, {X: 5, Y: 5}, {X: 9, Y: 9}}, chart.ScatterPlotOptions{Slot: pixel.Magic})
		chart.BubbleChart("Towns", []chart.Point{{X: 0, Y: 5, Size: 1}, {X: 10, Y: 5, Size: 4}}, chart.BubbleChartOptions{Slot: pixel.Info})
	})
	img := tt.Dots()
	if n := img.Count(0, 0, 160, 80, pixel.Magic); n != 12 {
		t.Fatalf("three points drew %d dots", n)
	}
	// Each point sits up and right of the one before.
	var xs, ys []int
	for y := range 80 {
		for x := range 160 {
			if img.At(x, y) == pixel.Magic && (len(xs) == 0 || abs(xs[len(xs)-1]-x) > 2) {
				xs, ys = append(xs, x), append(ys, y)
			}
		}
	}
	if len(xs) != 3 || !(xs[0] > xs[1] && xs[1] > xs[2] && ys[0] < ys[1] && ys[1] < ys[2]) {
		t.Fatalf("points at x %v, y %v", xs, ys)
	}
	small, big := img.Count(0, 80, 80, 80, pixel.Info), img.Count(80, 80, 80, 80, pixel.Info)
	// Area follows size: 2–4× the dots for 4× the size.
	if small == 0 || big < 2*small || big > 4*small {
		t.Fatalf("bubbles of size 1 and 4 hold %d and %d dots", small, big)
	}
	img.Keep()
	panics(t, `chart: bubble size -1 is not a size`, func() {
		chart.BubbleChart("x", []chart.Point{{Size: -1}}, chart.BubbleChartOptions{})
	})
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func TestPyramidAndWinLoss(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.Pyramid("Party", []string{"KIDS"}, chart.Series{Name: "BOYS", Values: []float64{10}, Slot: pixel.Info},
			chart.Series{Name: "GIRLS", Values: []float64{5}, Slot: pixel.Warn}, chart.PyramidOptions{Width: 100})
		chart.WinLoss("Season", []int{1, -1, 0}, chart.WinLossOptions{})
	})
	img := tt.Dots()
	left, right := img.Count(0, 20, 50, 4, pixel.Info), img.Count(50, 20, 50, 4, pixel.Warn)
	if left == 0 || right == 0 || left < 2*right-8 {
		t.Fatalf("pyramid bars %d and %d for 10 and 5", left, right)
	}
	w := tt.Find("Season")
	wx, wy := int(w.X)/2, int(w.Y)/2
	if img.At(wx+1, wy+4) != pixel.Good || img.At(wx+6, wy+11) != pixel.Bad || img.At(wx+11, wy+8) != pixel.Faint {
		t.Fatal("win, loss and draw blocks are misplaced")
	}
	panics(t, `chart: WinLoss result 2 is not -1, 0 or 1`, func() { chart.WinLoss("x", []int{2}, chart.WinLossOptions{}) })
}

func TestAxisMarksTicksOrLabels(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.Axis(chart.AxisOptions{})
		chart.Axis(chart.AxisOptions{Labels: []string{"LOW", "HIGH"}, Vertical: true, Length: 40})
		chart.Axis(chart.AxisOptions{Max: 250})
	})
	if !tt.HasText("0–100") || !tt.HasText("LOW–HIGH") || !tt.HasText("0–250") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Dots().Keep()
	panics(t, `chart: Axis needs two marks or more`, func() { chart.Axis(chart.AxisOptions{Labels: []string{"A"}}) })
}
