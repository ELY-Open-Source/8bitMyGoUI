package input

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Direction is a d-pad arm.
type Direction uint8

const (
	None Direction = iota
	Up
	Down
	Left
	Right
)

func (d Direction) String() string { return [...]string{"none", "up", "down", "left", "right"}[d] }

// flash is the arm a press lit, and when.
type flash struct {
	arm Direction
	at  time.Time
}

// flashTime is how long an arm stays lit.
const flashTime = 150 * time.Millisecond

// DPad is a cross pad reporting arrows and pressed arms.
func DPad(text string, onPress func(arm Direction)) ui.Element {
	needs("DPad", text, "onPress", onPress)
	k, c := pixel.K(), ui.Current()
	lit, under := ui.NewSignal(flash{}), ui.NewSignal(None)
	press := func(arm Direction) {
		if arm == None {
			return
		}
		lit.Set(flash{arm, c.Now()})
		slog.Debug("8bit: dpad", "label", text, "arm", arm)
		onPress(arm)
	}
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text)).Style(style.Size(k.D(36), style.Length(k.D(36))))
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyUp:
			press(Up)
		case ui.KeyDown:
			press(Down)
		case ui.KeyLeft:
			press(Left)
		case ui.KeyRight:
			press(Right)
		// Taking Enter and Space keeps keys from clicking.
		case ui.KeyEnter, ui.KeySpace:
		default:
			return false
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 && ev.Kind != ui.PointerCancel {
			return
		}
		arm := armAt(int(ev.X/k.Dot()), int(ev.Y/k.Dot()))
		if ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove {
			under.Set(arm)
			return
		}
		under.Set(None)
		if ev.Kind == ui.PointerRelease && ev.X >= 0 && ev.Y >= 0 && ev.X < k.D(36) && ev.Y < k.D(36) {
			press(arm)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		down, st := None, g.State(el)
		if g.Now().Sub(lit.Peek().at) < flashTime {
			down = lit.Peek().arm
			g.Busy(10)
		}
		if st.Press {
			down = under.Peek()
		}
		g.Rect(12, 0, 12, 36, pixel.Edge)
		g.Rect(0, 12, 36, 12, pixel.Edge)
		for _, a := range []struct {
			arm        Direction
			x, y, w, h int
			sp         *pixel.Sprite
		}{{Up, 13, 1, 10, 11, tinyUp}, {Down, 13, 24, 10, 11, tinyDown}, {Left, 1, 13, 11, 10, tinyLeft}, {Right, 24, 13, 11, 10, tinyRight}} {
			fill, dy := pixel.Face, 0
			if down == a.arm {
				fill, dy = pixel.Shade, 1
			}
			g.Rect(a.x, a.y, a.w, a.h, fill)
			g.Sprite(a.x+(a.w-a.sp.W)/2, a.y+(a.h-a.sp.H)/2+dy, a.sp, 0, pixel.Ink, 1)
		}
		g.Rect(13, 13, 10, 10, pixel.Shade)
		g.Finish(st)
	}, func() {
		lit.Get()
		under.Get()
	})
	return el
}

// armAt is the arm under a dot of the pad.
func armAt(x, y int) Direction {
	switch {
	case x >= 12 && x < 24 && y < 12:
		return Up
	case x >= 12 && x < 24 && y >= 24:
		return Down
	case y >= 12 && y < 24 && x < 12:
		return Left
	case y >= 12 && y < 24 && x >= 24:
		return Right
	}
	return None
}
