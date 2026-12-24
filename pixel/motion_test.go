package pixel_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestCycledRemapsTheBand(t *testing.T) {
	sp := pixel.MustSprite("agcr")
	band := []pixel.Slot{pixel.Accent, pixel.Good, pixel.Info}
	for _, tc := range []struct {
		draw func(g pixel.Canvas) pixel.Canvas
		want []pixel.Slot
	}{
		{func(g pixel.Canvas) pixel.Canvas { return g.Cycled(band, 1) }, []pixel.Slot{pixel.Good, pixel.Info, pixel.Accent, pixel.Bad}},
		{func(g pixel.Canvas) pixel.Canvas { return g.Cycled(band, -1) }, []pixel.Slot{pixel.Info, pixel.Accent, pixel.Good, pixel.Bad}},
		// The later band maps first, the earlier one after it.
		{func(g pixel.Canvas) pixel.Canvas {
			return g.Cycled(band[:2], 1).Cycled(band[1:], 1)
		}, []pixel.Slot{pixel.Good, pixel.Info, pixel.Accent, pixel.Bad}},
	} {
		d := canvas(t, 4, 1, func(g pixel.Canvas) { tc.draw(g).Sprite(0, 0, sp, 0, pixel.Ink, 1) })
		for i, want := range tc.want {
			if got := d.At(i, 0); got != want {
				t.Fatalf("dot %d drew %v, want %v", i, got, want)
			}
		}
	}
	// The original canvas keeps its slots.
	d := canvas(t, 2, 1, func(g pixel.Canvas) {
		g.Cycled(band, 1)
		g.Sprite(0, 0, sp, 0, pixel.Ink, 1)
	})
	if d.At(0, 0) != pixel.Accent {
		t.Fatal("Cycled changed the canvas it came from")
	}
	for list, band := range map[string][]pixel.Slot{"[11 11]": {pixel.Good, pixel.Good}, "[11 16]": {pixel.Good, pixel.Slots}, "[]": nil} {
		panics(t, "pixel: Cycled invalid band "+list+" (1 to 16 distinct slots, 0 to 15)", func() {
			canvas(t, 1, 1, func(g pixel.Canvas) { g.Cycled(band, 1) })
		})
	}
}

func TestSpriteAtAndSpriteOf(t *testing.T) {
	sp := pixel.MustSprite("a#.\ng.y\n\nyyy\nyyy")
	for _, tc := range []struct {
		frame, x, y int
		want        pixel.Slot
		ok          bool
	}{{0, 0, 0, pixel.Accent, true}, {0, 1, 0, pixel.Warn, true}, {0, 2, 0, 0, false}, {0, 2, 1, pixel.Warn, true}, {1, 1, 1, pixel.Warn, true}, {2, 0, 1, pixel.Good, true}} {
		if got, ok := sp.At(tc.frame, tc.x, tc.y, pixel.Warn); got != tc.want || ok != tc.ok {
			t.Fatalf("At(%d, %d, %d) = %v %v, want %v %v", tc.frame, tc.x, tc.y, got, ok, tc.want, tc.ok)
		}
	}
	for _, p := range [][2]int{{3, 0}, {-1, 0}, {0, 2}, {0, -1}} {
		panics(t, fmt.Sprintf("pixel: sprite dot %d,%d outside 3×2", p[0], p[1]), func() { sp.At(0, p[0], p[1], pixel.Ink) })
	}
	of := pixel.SpriteOf(3, 1, func(x, y int) (pixel.Slot, bool) { return pixel.Slot(x + 11), x != 1 })
	d := canvas(t, 3, 1, func(g pixel.Canvas) { g.Sprite(0, 0, of, 0, pixel.Ink, 1) })
	if d.At(0, 0) != pixel.Good || d.At(1, 0) != pixel.Back || d.At(2, 0) != pixel.Bad {
		t.Fatal("SpriteOf drew the wrong dots")
	}
	panics(t, "pixel: sprite of 0×1", func() { pixel.SpriteOf(0, 1, func(x, y int) (pixel.Slot, bool) { return 0, true }) })
	panics(t, "pixel: sprite of 1×0", func() { pixel.SpriteOf(1, 0, func(x, y int) (pixel.Slot, bool) { return 0, true }) })
	panics(t, "pixel: sprite slot 16 at 0,0", func() { pixel.SpriteOf(1, 1, func(x, y int) (pixel.Slot, bool) { return pixel.Slots, true }) })
}

