package input

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// stick is the knob and its last key nudge.
type stick struct {
	x, y float64
	key  time.Time
}

const (
	stickSize = 40
	// stickReach is how far the knob travels, in dots.
	stickReach = 12
)

// Joystick drags or nudges a knob; onMove hears its place.
func Joystick(text string, onMove func(x, y float64)) ui.Element {
	needs("Joystick", text, "onMove", onMove)
	k, c, at, held := pixel.K(), ui.Current(), ui.NewSignal(stick{}), false
	move := func(s stick) {
		if l := math.Hypot(s.x, s.y); l > 1 {
			s.x, s.y = s.x/l, s.y/l
		}
		was := at.Peek()
		at.Set(s)
		if s.x != was.x || s.y != was.y {
			onMove(s.x, s.y)
		}
	}
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text))
	el.Style(style.Size(k.D(stickSize), style.Length(k.D(stickSize))))
	el.Description(func() string { return fmt.Sprintf("%.2f, %.2f", at.Get().x, at.Get().y) })
	el.OnKey(func(ev ui.KeyEvent) bool {
		s := at.Peek()
		switch {
		case ev.Mods != 0:
			return false
		case ev.Key == ui.KeyLeft:
			s.x -= 0.25
		case ev.Key == ui.KeyRight:
			s.x += 0.25
		case ev.Key == ui.KeyUp:
			s.y -= 0.25
		case ev.Key == ui.KeyDown:
			s.y += 0.25
		default:
			return false
		}
		// A dragged knob stays with the pointer.
		if !held {
			s.key = c.Now()
			move(s)
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 && ev.Kind != ui.PointerCancel {
			return
		}
		if held = ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove; !held {
			move(stick{})
			return
		}
		pull := func(v float32) float64 { return (float64(v/k.Dot()) - stickSize/2) / stickReach }
		move(stick{x: pull(ev.X), y: pull(ev.Y)})
	})
	// A nudge springs back once its key stops repeating.
	due := pixel.At(func(now time.Time) time.Time {
		if s := at.Get(); !s.key.IsZero() {
			return s.key.Add(repeatGap)
		}
		return now
	})
	ui.Watch(due.Get, func(now, _ time.Time) {
		if s := at.Peek(); !s.key.IsZero() && now.Sub(s.key) >= repeatGap {
			move(stick{})
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		const m = stickSize / 2
		x, y := m+int(math.Round(at.Peek().x*stickReach)), m+int(math.Round(at.Peek().y*stickReach))
		g.Disc(m, m, m-1, pixel.Edge)
		g.Disc(m, m, m-2, pixel.Well)
		g.Dither(m-2, 4, 4, stickSize-8, pixel.Well, pixel.Shade, 4)
		g.Dither(4, m-2, stickSize-8, 4, pixel.Well, pixel.Shade, 4)
		g.Disc(x+1, y+1, 7, pixel.Shade)
		g.Disc(x, y, 7, pixel.Edge)
		g.Disc(x, y, 6, pixel.Accent)
		g.Disc(x-2, y-2, 2, pixel.AccentLit)
		g.Finish(g.State(el))
	}, func() { at.Get() })
	return el
}
