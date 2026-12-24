package pixel

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

// Now is the window's time as this frame paints.
func (g Canvas) Now() time.Time { return g.p.Now() }

// Reduce reports whether motion rests.
func (g Canvas) Reduce() bool { return g.k.e.reduce.Peek() }

// Step is the frame at fps, frozen under Reduce Motion.
func (g Canvas) Step(fps int) int {
	checkFPS("Step", fps)
	if g.Reduce() {
		return 0
	}
	return g.Busy(fps)
}

// Busy is the frame at fps, ignoring Reduce Motion.
func (g Canvas) Busy(fps int) int {
	checkFPS("Busy", fps)
	n, d := frameAt(g.Now(), fps)
	g.p.RepaintAfter(d)
	return n
}

// Tick is Busy's frame as a signal, outside Draw.
func Tick(fps int) ui.Reader[int] {
	checkFPS("Tick", fps)
	now := At(func(now time.Time) time.Time {
		_, d := frameAt(now, fps)
		return now.Add(d)
	})
	return ui.NewMemo(func() int {
		n, _ := frameAt(now.Get(), fps)
		return n
	})
}

// At is the time, moving at each moment next names.
func At(next func(now time.Time) time.Time) ui.Reader[time.Time] {
	if next == nil {
		panic("pixel: At requires non-nil next")
	}
	c := ui.Current()
	now, turn := ui.NewSignal(c.Now()), ui.NewSignal(0)
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	type moment struct{ asked, at time.Time }
	ui.WatchFunc(func() moment {
		turn.Get()
		asked := c.Now()
		return moment{asked, next(asked)}
	}, func(m, _ moment) {
		stop()
		now.Set(c.Now())
		// The moment may have passed since next was asked.
		if m.at.After(m.asked) {
			stop = c.After(max(0, m.at.Sub(now.Peek())), func() { turn.Set(turn.Peek() + 1) })
		}
	}, nil)
	return now
}

// Slide steps 0–n toward on, turning from where it is.
type Slide struct {
	on     bool
	at     time.Time
	from   int
	fps, n int
}

// Toward makes el's slide; Canvas.Slide steps it.
func Toward(el ui.Element, on func() bool, fps, n int) *Slide {
	switch {
	case !el.Valid():
		panic("pixel: Toward requires live el element")
	case on == nil:
		panic("pixel: Toward requires non-nil on")
	}
	checkFPS("Toward", fps)
	if n < 1 {
		panic(fmt.Sprintf("pixel: Toward needs steps, got %d", n))
	}
	c, reduce := ui.Current(), current().reduce
	m, first := &Slide{fps: fps, n: n}, true
	ui.Watch(on, func(on, _ bool) {
		m.turn(on, c.Now())
		// First shown, it already sits where on puts it.
		if first || reduce.Peek() {
			m.from = m.end()
		}
		first = false
		el.Repaint()
	})
	return m
}

func (m *Slide) turn(on bool, now time.Time) { m.from, m.on, m.at = m.step(now), on, now }

func (m *Slide) end() int {
	if m.on {
		return m.n
	}
	return 0
}

func (m *Slide) step(now time.Time) int {
	if m.on {
		return m.from + stepsSince(m.at, now, m.fps, m.n-m.from)
	}
	return m.from - stepsSince(m.at, now, m.fps, m.from)
}

// Slide is m's step now, repainting until its end.
func (g Canvas) Slide(m *Slide) int {
	// Reduce Motion settles at the end, so nothing resumes later.
	if g.Reduce() {
		m.from = m.end()
	}
	n := m.step(g.Now())
	if n != m.end() {
		g.p.RepaintAfter(waitSince(m.at, g.Now(), m.fps))
	}
	return n
}

// Shot plays once as its cue changes, never on mount.
type Shot struct {
	// at is zero before any cue and once spent.
	at        time.Time
	fps, done int
}

// Cued makes el's one-shot; Canvas.Shot steps it.
func Cued(el ui.Element, cue func() int, fps, done int) *Shot {
	switch {
	case !el.Valid():
		panic("pixel: Cued requires live el element")
	case cue == nil:
		panic("pixel: Cued requires non-nil cue")
	}
	checkFPS("Cued", fps)
	if done < 0 {
		panic(fmt.Sprintf("pixel: Cued invalid done %d (>=0)", done))
	}
	c, reduce := ui.Current(), current().reduce
	m, first := &Shot{fps: fps, done: done}, true
	ui.Watch(cue, func(_, _ int) {
		if !first {
			m.at = c.Now()
			if reduce.Peek() {
				m.at = time.Time{}
			}
			el.Repaint()
		}
		first = false
	})
	return m
}

func (m *Shot) step(now time.Time) int {
	if m.at.IsZero() {
		return m.done
	}
	return stepsSince(m.at, now, m.fps, m.done)
}

// Shot is m's step now; Reduce Motion spends it whole.
func (g Canvas) Shot(m *Shot) int {
	if g.Reduce() {
		m.at = time.Time{}
	}
	n := m.step(g.Now())
	if n < m.done {
		g.p.RepaintAfter(waitSince(m.at, g.Now(), m.fps))
	}
	return n
}

// stepsSince counts steps from t, up to done.
func stepsSince(t, now time.Time, fps, done int) int {
	// A clock stepping back holds at zero; division cannot overflow.
	return int(min(max(0, now.Sub(t))/period(fps), time.Duration(done)))
}

// waitSince is how long until the next step from t.
func waitSince(t, now time.Time, fps int) time.Duration {
	p := period(fps)
	return p - max(0, now.Sub(t))%p
}

// frameAt is the frame at t and the next wait.
func frameAt(t time.Time, fps int) (int, time.Duration) {
	p := int64(period(fps))
	ns := t.UnixNano()
	n := ns / p
	return int(n), time.Duration((n+1)*p - ns)
}

func period(fps int) time.Duration { return time.Second / time.Duration(fps) }

// checkFPS holds every clock to S5's 4–15 fps.
func checkFPS(name string, fps int) {
	if fps < 4 || fps > 15 {
		panic(fmt.Sprintf("pixel: %s invalid fps %d (4 to 15)", name, fps))
	}
}
