package game

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Hit is a number rising from dot X, Y.
type Hit struct {
	Value int
	Crit  bool
	X, Y  int
	at    time.Time
}

type DamageNumbersOptions struct {
	// Width and Height are dots; zeros mean 160 by 80.
	Width, Height int
}

// life is a number's time; it dissolves the last half.
const life = 800 * time.Millisecond

// DamageNumbers floats hits up, dissolves, then drops them.
func DamageNumbers(text string, hits *ui.Signal[[]Hit], o DamageNumbersOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	need("DamageNumbers", text, "non-nil hits signal", hits)
	w, h := pixel.Or("DamageNumbers Width", o.Width, 160), pixel.Or("DamageNumbers Height", o.Height, 80)
	// S5: hits rise in whole frames, fifteen a second.
	frame := func() time.Time { return c.Now().Truncate(time.Second / 15) }
	// next is when the first live hit dies.
	now := pixel.At(func(t time.Time) time.Time {
		var next time.Time
		for _, hit := range hits.Get() {
			// The first whole frame at which it is dead.
			if d := hit.at.Add(life + time.Second/15 - 1).Truncate(time.Second / 15); !hit.at.IsZero() && (next.IsZero() || d.Before(next)) {
				next = d
			}
		}
		return next
	})
	ui.Watch(func() time.Time { return now.Get() }, func(time.Time, time.Time) { prune(hits, frame(), w, h) })
	ui.WatchFunc(hits.Get, func(_, _ []Hit) { prune(hits, frame(), w, h) }, nil)
	el := ui.Box().Role(ui.RoleImage).Label(text).Description(func() string {
		var parts []string
		for _, hit := range hits.Get() {
			s := strconv.Itoa(hit.Value)
			if hit.Crit {
				s += "!"
			}
			parts = append(parts, s)
		}
		return strings.Join(parts, ", ")
	})
	sized(k, el, func() int { return w }, func() int { return h })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		shown := hits.Peek()
		if len(shown) > 0 {
			g.Busy(15)
		}
		// Numbers wider than the box are cut at it.
		g.Clip(0, 0, w, h, func() { numbers(g, shown, g.Now().Truncate(time.Second/15), w, h) })
	}, func() { hits.Get() })
	return el
}

// prune stamps new hits and drops the dead ones.
func prune(hits *ui.Signal[[]Hit], now time.Time, w, h int) {
	old := hits.Peek()
	live, changed := make([]Hit, 0, len(old)), false
	for _, hit := range old {
		if hit.X < 0 || hit.X >= w || hit.Y < 0 || hit.Y >= h {
			panic(fmt.Sprintf("game: hit at %d,%d is off the %d×%d box", hit.X, hit.Y, w, h))
		}
		// A clock stepping back starts a hit again.
		if hit.at.IsZero() || now.Before(hit.at) {
			hit.at, changed = now, true
		}
		if now.Sub(hit.at) < life {
			live = append(live, hit)
		}
	}
	if changed || len(live) != len(old) {
		hits.Set(slices.Clip(live))
	}
}

// numbers draws live hits, risen and dissolved by age.
func numbers(g pixel.Canvas, shown []Hit, now time.Time, w, h int) {
	for _, hit := range shown {
		t := float64(max(0, now.Sub(hit.at))) / float64(life)
		if t >= 1 {
			continue
		}
		ink, sc, s := pixel.Ink, 1, strconv.Itoa(hit.Value)
		if hit.Crit {
			ink, sc, s = pixel.Warn, 2, s+"!"
		}
		// Wide or high numbers are pushed back inside the box.
		tw, th := pixel.Measure(s)*sc, pixel.LineHeight*sc
		x, y := max(0, min(w-tw, hit.X-tw/2)), max(0, min(h-th, hit.Y-th/2))
		// It rises 12 dots and dissolves; reduced, it holds still.
		if g.Reduce() {
			g.Text(x, y, s, ink, sc)
			continue
		}
		level := 16
		if t > 0.5 {
			level = int(16 * (1 - t) * 2)
		}
		g.TextVeil(x, max(0, y-int(12*t)), s, ink, level, sc)
	}
}
