package pixel

import (
	"testing"
	"time"
)

var began = time.Unix(1_700_000_000, 0)

func TestSlideTurnsWhereItIs(t *testing.T) {
	const step = 125 * time.Millisecond
	m := &Slide{fps: 8, n: 4}
	want := func(at time.Time, n int) {
		t.Helper()
		if got := m.step(at); got != n {
			t.Fatalf("on %v, %v in: step %d, want %d", m.on, at.Sub(began), got, n)
		}
	}
	want(began, 0)
	m.turn(true, began)
	want(began.Add(step-1), 0)
	want(began.Add(2*step), 2)
	// Turned at 2, it goes back from 2.
	m.turn(false, began.Add(2*step))
	want(began.Add(3*step), 1)
	want(began.Add(time.Hour), 0)
	m.turn(true, began.Add(3*step))
	want(began.Add(4*step), 2)
	want(began.Add(time.Hour), 4)
}

func TestStepsHoldWhenTheClockStepsBack(t *testing.T) {
	on := &Slide{on: true, at: began, from: 1, fps: 8, n: 4}
	off := &Slide{at: began, from: 3, fps: 8, n: 4}
	shot := &Shot{at: began, fps: 8, done: 5}
	// Thirty years must not overflow into a full count.
	for _, back := range []time.Time{began.Add(-time.Hour), began.AddDate(-30, 0, 0), {}} {
		if on.step(back) != 1 || off.step(back) != 3 || shot.step(back) != 0 {
			t.Errorf("at %v: slides at %d and %d, shot at %d", back, on.step(back), off.step(back), shot.step(back))
		}
		if d := waitSince(began, back, 8); d != time.Second/8 {
			t.Errorf("at %v: the next step in %v", back, d)
		}
	}
	for _, ahead := range []time.Time{began.Add(time.Hour), began.AddDate(300, 0, 0)} {
		if on.step(ahead) != 4 || off.step(ahead) != 0 || shot.step(ahead) != 5 {
			t.Errorf("at %v: slides at %d and %d, shot at %d", ahead, on.step(ahead), off.step(ahead), shot.step(ahead))
		}
	}
	// Turned while the clock is back, it goes on.
	on.turn(false, began.Add(-time.Hour))
	if got := on.step(began.Add(-time.Hour).Add(time.Second / 8)); got != 0 {
		t.Errorf("turned back at 1: step %d", got)
	}
}

func TestWaitsEndAtTheNextStep(t *testing.T) {
	for _, fps := range []int{4, 7, 15} {
		p := period(fps)
		for _, in := range []time.Duration{0, 1, p - 1, p, 3*p + 5} {
			now := began.Add(in)
			at := now.Add(waitSince(began, now, fps))
			if a, b := stepsSince(began, now, fps, 99), stepsSince(began, at, fps, 99); b != a+1 || stepsSince(began, at.Add(-1), fps, 99) != a {
				t.Errorf("fps %d, %v in: step %d, after the wait %d", fps, in, a, b)
			}
			n, d := frameAt(now, fps)
			if m, _ := frameAt(now.Add(d), fps); m != n+1 {
				t.Errorf("fps %d, %v in: frame %d, after the wait %d", fps, in, n, m)
			}
		}
	}
}
