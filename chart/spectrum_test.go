package chart_test

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestSpectrumPeaksFallAndRest(t *testing.T) {
	levels := values(1, 0.5)
	tt := open(t, 200, 100, func() { chart.SpectrumBars("EQ", levels, chart.SpectrumBarsOptions{}) })
	if lit := tt.Dots().Count(0, 0, 5, 30, pixel.Shade); lit != 0 {
		t.Fatalf("a full bar shows %d dark dots", lit)
	}
	// Five idle seconds do not count toward the fall.
	tt.Advance(5 * time.Second)
	uitest.Set(tt, levels, []float64{0, 0.5})
	if top, _ := column(tt.Dots(), 2, 30, pixel.Ink); top != 0 {
		t.Fatalf("at the drop the peak sits at row %d", top)
	}
	tt.Advance(300 * time.Millisecond)
	// After 0.3 s the peak has fallen three blocks.
	if top, _ := column(tt.Dots(), 2, 30, pixel.Ink); top != 9 {
		t.Fatalf("the peak sits at row %d", top)
	}
	tt.SetReduceMotion(true)
	tt.Frame()
	if top, _ := column(tt.Dots(), 2, 30, pixel.Ink); top != -1 {
		t.Fatalf("reduced, the peak still floats at %d", top)
	}
}

func TestSpectrumRestsOnceItsPeaksLand(t *testing.T) {
	levels := values(1)
	tt := open(t, 200, 100, func() { chart.SpectrumBars("EQ", levels, chart.SpectrumBarsOptions{}) })
	uitest.Set(tt, levels, []float64{0})
	if _, waits := tt.NextTimer(); !waits {
		t.Fatal("a falling peak asks for no next frame")
	}
	tt.Advance(2 * time.Second)
	if _, waits := tt.NextTimer(); waits || tt.FrameRequested() {
		t.Fatal("a landed peak still asks for frames")
	}
}

func TestSpectrumPeaksFallInWholeFrames(t *testing.T) {
	levels := values(1)
	tt := open(t, 200, 700, func() { chart.SpectrumBars("Peaks", levels, chart.SpectrumBarsOptions{Segments: 100}) })
	uitest.Set(tt, levels, []float64{0})
	seen := map[string]bool{}
	from := tt.Now()
	for range 5 {
		seen[string(tt.Image().Pix)] = true
		tt.Frame()
	}
	// S5: 64 ms holds two pictures at most.
	if d := tt.Now().Sub(from); len(seen) > 2 || d < 60*time.Millisecond {
		t.Fatalf("%d pictures in %v", len(seen), d)
	}
	for range 15 {
		seen[string(tt.Image().Pix)] = true
		tt.Frame()
	}
	if len(seen) < 4 {
		t.Fatalf("%d pictures in a third of a second", len(seen))
	}
}
