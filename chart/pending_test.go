package chart_test

import (
	"bytes"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// waited counts the cases that ran.
var waited int

// waits opens build on a pending value; then v lands.
func waits[T any](t *testing.T, name string, v T, build func(a *ui.Async[T])) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		waited++
		show := func(landed bool) (*uitest.Window, *ui.AsyncSource[T]) {
			var source *ui.AsyncSource[T]
			w := open(t, 700, 200, func() {
				ui.Row().Children(func() {
					var a *ui.Async[T]
					a, source = ui.NewAsyncSource[T]()
					if landed {
						source.Resolve(v)
					}
					build(a)
					ui.Box().Label("next").Style(s.Size(4))
				})
			})
			return w, source
		}
		blank := open(t, 700, 200, func() {}).Image().Pix
		live, source := show(false)
		want, _ := show(true)
		if !bytes.Equal(live.Image().Pix, blank) {
			t.Error("pending, it draws")
		}
		if bytes.Equal(want.Image().Pix, blank) {
			t.Fatal("with its value it draws nothing: the test shows nothing")
		}
		source.Resolve(v)
		live.Frame()
		if !bytes.Equal(live.Image().Pix, want.Image().Pix) {
			t.Error("landed, it looks unlike one made with the value")
		}
		if got, want := live.Find("next"), want.Find("next"); got != want {
			t.Errorf("landed, its neighbor is at %v, want %v", got, want)
		}
		if got, want := told(live), told(want); !slices.Equal(got, want) {
			t.Errorf("landed, it tells %q, want %q", got, want)
		}
	})
}

// told is what assistive technology hears.
func told(w *uitest.Window) []string {
	var out []string
	for _, a := range w.AccessAll() {
		out = append(out, a.Name+": "+a.Description)
	}
	return out
}

func TestAPendingValueDrawsNothing(t *testing.T) {
	waited = 0
	stats := []float64{1, 2, 3, 4}
	waits(t, "radar", stats, func(a *ui.Async[[]float64]) { chart.RadarChart("x", days, a, chart.RadarChartOptions{}) })
	waits(t, "radar by a func", stats, func(a *ui.Async[[]float64]) { chart.RadarChart("x", days, a.Get, chart.RadarChartOptions{}) })
	waits(t, "histogram", stats, func(a *ui.Async[[]float64]) { chart.Histogram("x", a, chart.HistogramOptions{}) })
	waits(t, "spectrum", []float64{0.2, 1}, func(a *ui.Async[[]float64]) { chart.SpectrumBars("x", a, chart.SpectrumBarsOptions{}) })
	waits(t, "lines", hp, func(a *ui.Async[[]chart.Series]) { chart.LineChart("x", days, a, chart.LineChartOptions{}) })
	waits(t, "wins", []int{1, -1, 0}, func(a *ui.Async[[]int]) { chart.WinLoss("x", a, chart.WinLossOptions{}) })
	waits(t, "gauge", 40.0, func(a *ui.Async[float64]) { chart.Gauge("x", a, chart.GaugeOptions{}) })
	waits(t, "ring", 0.25, func(a *ui.Async[float64]) { chart.ProgressRing("x", a, chart.ProgressRingOptions{}) })
	waits(t, "year", 2028, func(a *ui.Async[int]) {
		chart.CalendarHeatmap("x", a.Get, func(time.Time) int { return 2 }, chart.CalendarHeatmapOptions{})
	})
	waits(t, "level", 3, func(a *ui.Async[int]) {
		chart.CalendarHeatmap("x", pixel.Fixed(2026), func(time.Time) int { return a.Get() }, chart.CalendarHeatmapOptions{})
	})
	for name, view := range fixed() {
		waits(t, name+" under a palette", pixel.WinterNight, func(a *ui.Async[*pixel.Palette]) {
			pixel.Scope(pixel.Settings{Palette: a.Get}, view)
		})
	}
	if waited == 0 {
		t.Error("no case ran")
	}
}
