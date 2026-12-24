package chart_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var hp = []chart.Series{{ID: "hp", Name: "HP", Values: []float64{10, 30, 20, 40}, Slot: pixel.Good}, {ID: "mp", Name: "MP", Values: []float64{5, 5, 15, 10}, Slot: pixel.Info}}

func TestLineChartJoinsAndMarksPoints(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.LineChart("Stats", days, hp, chart.LineChartOptions{})
	})
	img := tt.Dots()
	good, info := img.Count(0, 0, 160, 80, pixel.Good), img.Count(0, 0, 160, 80, pixel.Info)
	if good < 100 || info < 100 {
		t.Fatalf("line dots: HP %d, MP %d", good, info)
	}
	// One-dot lines leave whole 3×3 blocks only at the markers.
	if hb, mb := blocks(img, pixel.Good), blocks(img, pixel.Info); hb != 4 || mb != 4 {
		t.Fatalf("markers: HP %d, MP %d", hb, mb)
	}
	img.Keep()
	panics(t, `chart: series "a" has 1 values for 4 labels`, func() {
		chart.LineChart("x", days, []chart.Series{{Name: "a", Values: []float64{1}}}, chart.LineChartOptions{})
	})
}

func TestAreaChartDithersBelowTheLine(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.AreaChart("Gold", days, []float64{20, 20, 20, 20}, chart.AreaChartOptions{Slot: pixel.Warn})
	})
	img := tt.Dots()
	// Under a flat line, the area mixes Warn and ground.
	lit, ground := img.Count(60, 50, 40, 10, pixel.Warn), img.Count(60, 50, 40, 10, pixel.Back)
	if lit == 0 || ground == 0 {
		t.Fatalf("area under the line: %d Warn, %d ground", lit, ground)
	}
	img.Keep()
}

func TestAreaChartFillsBelowZeroToo(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.AreaChart("Debt", days, []float64{-20, -20, -20, -20}, chart.AreaChartOptions{Slot: pixel.Bad})
	})
	img := tt.Dots()
	// Zero tops the plot; the area hangs below it.
	lit, ground := img.Count(60, 10, 40, 10, pixel.Bad), img.Count(60, 10, 40, 10, pixel.Back)
	if lit == 0 || ground == 0 {
		t.Fatalf("area above the line: %d Bad, %d ground", lit, ground)
	}
}

func TestStepChartHoldsThenSteps(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.StepChart("Level", days, []float64{1, 1, 3, 3}, chart.StepChartOptions{Slot: pixel.Magic})
	})
	img := tt.Dots()
	// A flat run of a whole share holds one row.
	rows := map[int]bool{}
	for x := 20; x < 40; x++ {
		for y := range 80 {
			if img.At(x, y) == pixel.Magic {
				rows[y] = true
			}
		}
	}
	if len(rows) != 1 {
		t.Fatalf("the first hold spans rows %v", rows)
	}
}

func TestSparklineMarksItsEnd(t *testing.T) {
	tt := open(t, 200, 60, func() {
		chart.Sparkline("Ping", []float64{3, 9, 4, 12}, chart.SparklineOptions{Slot: pixel.Info})
	})
	img := tt.Dots()
	if img.Count(0, 0, 48, 16, pixel.Info) < 30 || img.Count(44, 0, 4, 16, pixel.Accent) == 0 {
		t.Fatal("no line, or no mark at its end")
	}
	panics(t, `chart: Sparkline needs two values or more`, func() { chart.Sparkline("x", []float64{1}, chart.SparklineOptions{}) })
}

func TestCrosshairCrossesOnHover(t *testing.T) {
	tt := open(t, 400, 200, func() {
		chart.Crosshair("Stats", days, hp, chart.CrosshairOptions{})
	})
	if n := tt.Dots().Count(0, 0, 160, 80, pixel.Lit); n != 0 {
		t.Fatal("a readout shows before hover")
	}
	tt.MoveTo(ui.Point{X: 2 * 90, Y: 2 * 30})
	img := tt.Dots()
	if img.Count(0, 0, 160, 80, pixel.Lit) == 0 || img.Count(0, 30, 160, 1, pixel.Ink) < 20 {
		t.Fatal("hover drew no crosshair or readout")
	}
	img.Keep()
}

// blocks counts 3×3 squares of s on a 160×80 chart.
func blocks(img uitest.Dots, s pixel.Slot) int {
	n := 0
	for y := range 78 {
		for x := range 158 {
			if img.Count(x, y, 3, 3, s) == 9 {
				n++
			}
		}
	}
	return n
}
