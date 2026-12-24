package input

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type HoldButtonOptions struct {
	// Duration is the hold needed; zero means one second.
	Duration time.Duration
	// Danger fills in Bad instead of Accent.
	Danger bool
}

// holding is a hold's start and its last key repeat.
type holding struct {
	since, key  time.Time
	press, done bool
}

// repeatGap outlasts a key's delay before it repeats.
const repeatGap = 600 * time.Millisecond

// keyed reports whether a key still holds at now.
func (h holding) keyed(now time.Time) bool { return !h.key.IsZero() && now.Sub(h.key) <= repeatGap }

// held is how long the hold lasts at now.
func (h holding) held(now time.Time) time.Duration {
	switch {
	case h.press:
		return max(0, now.Sub(h.since))
	case h.keyed(now):
		return max(0, h.key.Sub(h.since))
	}
	return 0
}

// HoldButton confirms only when held; its fill grows stepwise.
func HoldButton(text string, onConfirm func(), o HoldButtonOptions) ui.Element {
	needs("HoldButton", text, "onConfirm", onConfirm)
	d := o.Duration
	if d < 0 {
		panic(fmt.Sprintf("input: HoldButton Duration %v", d))
	}
	if d == 0 {
		d = time.Second
	}
	fill := pixel.Accent
	if o.Danger {
		fill = pixel.Bad
	}
	k, c, hold := pixel.K(), ui.Current(), ui.NewSignal(holding{})
	// keep stores the hold, confirming once it lasted.
	keep := func(h holding) {
		full := !h.done && h.held(c.Now()) >= d
		h.done = h.done || full
		hold.Set(h)
		if full {
			slog.Debug("8bit: hold confirmed", "label", text)
			onConfirm()
		}
	}
	el := pixel.Shell(ui.ButtonBase().Label(text).Description(k.Msg("hold")))
	el.Style(style.Size(k.D(pixel.Measure(text)+16), style.Length(k.D(pixel.LineHeight+4))))
	el.OnPress(func(down bool) {
		h, now := hold.Peek(), c.Now()
		if !h.keyed(now) {
			h = holding{since: now}
		}
		if h.press = down; !down && !h.keyed(now) {
			h = holding{}
		}
		hold.Set(h)
	})
	// Held keys repeat; each repeat moves the hold on.
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEnter && ev.Key != ui.KeySpace {
			return false
		}
		h, now := hold.Peek(), c.Now()
		if !h.keyed(now) {
			h = holding{since: now, press: h.press, done: h.press && h.done}
		}
		h.key = now
		keep(h)
		return true
	})
	// Turned off, it loses the focus and forgets its keys.
	ui.Watch(el.Focused, func(on, _ bool) {
		if h := hold.Peek(); !on && !h.press {
			hold.Set(holding{})
		}
	})
	due := pixel.At(func(now time.Time) time.Time {
		if h := hold.Get(); h.press && !h.done {
			return h.since.Add(d)
		}
		return now
	})
	ui.Watch(due.Get, func(_, _ time.Time) {
		if h := hold.Peek(); h.press && !h.done {
			keep(h)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, h := g.State(el), hold.Peek()
		ink, dy := face(g, Normal, st, false)
		if h.press || h.keyed(g.Now()) {
			g.Busy(15)
		}
		w := (g.W - 2) * min(8, int(h.held(g.Now())*8/d)) / 8
		g.Rect(1, 1+dy, w, g.H-2-dy, fill)
		g.Text(8, 2+dy, text, ink, 1)
		g.Clip(1, 0, w, g.H, func() { g.Text(8, 2+dy, text, pixel.AccentInk, 1) })
		g.Finish(st)
	}, func() { hold.Get() })
	return el
}
