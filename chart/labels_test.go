package chart_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var zhDays = []string{"周一", "周二", "周三"}

func TestFontLabelsClearTheAxis(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.BarChart("金币", zhDays, []float64{3, 9, 4}, chart.BarChartOptions{})
	})
	img := tt.Dots()
	// With 15-row font labels the axis is row 63.
	if n := img.Count(10, 63, 149, 1, pixel.Edge); n != 149 {
		t.Fatalf("the axis row holds %d Edge dots of 149", n)
	}
	if img.Count(0, 64, 160, 16, pixel.Faint) == 0 || img.Count(11, 3, 148, 60, pixel.Faint) != 0 {
		t.Fatal("labels are not all below the axis")
	}
}

func TestHeatmapAndCrosshairGrowForFontLabels(t *testing.T) {
	tt := open(t, 400, 300, func() {
		chart.Heatmap("热", []string{"周一", "周二"}, []string{"早", "晚上"}, [][]float64{{1, 2}, {3, 4}}, chart.HeatmapOptions{})
		chart.Crosshair("血", zhDays, []chart.Series{{Name: "A", Values: []float64{1, 2, 3}}, {Name: "B", Values: []float64{3, 2, 1}}}, chart.CrosshairOptions{})
	})
	// Rows are 14 dots under a 15-dot label head.
	if r := tt.Find("热"); r.H != 2*(15+2*14) {
		t.Fatalf("heatmap is %v px tall", r.H)
	}
	r := tt.Find("血")
	tt.MoveTo(ui.Point{X: r.X + 2*80, Y: r.Y + 2*30})
	// The readout holds a 14-row label and two 7-row values.
	x, last := int(r.X)/2+95, -1
	top, _ := column(tt.Dots(), x, 150, pixel.Lit)
	for y := range 150 {
		if tt.Dots().At(x, y) == pixel.Lit {
			last = y
		}
	}
	if top < 0 || last-top+1 < 3+14+2*7-2 {
		t.Fatalf("readout spans rows %d–%d", top, last)
	}
}

func TestTreemapSkipsEmptySlices(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.Treemap("Bag", []chart.Slice{{Name: "a", Value: 1, Slot: pixel.Info}, {Name: "none", Slot: pixel.Magic},
			{Name: "b", Value: 3, Slot: pixel.Warn}, {Name: "zero", Slot: pixel.Magic}}, chart.TreemapOptions{})
	})
	img := tt.Dots()
	a, none, b := img.Count(0, 0, 160, 80, pixel.Info), img.Count(0, 0, 160, 80, pixel.Magic), img.Count(0, 0, 160, 80, pixel.Warn)
	if none != 0 || a == 0 || b < 3*a-200 || b > 3*a+200 {
		t.Fatalf("dots: a %d, empty %d, b %d", a, none, b)
	}
}

