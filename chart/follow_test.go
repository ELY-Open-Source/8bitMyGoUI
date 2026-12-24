package chart_test

import (
	"bytes"
	"cmp"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// changing is a chart whose data changes while it shows.
type changing struct {
	name      string
	role      ui.AccessRole
	one, two  string
	view      func()
	other     func()
	set, bad  func()
	complaint string
	// renamed is its name once changed; empty keeps name.
	renamed string
}

func number(name string, role ui.AccessRole, one, two, bad float64, told [2]string, complaint string, view func(v *ui.Signal[float64])) changing {
	v := ui.NewSignal(one)
	return changing{name, role, told[0], told[1], func() { view(v) }, func() { view(ui.NewSignal(two)) },
		func() { v.Set(two) }, func() { v.Set(bad) }, complaint, ""}
}

func numbers[T any](name string, one, two, bad []T, told [2]string, complaint string, view func(v *ui.Signal[[]T])) changing {
	v := ui.NewSignalFunc(one, nil)
	return changing{name, ui.RoleImage, told[0], told[1], func() { view(v) }, func() { view(ui.NewSignalFunc(two, nil)) },
		func() { v.Set(two) }, func() { v.Set(bad) }, complaint, ""}
}

func followers() []changing {
	year := ui.NewSignal(2026)
	calendar := func(year func() int) {
		chart.CalendarHeatmap("Play", year, func(d time.Time) int { return d.Year() - 2024 }, chart.CalendarHeatmapOptions{})
	}
	return []changing{
		numbers("Hero", []float64{1, 2, 3}, []float64{3, 1, 9}, []float64{1, 2}, [2]string{"STR 1, DEX 2, INT 3", "STR 3, DEX 1, INT 9"},
			"chart: RadarChart has 3 axes for 2 values", func(v *ui.Signal[[]float64]) {
				chart.RadarChart("Hero", []string{"STR", "DEX", "INT"}, v, chart.RadarChartOptions{})
			}),
		numbers("Rolls", []float64{1, 9}, []float64{1, 9, 9}, nil, [2]string{"0 1, 5 1", "0 1, 5 2"},
			"chart: Histogram has no values", func(v *ui.Signal[[]float64]) {
				chart.Histogram("Rolls", v, chart.HistogramOptions{Bins: 2})
			}),
		numbers("Run", hp, hp[:1], []chart.Series{{Name: "a", Values: []float64{1}}},
			[2]string{"HP: MON 10, TUE 30, WED 20, THU 40; MP: MON 5, TUE 5, WED 15, THU 10", "HP: MON 10, TUE 30, WED 20, THU 40"},
			`chart: series "a" has 1 values for 4 labels`, func(v *ui.Signal[[]chart.Series]) {
				chart.LineChart("Run", days, v, chart.LineChartOptions{})
			}),
		numbers("EQ", []float64{0.2, 0.5}, []float64{0.4, 0.5, 1}, []float64{2}, [2]string{"0.2, 0.5", "0.4, 0.5, 1"},
			"chart: SpectrumBars level 2 outside 0–1", func(v *ui.Signal[[]float64]) {
				chart.SpectrumBars("EQ", v, chart.SpectrumBarsOptions{})
			}),
		numbers("Season", []int{1, -1}, []int{1, -1, 0}, []int{3}, [2]string{"1-1-0: 1, -1", "1-1-1: 1, -1, 0"},
			"chart: WinLoss result 3 is not -1, 0 or 1", func(v *ui.Signal[[]int]) {
				chart.WinLoss("Season", v, chart.WinLossOptions{})
			}),
		number("Speed", ui.RoleMeter, 40, 90, 101, [2]string{"40", "90"},
			"chart: Gauge value 101 outside 0–100", func(v *ui.Signal[float64]) {
				chart.Gauge("Speed", v, chart.GaugeOptions{})
			}),
		number("Load", ui.RoleProgress, 0.25, 0.75, 2, [2]string{"25%", "75%"},
			"chart: ProgressRing value 2 outside 0–1", func(v *ui.Signal[float64]) {
				chart.ProgressRing("Load", v, chart.ProgressRingOptions{})
			}),
		{"Play 2026", ui.RoleImage,
			"JAN 62, FEB 56, MAR 62, APR 60, MAY 62, JUN 60, JUL 62, AUG 62, SEP 60, OCT 62, NOV 60, DEC 62",
			"JAN 124, FEB 116, MAR 124, APR 120, MAY 124, JUN 120, JUL 124, AUG 124, SEP 120, OCT 124, NOV 120, DEC 124",
			func() { calendar(year.Get) }, func() { calendar(pixel.Fixed(2028)) },
			func() { year.Set(2028) }, func() { year.Set(2029) }, "chart: CalendarHeatmap level 5 outside 0–4", "Play 2028"},
	}
}

// steady are charts whose change keeps their size.
func steady() []changing {
	level := ui.NewSignal(0)
	calendar := func(level func() int) {
		chart.CalendarHeatmap("Raids", pixel.Fixed(2026), func(time.Time) int { return level() }, chart.CalendarHeatmapOptions{})
	}
	return []changing{
		numbers("Streak", []int{1, 1}, []int{-1, -1}, []int{3}, [2]string{"2-0-0: 1, 1", "0-2-0: -1, -1"},
			"chart: WinLoss result 3 is not -1, 0 or 1", func(v *ui.Signal[[]int]) {
				chart.WinLoss("Streak", v, chart.WinLossOptions{})
			}),
		{"Raids 2026", ui.RoleImage,
			"JAN 0, FEB 0, MAR 0, APR 0, MAY 0, JUN 0, JUL 0, AUG 0, SEP 0, OCT 0, NOV 0, DEC 0",
			"JAN 124, FEB 112, MAR 124, APR 120, MAY 124, JUN 120, JUL 124, AUG 124, SEP 120, OCT 124, NOV 120, DEC 124",
			func() { calendar(level.Get) }, func() { calendar(pixel.Fixed(4)) },
			func() { level.Set(4) }, func() { level.Set(5) }, "chart: CalendarHeatmap level 5 outside 0–4", ""},
	}
}

func TestChartsShowAnOutsideChange(t *testing.T) {
	for _, c := range append(followers(), steady()...) {
		beside := func(view func()) func() {
			return func() {
				ui.Row().Children(func() {
					view()
					// What follows the chart shows a width gone stale.
					ui.Box().Label("next").Style(s.Size(4, 4))
				})
			}
		}
		tt := open(t, 700, 200, beside(c.view))
		told := func(name, want string) {
			t.Helper()
			a, ok := tt.AccessByRole(c.role, name)
			if !ok || a.Description != want {
				t.Errorf("%s: described as %q (%v), want %q", c.name, a.Description, ok, want)
			}
		}
		before := bytes.Clone(tt.Image().Pix)
		told(c.name, c.one)
		c.set()
		tt.Frame()
		told(cmp.Or(c.renamed, c.name), c.two)
		tt.Dots().Keep()
		fresh := open(t, 700, 200, beside(c.other))
		if after := tt.Image().Pix; bytes.Equal(before, after) || !bytes.Equal(after, fresh.Image().Pix) {
			t.Errorf("%s: the picture does not follow its data", c.name)
		}
		if got, want := tt.Find("next"), fresh.Find("next"); got != want {
			t.Errorf("%s: its neighbor sits at %v, want %v", c.name, got, want)
		}
		uitest.MustPanic(t, c.complaint, c.bad)
	}
}

// fixed shows each chart whose data is read once.
func fixed() map[string]func() {
	slices := []chart.Slice{{Name: "A", Value: 3}, {Name: "B", Value: 1}}
	points := []chart.Point{{X: 1, Y: 1, Size: 1}, {X: 9, Y: 9, Size: 4}}
	return map[string]func(){
		"AreaChart": func() { chart.AreaChart("x", days, []float64{1, 2, 3, 4}, chart.AreaChartOptions{}) },
		"Axis":      func() { chart.Axis(chart.AxisOptions{}) },
		"BarChart":  func() { chart.BarChart("x", days, []float64{1, 2, 3, 4}, chart.BarChartOptions{}) },
		"BoxPlot":   func() { chart.BoxPlot("x", hp, chart.BoxPlotOptions{}) },
		"Bubble":    func() { chart.BubbleChart("x", points, chart.BubbleChartOptions{}) },
		"Bullet":    func() { chart.BulletChart("x", 60, 80, []float64{50, 100}, chart.BulletChartOptions{}) },
		"Candles":   func() { chart.Candlestick("x", []chart.Candle{{"A", 1, 4, 0, 3}}, chart.CandlestickOptions{}) },
		"Crosshair": func() { chart.Crosshair("x", days, hp, chart.CrosshairOptions{}) },
		"Donut":     func() { chart.DonutChart("x", slices, chart.DonutChartOptions{}) },
		"Funnel":    func() { chart.Funnel("x", slices, chart.FunnelOptions{}) },
		"Heatmap": func() {
			chart.Heatmap("x", []string{"A"}, []string{"X", "Y"}, [][]float64{{0, 9}}, chart.HeatmapOptions{})
		},
		"Horizontal": func() { chart.HorizontalBar("x", days, []float64{1, 2, 3, 4}, chart.HorizontalBarOptions{}) },
		"Legend":     func() { chart.Legend("x", hp, ui.NewSet("mp")) },
		"Pie":        func() { chart.PieChart("x", slices, chart.PieChartOptions{}) },
		"Polar":      func() { chart.PolarArea("x", slices, chart.PolarAreaOptions{}) },
		"Pyramid":    func() { chart.Pyramid("x", days, hp[0], hp[1], chart.PyramidOptions{}) },
		"Scatter":    func() { chart.ScatterPlot("x", points, chart.ScatterPlotOptions{}) },
		"Sparkline":  func() { chart.Sparkline("x", []float64{1, 3, 2}, chart.SparklineOptions{}) },
		"StackedBar": func() { chart.StackedBar("x", days, hp, chart.StackedBarOptions{}) },
		"StepChart":  func() { chart.StepChart("x", days, []float64{1, 2, 3, 4}, chart.StepChartOptions{}) },
		"Treemap":    func() { chart.Treemap("x", slices, chart.TreemapOptions{}) },
		"Waterfall":  func() { chart.Waterfall("x", days, []float64{3, -1, 2, -2}, chart.WaterfallOptions{}) },
	}
}

func TestChartsFollowAScopesPalette(t *testing.T) {
	views := fixed()
	for _, c := range followers() {
		views[c.name] = c.view
	}
	if len(views) != 30 {
		t.Fatalf("%d charts of 30", len(views))
	}
	for name, view := range views {
		scoped := func(p *ui.Signal[*pixel.Palette]) *uitest.Window {
			return open(t, 700, 200, func() { pixel.Scope(pixel.Settings{Palette: p.Get}, view) })
		}
		pal := ui.NewSignal(pixel.SummerDay)
		tt := scoped(pal)
		uitest.Set(tt, pal, pixel.WinterNight)
		if !bytes.Equal(tt.Image().Pix, scoped(ui.NewSignal(pixel.WinterNight)).Image().Pix) {
			t.Errorf("%s keeps the old palette", name)
		}
	}
}

func TestReadoutsFollowThePointer(t *testing.T) {
	for name, view := range map[string]func(){
		"BarChart":  func() { chart.BarChart("x", days, []float64{1, 2, 3, 4}, chart.BarChartOptions{}) },
		"Crosshair": func() { chart.Crosshair("x", days, hp, chart.CrosshairOptions{}) },
	} {
		top := ui.NewSignal(float32(20))
		tt := open(t, 400, 300, func() {
			ui.Column().Children(func() {
				ui.Box().Style(s.Size(20, s.Length(20)), s.Height(top))
				view()
			})
		})
		lit := func() int { return tt.Dots().Count(0, 0, 200, 150, pixel.Lit) }
		tt.MoveTo(ui.Point{X: 160, Y: 80})
		if lit() == 0 {
			t.Fatalf("%s: no readout under the pointer", name)
		}
		// The chart moves; the pointer rests where it was.
		uitest.Set(tt, top, 40)
		tt.Frame()
		moved := bytes.Clone(tt.Image().Pix)
		tt.MoveTo(ui.Point{X: 161, Y: 80})
		tt.MoveTo(ui.Point{X: 160, Y: 80})
		if lit() == 0 || !bytes.Equal(moved, tt.Image().Pix) {
			t.Errorf("%s: the readout is stale after the chart moved", name)
		}
		tt.MoveTo(ui.Point{X: 390, Y: 290})
		if n := lit(); n != 0 {
			t.Errorf("%s: %d readout dots stay as the pointer leaves", name, n)
		}
	}
}

func TestReadoutsReachIntoPadding(t *testing.T) {
	for name, view := range map[string]func(attrs ...s.Attr){
		"BarChart": func(attrs ...s.Attr) {
			chart.BarChart("x", days, []float64{1, 2, 3, 4}, chart.BarChartOptions{}).Style(attrs...)
		},
		"Crosshair": func(attrs ...s.Attr) { chart.Crosshair("x", days, hp, chart.CrosshairOptions{}).Style(attrs...) },
	} {
		plain := open(t, 400, 300, func() { view() })
		padded := open(t, 400, 300, func() { view(s.Padding(40)) })
		for _, x := range []float32{30, 100, 160, 290, 310} {
			plain.MoveTo(ui.Point{X: x, Y: 70})
			padded.MoveTo(ui.Point{X: x, Y: 70})
			if !bytes.Equal(plain.Image().Pix, padded.Image().Pix) {
				t.Errorf("%s: padding moves the readout at %v", name, x)
			}
		}
	}
}

func TestReadoutsFollowAPress(t *testing.T) {
	for name, view := range map[string]func(){
		"BarChart":  func() { chart.BarChart("x", days, []float64{1, 2, 3, 4}, chart.BarChartOptions{}) },
		"Crosshair": func() { chart.Crosshair("x", days, hp, chart.CrosshairOptions{}) },
	} {
		clicks := 0
		tt := open(t, 400, 300, func() { ui.Column().OnClick(func() { clicks++ }).Children(view) })
		shot := func() string { return string(tt.Image().Pix) }
		rest := shot()
		tt.MoveTo(ui.Point{X: 60, Y: 60})
		from := shot()
		tt.Press(ui.Point{X: 60, Y: 60}, 0)
		tt.MoveTo(ui.Point{X: 200, Y: 60})
		pressed := shot()
		tt.Release(ui.Point{X: 200, Y: 60})
		if from == rest || pressed == from || pressed != shot() {
			t.Errorf("%s: the readout does not follow a press", name)
		}
		tt.Press(ui.Point{X: 200, Y: 60}, 0)
		tt.MoveTo(ui.Point{X: 390, Y: 290})
		if shot() != rest {
			t.Errorf("%s: a press outside keeps the readout", name)
		}
		tt.Release(ui.Point{X: 390, Y: 290})
		if tt.ClickAt(ui.Point{X: 60, Y: 60}); clicks != 0 {
			t.Errorf("%s: %d clicks reach what is around", name, clicks)
		}
	}
}

func TestReadoutsOfferNoPress(t *testing.T) {
	for name, view := range map[string]func(){
		"BarChart":  func() { chart.BarChart("", days, []float64{1, 2, 3, 4}, chart.BarChartOptions{}) },
		"Crosshair": func() { chart.Crosshair("", days, hp, chart.CrosshairOptions{}) },
	} {
		tt := open(t, 400, 300, view)
		// MyGo reads a nameless image only if it takes presses.
		if a, ok := tt.AccessByRole(ui.RoleImage, ""); ok {
			t.Errorf("%s: the chart offers a press: %+v", name, a)
		}
	}
}

func TestMissingDataPanicsInTheBody(t *testing.T) {
	var list func() []float64
	var number *ui.Signal[float64]
	never := func(time.Time) int { return 0 }
	for want, view := range map[string]func(){
		`chart: RadarChart "x" requires non-nil values`:     func() { chart.RadarChart("x", days, list, chart.RadarChartOptions{}) },
		`chart: Histogram "x" requires non-nil values`:      func() { chart.Histogram("x", list, chart.HistogramOptions{}) },
		`chart: SpectrumBars "x" requires non-nil levels`:   func() { chart.SpectrumBars("x", list, chart.SpectrumBarsOptions{}) },
		`chart: LineChart "x" requires non-nil series`:      func() { chart.LineChart("x", days, (*ui.Signal[[]chart.Series])(nil), chart.LineChartOptions{}) },
		`chart: WinLoss "x" requires non-nil results`:       func() { chart.WinLoss("x", (*ui.Memo[[]int])(nil), chart.WinLossOptions{}) },
		`chart: Gauge "x" requires non-nil value`:           func() { chart.Gauge("x", number, chart.GaugeOptions{}) },
		`chart: ProgressRing "x" requires non-nil value`:    func() { chart.ProgressRing("x", number, chart.ProgressRingOptions{}) },
		`chart: CalendarHeatmap "x" requires non-nil year`:  func() { chart.CalendarHeatmap("x", nil, never, chart.CalendarHeatmapOptions{}) },
		`chart: CalendarHeatmap "x" requires non-nil level`: func() { chart.CalendarHeatmap("x", pixel.Fixed(2026), nil, chart.CalendarHeatmapOptions{}) },
		`chart: Legend "x" requires non-nil hidden`:         func() { chart.Legend("x", hp, nil) },
		"pixel: For duplicate key hp (keys must be unique)": func() { chart.Legend("x", []chart.Series{hp[0], hp[0]}, ui.NewSet[string]()) },
	} {
		panics(t, want, view)
	}
}
