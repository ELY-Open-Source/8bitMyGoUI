package chart

import (
	"slices"
	"testing"
	"time"
)

func TestSpectrumPeaksStayWhenTheClockStepsBack(t *testing.T) {
	now := time.Date(2026, 10, 12, 9, 0, 0, 0, time.UTC)
	var pk peaks
	pk.fall([]float64{1}, now, false)
	pk.fall([]float64{0}, now, false)
	pk.fall([]float64{0}, now.Add(200*time.Millisecond), false)
	before := slices.Clone(pk.at)
	if before[0] <= 0 || before[0] >= 1 {
		t.Fatalf("after 0.2 s the peak is at %v", before[0])
	}
	// A peak flung an hour high would leave the box.
	pk.fall([]float64{0}, now.Add(200*time.Millisecond-time.Hour), false)
	if !slices.Equal(before, pk.at) {
		t.Fatalf("the peak moved from %v to %v as the clock stepped back", before, pk.at)
	}
}

func TestSpectrumPeaksDrawnTwiceFallOnce(t *testing.T) {
	now := time.Date(2026, 10, 12, 9, 0, 0, 0, time.UTC)
	var pk peaks
	pk.fall([]float64{1}, now, false)
	pk.fall([]float64{0}, now, false)
	pk.fall([]float64{0}, now.Add(200*time.Millisecond), false)
	before := slices.Clone(pk.at)
	pk.fall([]float64{0}, now.Add(200*time.Millisecond), false)
	if !slices.Equal(before, pk.at) || !pk.moving {
		t.Fatalf("a second drawing moved the peak from %v to %v", before, pk.at)
	}
}
