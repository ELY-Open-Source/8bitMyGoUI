package game

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The Tester's clock never steps back, so prune is called.
func TestHitsRestartWhenTheClockStepsBack(t *testing.T) {
	now := time.Date(2026, 10, 12, 9, 0, 0, 0, time.UTC)
	hits := ui.NewSignalFunc([]Hit{{Value: 7, X: 60, Y: 40}}, nil)
	prune(hits, now, 160, 80)
	back := now.Add(-time.Second)
	prune(hits, back, 160, 80)
	if got := hits.Peek(); len(got) != 1 || !got[0].at.Equal(back) {
		t.Fatalf("a hit did not start again: %v", got)
	}
}

func TestCountsNeverOverflow(t *testing.T) {
	for _, tc := range [][3]int{{math.MaxInt64, 15, math.MaxInt64}, {100, 7, 46}, {0, 3, 0}, {29, 15, 29}} {
		if got := upTo(tc[0], tc[1], 15); got != tc[2] {
			t.Errorf("upTo(%d, %d, 15) = %d, want %d", tc[0], tc[1], got, tc[2])
		}
	}
	if got := upTo(time.Duration(math.MaxInt64), 15, 15); got != math.MaxInt64 {
		t.Errorf("a long run counts to %d", got)
	}
}
