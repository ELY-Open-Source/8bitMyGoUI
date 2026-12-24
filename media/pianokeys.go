package media

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// A black key sits right of the white it names.
var (
	whites = [8]int{0, 2, 4, 5, 7, 9, 11, 12}
	blacks = [5][2]int{{1, 0}, {3, 1}, {6, 3}, {8, 4}, {10, 5}}
)

// PianoKeys plays C4–C5 by pointer, A–K and WETYU.
func PianoKeys(text string, onStrike func(note string)) ui.Element {
	need("PianoKeys", text, "onStrike", onStrike)
	k, c := pixel.K(), ui.Current()
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text)).Style(size(k, 80, 40))
	// held is under the pointer; typed lights a quarter second.
	held, typed := ui.NewSignal(-1), ui.NewSignal(-1)
	typedAt, last := ui.NewSignal(time.Time{}), ui.NewSignal("")
	const glow = time.Second / 4
	now := pixel.At(func(time.Time) time.Time {
		if at := typedAt.Get(); !at.IsZero() {
			return at.Add(glow)
		}
		return time.Time{}
	})
	lit := ui.NewMemo(func() int {
		if at := typedAt.Get(); !at.IsZero() && now.Get().Sub(at) < glow {
			return typed.Get()
		}
		return held.Get()
	})
	strike := func(semi int) {
		n := note(semi)
		last.Set(n)
		slog.Debug("8bit: piano keys", "label", text, "struck", n)
		onStrike(n)
	}
	down := false
	el.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0:
			down = true
		case ev.Kind == ui.PointerMove && down:
		case ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel:
			down = false
			held.Set(-1)
			return
		default:
			return
		}
		key := -1
		if ev.X >= 0 && ev.Y >= 0 {
			key = keyAt(int(ev.X/k.Dot()), int(ev.Y/k.Dot()))
		}
		// Sliding along the keys strikes each new one.
		fresh := key >= 0 && key != held.Peek()
		held.Set(key)
		if fresh {
			strike(key)
		}
	})
	el.OnKey(func(ev ui.KeyEvent) bool {
		semi, ok := played(ev)
		if ok {
			typed.Set(semi)
			typedAt.Set(c.Now())
			strike(semi)
		}
		return ok
	})
	el.Description(last)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		on := lit.Peek()
		body, _ := dark(k)
		g.Rect(0, 0, 80, 40, pixel.Edge)
		for i, semi := range whites {
			fill := pixel.Lit
			if semi == on {
				fill = pixel.AccentLit
			}
			g.Rect(i*10, 0, 9, 40, fill)
			g.HLine(i*10, 37, 9, pixel.Shade)
			g.Micro(i*10+3, 30, keyboard[semi].letter, pixel.Faint, 1)
		}
		for _, b := range blacks {
			x, fill := b[1]*10+7, body
			if b[0] == on {
				fill = pixel.Accent
			}
			g.Rect(x, 0, 6, 24, fill)
			g.Micro(x+2, 17, keyboard[b[0]].letter, pixel.Faint, 1)
		}
		g.Finish(g.State(el))
	}, func() { lit.Get() })
	return el
}

// keyAt is the semitone at x, y; blacks on top.
func keyAt(x, y int) int {
	if x < 0 || y < 0 || x >= 80 || y >= 40 {
		return -1
	}
	if y < 24 {
		for _, b := range blacks {
			if bx := b[1]*10 + 7; x >= bx && x < bx+6 {
				return b[0]
			}
		}
	}
	return whites[x/10]
}