// drawn opens a box whose Draw notes what fn reads.
func drawn(t *testing.T, o uitest.Options, fn func(el ui.Element) func(g pixel.Canvas) int) (*uitest.Window, *[]int) {
	t.Helper()
	var steps []int
	w := uitest.Open(t, 40, 40, o, func() {
		k := pixel.K()
		el := ui.Box().Style(s.Size(8, 8))
		read := fn(el)
		el.Draw(func(p *ui.Painter, r ui.Rect) { steps = append(steps, read(k.Canvas(p, r))) })
	})
	return w, &steps
}

func rests(t *testing.T, w *uitest.Window) {
	t.Helper()
	if w.Timers() != 0 || w.FrameRequested() {
		t.Fatalf("at rest with %d timers, a frame asked %v", w.Timers(), w.FrameRequested())
	}
}

func TestClockStepsOnTheFrameGrid(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		var busy, tick int
		w, steps := drawn(t, uitest.Options{Reduce: reduce, Now: time.Unix(1_700_000_001, 300_000_000)}, func(ui.Element) func(g pixel.Canvas) int {
			n := pixel.Tick(8)
			ui.Effect(func() { tick = n.Get() })
			return func(g pixel.Canvas) int {
				busy = g.Busy(4)
				return g.Step(4)
			}
		})
		for range 10 {
			at := w.Now().UnixNano()
			four, eight := int(at/int64(time.Second/4)), int(at/int64(time.Second/8))
			step := (*steps)[len(*steps)-1]
			if busy != four || tick != eight || !reduce && step != four || reduce && step != 0 {
				t.Fatalf("reduce %v: Step %d, Busy %d, Tick %d; want %d and %d", reduce, step, busy, tick, four, eight)
			}
			if d, ok := w.NextTimer(); !ok || d <= 0 || d > 125*time.Millisecond {
				t.Fatalf("the next timer in %v, %v", d, ok)
			}
			w.Advance(100 * time.Millisecond)
		}
	}
}

func TestStepAloneRestsUnderReduceMotion(t *testing.T) {
	w, steps := drawn(t, uitest.Options{Reduce: true}, func(ui.Element) func(g pixel.Canvas) int {
		return func(g pixel.Canvas) int { return g.Step(8) }
	})
	n := len(*steps)
	w.Advance(time.Second)
	if len(*steps) != n {
		t.Fatalf("painted %d times more", len(*steps)-n)
	}
	rests(t, w)
}

func TestTickGoesWithItsBranch(t *testing.T) {
	show := ui.NewSignal(true)
	w := uitest.Open(t, 100, 40, uitest.Options{}, func() {
		pixel.Show(show, func() {
			n := pixel.Tick(4)
			pixel.Text(func() string { return fmt.Sprint(n.Get() % 10) }, pixel.TextOptions{})
		})
	})
	seen := map[string]bool{}
	for range 4 {
		seen[w.Texts()[0]] = true
		w.Advance(250 * time.Millisecond)
	}
	if len(seen) != 4 {
		t.Fatalf("a second at 4 fps showed %v", seen)
	}
	uitest.Set(w, show, false)
	rests(t, w)
}

func TestAtMovesAtEachMomentAhead(t *testing.T) {
	until, asked := ui.NewSignal(time.Time{}), 0
	var now ui.Reader[time.Time]
	w := uitest.Open(t, 10, 10, uitest.Options{}, func() {
		now = pixel.At(func(time.Time) time.Time {
			// MyGo runs due timers in a loop, which must end.
			if asked++; asked > 100 {
				panic("At asks again and again")
			}
			return until.Get()
		})
	})
	first := now.Peek()
	w.Advance(time.Hour)
	if !now.Peek().Equal(first) {
		t.Fatal("no moment was named, yet the time moved")
	}
	rests(t, w)
	// A new moment updates the time at once.
	at := w.Now().Add(time.Second)
	uitest.Set(w, until, at)
	if d := now.Peek().Sub(first); d < time.Hour {
		t.Fatalf("a new moment left the time %v on", d)
	}
	before := now.Peek()
	w.Advance(500 * time.Millisecond)
	if !now.Peek().Equal(before) {
		t.Fatal("the time moved before the moment")
	}
	w.Advance(500 * time.Millisecond)
	if now.Peek().Before(at) {
		t.Fatalf("at the moment the time is %v short", at.Sub(now.Peek()))
	}
	rests(t, w)
	// A moment past asks for nothing.
	uitest.Set(w, until, at.Add(-time.Minute))
	rests(t, w)
}