func TestChartsRejectBadData(t *testing.T) {
	nan := math.NaN()
	for _, c := range []struct {
		want string
		view func()
	}{
		{`chart: Funnel stage "C" has 5; stages must narrow from 9`, func() {
			chart.Funnel("x", []chart.Slice{{Name: "A", Value: 9}, {Name: "B", Value: 3}, {Name: "C", Value: 5}}, chart.FunnelOptions{})
		}},
		{`chart: value NaN cannot be plotted`, func() {
			chart.Funnel("x", []chart.Slice{{Name: "A", Value: nan}}, chart.FunnelOptions{})
		}},
		{`chart: StackedBar has no labels`, func() { chart.StackedBar("x", nil, nil, chart.StackedBarOptions{}) }},
		{`chart: BoxPlot has no groups`, func() { chart.BoxPlot("x", nil, chart.BoxPlotOptions{}) }},
		{`chart: Axis needs Min below Max, or Labels; got 5–5`, func() { chart.Axis(chart.AxisOptions{Min: 5, Max: 5}) }},
		{`chart: value NaN cannot be plotted`, func() { chart.BulletChart("x", nan, 1, []float64{2}, chart.BulletChartOptions{}) }},
		{`chart: bubble size NaN is not a size`, func() {
			chart.BubbleChart("x", []chart.Point{{X: 1, Y: 1, Size: nan}}, chart.BubbleChartOptions{})
		}},
		{`chart: value NaN cannot be plotted`, func() {
			chart.Candlestick("x", []chart.Candle{{Label: "A", Open: nan, High: 2, Low: 0, Close: 1}}, chart.CandlestickOptions{})
		}},
		{`chart: RadarChart values -2–3 outside 0–0`, func() {
			chart.RadarChart("x", []string{"A", "B", "C"}, []float64{1, -2, 3}, chart.RadarChartOptions{})
		}},
		{`chart: value NaN cannot be plotted`, func() {
			chart.RadarChart("x", []string{"A", "B", "C"}, []float64{1, 2, 3}, chart.RadarChartOptions{Max: nan})
		}},
		{`chart: RadarChart values 1–3 outside 0–-1`, func() {
			chart.RadarChart("x", []string{"A", "B", "C"}, []float64{1, 2, 3}, chart.RadarChartOptions{Max: -1})
		}},
		{`chart: a 10×80 chart leaves no room for its plot`, func() {
			chart.BarChart("x", []string{"A"}, []float64{1}, chart.BarChartOptions{Width: 10})
		}},
		{`chart: a 160×20 chart leaves no room inside 8-dot margins`, func() {
			chart.BubbleChart("x", []chart.Point{{Size: 1}}, chart.BubbleChartOptions{Height: 20})
		}},
		{`chart: value +Inf cannot be plotted`, func() {
			chart.Gauge("x", math.Inf(1), chart.GaugeOptions{Max: math.Inf(1)})
		}},
	} {
		panics(t, c.want, c.view)
	}
}

func TestLabelsStayInsideTheChart(t *testing.T) {
	tt := uitest.Open(t, 800, 600, uitest.Options{Locale: pixel.Zh}, func() {
		ui.Column().Children(func() {
			chart.ScatterPlot("Hits", []chart.Point{{X: 100, Y: 1}, {X: 900, Y: 9}}, chart.ScatterPlotOptions{})
			chart.CalendarHeatmap("Days", pixel.Fixed(2026), func(time.Time) int { return 0 }, chart.CalendarHeatmapOptions{})
			chart.BarChart("Days", []string{"A", "WEDNESDAY"}, []float64{1, 2}, chart.BarChartOptions{Width: 60})
		})
	})
	img := tt.Dots()
	if n := img.Count(160, 0, 240, 80, pixel.Faint); n != 0 {
		t.Fatalf("%d scatter label dots past the right edge", n)
	}
	cal := tt.Find("Days 2026")
	// The year spans 53 weeks of 5 dots.
	if n := img.Count(265, int(cal.Y)/2, 135, 20, pixel.Faint); n != 0 {
		t.Fatalf("%d month label dots past the right edge", n)
	}
	bars := tt.Find("Days")
	if n := img.Count(60, int(bars.Y)/2, 340, 80, pixel.Faint); n != 0 {
		t.Fatalf("%d bar label dots past the right edge", n)
	}
}

func TestBulletTargetAtTheEndStaysInside(t *testing.T) {
	tt := open(t, 400, 100, func() {
		ui.Row().Children(func() {
			chart.BulletChart("Goal", 50, 100, []float64{100}, chart.BulletChartOptions{Width: 100})
		})
	})
	if n := tt.Dots().Count(100, 0, 100, 14, pixel.Accent); n != 0 {
		t.Fatalf("%d target dots past the right edge", n)
	}
	if n := tt.Dots().Count(98, 2, 2, 10, pixel.Accent); n != 20 {
		t.Fatalf("the end target holds %d dots of 20", n)
	}
}

