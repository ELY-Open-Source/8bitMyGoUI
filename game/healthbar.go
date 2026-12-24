package game

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type HealthBarOptions struct {
	// Width is in dots; zero means 96.
	Width int
}

// trail is the last hp and full, and the trail.
type trail struct {
	seen, full int
	from       float64
	at         time.Time
}

// vital is a value of its most.
type vital struct{ v, most int }

// hold is how long a trail waits before draining.
const hold = 300 * time.Millisecond

// end is the trail's end: held, then draining fast.
func (t trail) end(now time.Time) float64 {
	// S5: the drain moves in whole frames, fifteen a second.
	drained := max(0, now.Sub(t.at)-hold).Truncate(time.Second / 15)
	return max(float64(t.seen), t.from-drained.Seconds()*float64(t.full))
}

// vitals follows v of most, checked.
func vitals(name, label string, v, most func() int) *ui.Memo[vital] {
	need(name, label, "non-nil value", v)
	need(name, label, "non-nil most", most)
	m := ui.NewMemo(func() vital {
		now := vital{v(), most()}
		amount(name, now.v, now.most)
		return now
	})
	m.Peek()
	return m
}

// HealthBar shows hp with a lagging trail; low HP blinks.
func HealthBar(text string, hp, full func() int, o HealthBarOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	read := vitals("HealthBar hp", text, hp, full)
	w := pixel.Or("HealthBar Width", o.Width, 96)
	ui.Effect(func() {
		most := read.Get().most
		fits("HealthBar", w, text, ratio(most, most))
	})
	top := headH(text)
	el := ui.Box().Role(ui.RoleMeter).Label(text).Description(func() string { return ratio(read.Get().v, read.Get().most) })
	sized(k, el, func() int { return w }, func() int { return top + 8 })
	var tr trail
	ui.Watch(read.Get, func(now, _ vital) {
		at := c.Now()
		switch {
		// A new full makes the old trail meaningless.
		case now.most != tr.full:
			tr = trail{seen: now.v, full: now.most, from: float64(now.v)}
		case now.v < tr.seen:
			tr.from, tr.at = tr.end(at), at
		case now.v > tr.seen:
			tr.from = float64(now.v)
		}
		tr.seen = now.v
		el.Repaint()
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		now := read.Peek()
		hp, full := now.v, now.most
		shown := tr.end(g.Now())
		if g.Reduce() {
			shown = float64(hp)
		}
		if shown > float64(hp) {
			g.Busy(15)
		}
		// Divide, not multiply: huge HP must not overflow.
		ink := pixel.Good
		switch {
		case hp <= full/4:
			ink = pixel.Bad
		case hp <= full/2:
			ink = pixel.Warn
		}
		low := hp > 0 && hp <= full/4
		head(g, w, text, ratio(hp, full))
		fill := ink
		// Low HP blinks; reduced, it holds steady.
		if low && !g.Reduce() && g.Busy(4)%2 == 1 {
			fill = pixel.Lit
		}
		x := meter(g, 0, top, w, 8, float64(hp)/float64(full), fill)
		if t := 2 + int(shown/float64(full)*float64(w-4)); t > x {
			g.Rect(x, top+2, t-x, 4, pixel.AccentLit)
		}
	}, func() { read.Get() })
	return el
}
