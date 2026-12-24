package fx

import (
	"testing"
	"time"
)

func TestJoltHoldsAsTheClockStepsBack(t *testing.T) {
	start, last := time.Unix(1_800_000_000, 0), len(quakes)-1
	for d, want := range map[time.Duration]int{-time.Hour: 0, 0: 0, joltTime - 1: 0, joltTime: 1, 3 * joltTime: 3, time.Hour: last} {
		if got := joltAt(start, start.Add(d)); got != want {
			t.Errorf("%v on: jolt %d, want %d", d, got, want)
		}
	}
	if got := joltAt(time.Time{}, start); got != last {
		t.Errorf("no cue yet: jolt %d", got)
	}
}
