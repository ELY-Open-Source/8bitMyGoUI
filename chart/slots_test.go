package chart_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

const bad = pixel.Slots

func TestSlotsOutsideThePalettePanicInTheBody(t *testing.T) {
	four := []float64{1, 2, 3, 4}
	series := []chart.Series{hp[0], {ID: "bad", Name: "Bad", Values: four, Slot: bad}}
	slices := []chart.Slice{{Name: "A", Value: 3}, {Name: "B", Value: 1, Slot: bad}}
	points := []chart.Point{{X: 1, Y: 1, Size: 1}, {X: 9, Y: 9, Size: 4}}
	heat := func(o chart.HeatmapOptions) { chart.Heatmap("x", []string{"A"}, []string{"X"}, [][]float64{{1}}, o) }
	for _, c := range []struct {
		name string
		view func()
	}{
		{"AreaChart", func() { chart.AreaChart("x", days, four, chart.AreaChartOptions{Slot: bad}) }},
		{"BarChart", func() { chart.BarChart("x", days, four, chart.BarChartOptions{Slot: bad}) }},
		{"BoxPlot", func() { chart.BoxPlot("x", series, chart.BoxPlotOptions{}) }},
		{"BubbleChart", func() { chart.BubbleChart("x", points, chart.BubbleChartOptions{Slot: bad}) }},
		{"CalendarHeatmap", func() {
			chart.CalendarHeatmap("x", pixel.Fixed(2026), func(time.Time) int { return 0 }, chart.CalendarHeatmapOptions{Slot: bad})
		}},
		{"Crosshair", func() { chart.Crosshair("x", days, series, chart.CrosshairOptions{}) }},
		{"DonutChart", func() { chart.DonutChart("x", slices, chart.DonutChartOptions{}) }},
		{"Funnel", func() { chart.Funnel("x", slices, chart.FunnelOptions{}) }},
		{"Heatmap", func() { heat(chart.HeatmapOptions{Low: bad}) }},
		{"Heatmap", func() { heat(chart.HeatmapOptions{High: bad}) }},
		{"Histogram", func() { chart.Histogram("x", four, chart.HistogramOptions{Slot: bad}) }},
		{"HorizontalBar", func() { chart.HorizontalBar("x", days, four, chart.HorizontalBarOptions{Slot: bad}) }},
		{"Legend", func() { chart.Legend("x", series, ui.NewSet[string]()) }},
		{"LineChart", func() { chart.LineChart("x", days, series, chart.LineChartOptions{}) }},
		{"PieChart", func() { chart.PieChart("x", slices, chart.PieChartOptions{}) }},
		{"PolarArea", func() { chart.PolarArea("x", slices, chart.PolarAreaOptions{}) }},
		{"ProgressRing", func() { chart.ProgressRing("x", 0.5, chart.ProgressRingOptions{Slot: bad}) }},
		{"Pyramid", func() { chart.Pyramid("x", days, series[0], series[1], chart.PyramidOptions{}) }},
		{"Pyramid", func() { chart.Pyramid("x", days, series[1], series[0], chart.PyramidOptions{}) }},
		{"RadarChart", func() { chart.RadarChart("x", days, four, chart.RadarChartOptions{Slot: bad}) }},
		{"ScatterPlot", func() { chart.ScatterPlot("x", points, chart.ScatterPlotOptions{Slot: bad}) }},
		{"Sparkline", func() { chart.Sparkline("x", four, chart.SparklineOptions{Slot: bad}) }},
		{"StackedBar", func() { chart.StackedBar("x", days, series, chart.StackedBarOptions{}) }},
		{"StepChart", func() { chart.StepChart("x", days, four, chart.StepChartOptions{Slot: bad}) }},
		{"Treemap", func() { chart.Treemap("x", slices, chart.TreemapOptions{}) }},
	} {
		panics(t, fmt.Sprintf(`chart: %s "x" invalid slot 16 (0 to 15)`, c.name), c.view)
	}
}

func TestLineChartChecksLaterSlots(t *testing.T) {
	series := ui.NewSignalFunc(hp, nil)
	open(t, 400, 200, func() { chart.LineChart("x", days, series, chart.LineChartOptions{}) })
	uitest.MustPanic(t, `chart: LineChart "x" invalid slot 16 (0 to 15)`, func() {
		series.Set([]chart.Series{{Name: "Bad", Values: []float64{1, 2, 3, 4}, Slot: bad}})
	})
}

func TestDataWithoutSlotsTakesColorsInTurn(t *testing.T) {
	turns := []pixel.Slot{pixel.Accent, pixel.Info, pixel.Good}
	for name, view := range map[string]func(series []chart.Series, slices []chart.Slice){
		"BoxPlot":    func(s []chart.Series, _ []chart.Slice) { chart.BoxPlot("x", s, chart.BoxPlotOptions{}) },
		"Crosshair":  func(s []chart.Series, _ []chart.Slice) { chart.Crosshair("x", days, s, chart.CrosshairOptions{}) },
		"DonutChart": func(_ []chart.Series, s []chart.Slice) { chart.DonutChart("x", s, chart.DonutChartOptions{}) },
		"Funnel":     func(_ []chart.Series, s []chart.Slice) { chart.Funnel("x", s, chart.FunnelOptions{}) },
		"Legend":     func(s []chart.Series, _ []chart.Slice) { chart.Legend("x", s, ui.NewSet[string]()) },
		"LineChart":  func(s []chart.Series, _ []chart.Slice) { chart.LineChart("x", days, s, chart.LineChartOptions{}) },
		"PieChart":   func(_ []chart.Series, s []chart.Slice) { chart.PieChart("x", s, chart.PieChartOptions{}) },
		"PolarArea":  func(_ []chart.Series, s []chart.Slice) { chart.PolarArea("x", s, chart.PolarAreaOptions{}) },
		// The right side comes first in turn.
		"Pyramid":    func(s []chart.Series, _ []chart.Slice) { chart.Pyramid("x", days, s[1], s[0], chart.PyramidOptions{}) },
		"StackedBar": func(s []chart.Series, _ []chart.Slice) { chart.StackedBar("x", days, s, chart.StackedBarOptions{}) },
		"Treemap":    func(_ []chart.Series, s []chart.Slice) { chart.Treemap("x", s, chart.TreemapOptions{}) },
	} {
		shot := func(slots []pixel.Slot) []byte {
			var series []chart.Series
			var slices []chart.Slice
			for i, slot := range slots {
				id, v := string(rune('A'+i)), float64(9-3*i)
				series = append(series, chart.Series{ID: id, Name: id, Values: []float64{v, 1, v, 2}, Slot: slot})
				slices = append(slices, chart.Slice{Name: id, Value: v, Slot: slot})
			}
			tt := open(t, 400, 200, func() { view(series, slices) })
			tt.MoveTo(ui.Point{X: 120, Y: 60})
			return tt.Image().Pix
		}
		if !bytes.Equal(shot(make([]pixel.Slot, len(turns))), shot(turns)) {
			t.Errorf("%s: data without slots is not colored %v", name, turns)
		}
	}
}
