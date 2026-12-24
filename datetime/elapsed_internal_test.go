package datetime

import (
	"testing"
	"time"
)

func TestElapsedHoldsWhenTheClockStepsBack(t *testing.T) {
	now := time.Date(2026, 10, 11, 9, 30, 0, 0, time.UTC)
	since := now
	if d := elapsed(now.Add(-1200*time.Millisecond), &since); d != 0 {
		t.Fatalf("a negative time: %v", d)
	}
	if d := elapsed(now, &since); d != 1200*time.Millisecond {
		t.Fatalf("it did not count on from the earlier time: %v", d)
	}
}