func TestAtOutlivesAMomentPassedWhileAsked(t *testing.T) {
	var w *uitest.Window
	var now ui.Reader[time.Time]
	late, runs, last := false, 0, time.Time{}
	w = uitest.Open(t, 10, 10, uitest.Options{}, func() {
		now = pixel.At(func(now time.Time) time.Time {
			at := now.Add(time.Second)
			if late {
				late = false
				w.Advance(time.Second + time.Millisecond)
			}
			return at
		})
		ui.Effect(func() {
			if now.Get().Before(last) {
				t.Errorf("the time went back %v", last.Sub(now.Get()))
			}
			last = now.Get()
			runs++
		})
	})
	late = true
	w.Advance(time.Second)
	if late {
		t.Fatal("no moment passed while next was asked")
	}
	runs = 0
	w.Advance(10 * time.Second)
	if behind := w.Now().Sub(now.Peek()); runs < 9 || w.Timers() != 1 || behind > time.Second {
		t.Fatalf("10 s on: %d runs, %d timers, the time %v behind", runs, w.Timers(), behind)
	}
}

func TestAtTurnsEveryMinute(t *testing.T) {
	w := uitest.Open(t, 100, 40, uitest.Options{}, func() {
		now := pixel.At(func(now time.Time) time.Time { return now.Truncate(time.Minute).Add(time.Minute) })
		pixel.Text(func() string { return now.Get().Format("15:04") }, pixel.TextOptions{})
	})
	for _, want := range []string{"10:30", "10:31", "10:32"} {
		if !w.Shows(want) {
			t.Fatalf("want %s, texts %q", want, w.Texts())
		}
		w.Advance(time.Minute)
	}
}

func TestShotSpendsCuesUnderReduceMotion(t *testing.T) {
	cue := ui.NewSignal(3)
	w, steps := drawn(t, uitest.Options{}, func(el ui.Element) func(g pixel.Canvas) int {
		m := pixel.Cued(el, cue.Get, 10, 5)
		return func(g pixel.Canvas) int { return g.Shot(m) }
	})
	plays := func(what string, want ...int) {
		t.Helper()
		w.Advance(time.Second)
		if got := slices.Compact(slices.Clone(*steps)); !slices.Equal(got, want) {
			t.Fatalf("%s: steps %v, want %v", what, got, want)
		}
		rests(t, w)
		*steps = nil
	}
	plays("no cue yet, the shot is over", 5)
	cue.Set(4)
	plays("a cue", 0, 1, 2, 3, 4, 5)
	w.SetReduceMotion(true)
	cue.Set(5)
	plays("a cue under Reduce Motion", 5)
	w.SetReduceMotion(false)
	plays("Reduce Motion ends", 5)
	uitest.Set(w, cue, 6)
	w.SetReduceMotion(true)
	plays("Reduce Motion comes midway", 0, 5)
	w.SetReduceMotion(false)
	plays("and spends the shot", 5)
	// No frame paints between: the cue itself is spent.
	w.SetReduceMotion(true)
	cue.Set(7)
	w.SetReduceMotion(false)
	plays("a cue with no frame under Reduce Motion", 5)
}

func TestTowardStepsAndTurnsWhereItIs(t *testing.T) {
	on := ui.NewSignal(true)
	w, steps := drawn(t, uitest.Options{}, func(el ui.Element) func(g pixel.Canvas) int {
		m := pixel.Toward(el, on.Get, 8, 4)
		return func(g pixel.Canvas) int { return g.Slide(m) }
	})
	bindings := w.Stats().Bindings
	plays := func(what string, d time.Duration, want ...int) {
		t.Helper()
		w.Advance(d)
		if got := slices.Compact(slices.Clone(*steps)); !slices.Equal(got, want) {
			t.Fatalf("%s: steps %v, want %v", what, got, want)
		}
		*steps = nil
	}
	plays("shown first, it is already at its end", time.Second, 4)
	rests(t, w)
	on.Set(false)
	plays("half way off", 260*time.Millisecond, 4, 3, 2)
	on.Set(true)
	plays("turned at 2, it climbs back", time.Second, 2, 3, 4)
	rests(t, w)
	if n := w.Stats().Bindings - bindings; n > 2 {
		t.Errorf("%d bindings ran for two turns", n)
	}
}

