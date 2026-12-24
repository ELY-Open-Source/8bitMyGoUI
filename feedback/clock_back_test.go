package feedback

import (
	"testing"
	"time"
)

func TestCountdownsHoldWhenTheClockStepsBack(t *testing.T) {
	start := time.Unix(3_000_000, 0)
	for _, n := range []int{9, 10} {
		if got := secondsLeft(n, start, start.Add(-time.Hour)); got != n {
			t.Errorf("%d counts %d after the clock stepped back", n, got)
		}
		if got := secondsLeft(n, start, start.Add(time.Hour)); got != 0 {
			t.Errorf("%d counts %d an hour on", n, got)
		}
	}
	if got := stepAt(start, start.Add(-time.Hour), 10, 40); got != 0 {
		t.Errorf("a clock stepping back gave step %d", got)
	}
}

func TestToastsExpireAfterTheClockStepsBack(t *testing.T) {
	now := time.Unix(3_000_000, 0)
	back := now.Add(-time.Hour)
	at, over := age(now, back, 3*time.Second)
	if at != back || over {
		t.Fatalf("a step back gave start %v, over %v", at, over)
	}
	if _, over = age(at, back.Add(4*time.Second), 3*time.Second); !over {
		t.Fatal("a toast outlived its three seconds")
	}
}