func TestTinyRangesKeepTheirShape(t *testing.T) {
	for _, scale := range []float64{1, 1e-5} {
		tt := open(t, 400, 400, func() {
			chart.ScatterPlot("Hits", []chart.Point{{X: 1 * scale, Y: 1 * scale}, {X: 9 * scale, Y: 9 * scale}}, chart.ScatterPlotOptions{Slot: pixel.Magic})
			chart.Histogram("Rolls", []float64{1 * scale, 1 * scale, 1 * scale, 2 * scale, 2 * scale, 9 * scale}, chart.HistogramOptions{Bins: 2, Slot: pixel.Info})
		})
		img := tt.Dots()
		if n := img.Count(0, 0, 160, 80, pixel.Magic); n != 8 {
			t.Fatalf("scale %v: two points drew %d dots", scale, n)
		}
		_, low := column(img, 40, 160, pixel.Info)
		_, high := column(img, 120, 160, pixel.Info)
		if high == 0 || low < 4*high-6 {
			t.Fatalf("scale %v: bins of 5 and 1 stand %d and %d dots", scale, low, high)
		}
	}
}

func TestZeroRadarKeepsItsWeb(t *testing.T) {
	tt := open(t, 200, 200, func() {
		chart.RadarChart("Newbie", []string{"STR", "DEX", "INT", "VIT", "AGI", "LUK"}, make([]float64, 6), chart.RadarChartOptions{})
	})
	if n := tt.Dots().Count(0, 0, 80, 80, pixel.Shade); n < 200 {
		t.Fatalf("the web holds %d dots", n)
	}
}

func TestBubblesStayInsideAShortChart(t *testing.T) {
	tt := open(t, 400, 200, func() {
		ui.Column().Style(s.Padding(pixel.K().D(20))).Children(func() {
			chart.BubbleChart("Towns", []chart.Point{{Size: 1}, {X: 10, Y: 10, Size: 1}}, chart.BubbleChartOptions{Height: 40})
		})
	})
	img := tt.Dots()
	if n := 200*20 - img.Count(0, 0, 200, 20, pixel.Back); n != 0 {
		t.Fatalf("%d bubble dots above the chart", n)
	}
	if n := 20*40 - img.Count(180, 20, 20, 40, pixel.Back); n != 0 {
		t.Fatalf("%d bubble dots right of the chart", n)
	}
}

func TestTinyMagnitudesKeepTheirProportions(t *testing.T) {
	bubbles := map[float64]int{}
	for _, scale := range []float64{1, 1e-12} {
		tt := open(t, 800, 400, func() {
			ui.Row().Children(func() {
				chart.BubbleChart("Towns", []chart.Point{{X: 0, Y: 0, Size: 1 * scale}, {X: 9, Y: 9, Size: 4 * scale}}, chart.BubbleChartOptions{Slot: pixel.Info})
				chart.HorizontalBar("Kills", []string{"A", "B"}, []float64{1 * scale, 2 * scale}, chart.HorizontalBarOptions{Slot: pixel.Warn})
			})
			chart.Pyramid("Ages", []string{"A"}, chart.Series{Name: "L", Values: []float64{1 * scale}, Slot: pixel.Magic},
				chart.Series{Name: "R", Values: []float64{2 * scale}, Slot: pixel.Good}, chart.PyramidOptions{})
			chart.Funnel("Shop", []chart.Slice{{Name: "IN", Value: 4 * scale, Slot: pixel.Bad}, {Name: "OUT", Value: 1 * scale, Slot: pixel.Bad}}, chart.FunnelOptions{})
		})
		img, kills := tt.Dots(), tt.Find("Kills")
		kx, ky := int(kills.X)/2, int(kills.Y)/2
		bubbles[scale] = img.Count(0, 0, 160, 80, pixel.Info)
		// One dot row through each bar gives its length.
		for _, bars := range [][2]int{
			{img.Count(kx, ky+4, 160, 1, pixel.Warn), img.Count(kx, ky+20, 160, 1, pixel.Warn)},
			{img.Count(0, 100, 200, 1, pixel.Magic), img.Count(0, 100, 200, 1, pixel.Good)},
			{img.Count(0, 131, 160, 1, pixel.Bad) * 2, img.Count(0, 115, 160, 1, pixel.Bad)},
		} {
			if bars[0] < 10 || bars[1]-2*bars[0] > 4 || 2*bars[0]-bars[1] > 4 {
				t.Errorf("scale %v: bars %v are not 1:2", scale, bars)
			}
		}
	}
	if bubbles[1] != bubbles[1e-12] || bubbles[1] == 0 {
		t.Fatalf("bubble dots %v", bubbles)
	}
}