func TestTowardSettlesUnderReduceMotion(t *testing.T) {
	on := ui.NewSignal(false)
	w, steps := drawn(t, uitest.Options{}, func(el ui.Element) func(g pixel.Canvas) int {
		m := pixel.Toward(el, on.Get, 8, 4)
		return func(g pixel.Canvas) int { return g.Slide(m) }
	})
	last := func() int { return (*steps)[len(*steps)-1] }
	uitest.Set(w, on, true)
	w.Advance(125 * time.Millisecond)
	if last() != 1 {
		t.Fatalf("under way: step %d", last())
	}
	// Reduce Motion jumps to the end, and the end stays.
	for _, reduce := range []bool{true, false} {
		w.SetReduceMotion(reduce)
		w.Frame()
		if last() != 4 {
			t.Fatalf("reduce %v: step %d, want 4", reduce, last())
		}
		// The repaint asked for before it comes once more.
		w.Advance(time.Second)
		if last() != 4 {
			t.Fatalf("reduce %v, later: step %d, want 4", reduce, last())
		}
		rests(t, w)
	}
	w.SetReduceMotion(true)
	uitest.Set(w, on, false)
	w.SetReduceMotion(false)
	w.Frame()
	if last() != 0 {
		t.Fatalf("turned under Reduce Motion: step %d", last())
	}
	// No frame paints between: the turn itself settles.
	w.SetReduceMotion(true)
	on.Set(true)
	w.SetReduceMotion(false)
	w.Frame()
	if last() != 4 {
		t.Fatalf("turned with no frame under Reduce Motion: step %d", last())
	}
	rests(t, w)
	panics(t, "pixel: Toward needs steps, got 0", func() {
		uitest.Open(t, 10, 10, uitest.Options{}, func() { pixel.Toward(ui.Box(), on.Get, 8, 0) })
	})
}

func TestMotionStepsAtFourToFifteen(t *testing.T) {
	on, cue := ui.NewSignal(true), ui.NewSignal(0)
	clocks := map[string]func(fps int) func(g pixel.Canvas){
		"Tick":   func(fps int) func(g pixel.Canvas) { pixel.Tick(fps); return nil },
		"Toward": func(fps int) func(g pixel.Canvas) { pixel.Toward(ui.Box(), on.Get, fps, 2); return nil },
		"Cued":   func(fps int) func(g pixel.Canvas) { pixel.Cued(ui.Box(), cue.Get, fps, 9); return nil },
		"Step":   func(fps int) func(g pixel.Canvas) { return func(g pixel.Canvas) { g.Step(fps) } },
		"Busy":   func(fps int) func(g pixel.Canvas) { return func(g pixel.Canvas) { g.Busy(fps) } },
	}
	ran := 0
	// S5: whole frames at 4–15 fps, for every clock.
	for name, clock := range clocks {
		for _, reduce := range []bool{false, true} {
			run := func(fps int) {
				uitest.Open(t, 10, 10, uitest.Options{Reduce: reduce}, func() {
					k, draw := pixel.K(), clock(fps)
					ui.Box().Style(s.Size(4, 4)).Draw(func(p *ui.Painter, r ui.Rect) {
						if draw != nil {
							draw(k.Canvas(p, r))
						}
					})
				})
			}
			for _, fps := range []int{0, 1, 2, 3, 16, 30} {
				t.Run(fmt.Sprintf("%s at %d, reduce %v", name, fps, reduce), func(t *testing.T) {
					ran++
					panics(t, fmt.Sprintf("pixel: %s invalid fps %d (4 to 15)", name, fps), func() { run(fps) })
				})
			}
			run(4)
			run(15)
		}
	}
	if ran == 0 {
		t.Errorf("%s: the check matched nothing", t.Name())
	}
}
