package game

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type InteractPromptOptions struct {
	// Key is the pad button's letter; zero means A.
	Key string
}

// InteractPrompt bobs a Ⓐ TALK bubble above target.
func InteractPrompt[S ui.StringValue](target ui.Element, action S, o InteractPromptOptions) {
	k, c := pixel.K(), ui.Current()
	need("InteractPrompt", "", "non-nil action", action)
	say := pixel.Str(action)
	if !target.Valid() {
		need("InteractPrompt", say.Peek(), "non-nil target", nil)
	}
	key := o.Key
	if key == "" {
		key = "A"
	}
	if len([]rune(key)) != 1 || !pixel.MicroOK(key) {
		panic(fmt.Sprintf("game: InteractPrompt key %q is not one micro letter", key))
	}
	win := c.Size()
	where := ui.NewSignal(target.Bounds())
	// x keeps the bubble inside the window.
	x := func() float32 {
		b := where.Get()
		return max(0, min(b.X+b.W/2-k.D(10), win.Get().Width-k.D(pixel.Measure(say.Get())+30)))
	}
	// The bubble's tail points at the target's middle.
	tail := func() int {
		if b := where.Get(); b.W > 0 {
			return max(3, int((b.X+b.W/2-x())/k.Dot()))
		}
		return 10
	}
	// shift is how far the window's edge pushes the bubble.
	shift := func() float32 {
		if b := where.Get(); b.W > 0 {
			// The panel itself already stays inside the window.
			return x() - max(0, min(b.X+b.W/2-k.D(10), win.Get().Width-k.D(20)))
		}
		return 0
	}
	tick := pixel.Tick(4)
	bob := func() float32 {
		if k.Reduce().Get() {
			return 0
		}
		return k.D(tick.Get() / 2 % 2)
	}
	in := pixel.Keep()
	// The panel follows the target; the bubble overflows it rightward.
	ui.AttachTo(target, ui.Placement{Side: ui.SideTop, Align: style.Center, Offset: k.D(1)}, func(panel ui.Element) {
		panel.Style(style.Width(k.D(20)), style.Align(style.Start))
		in(func() {
			e := ui.Box().Style(style.Width(style.MaxContent), style.Shrink(0), style.Position(style.Relative), style.Left(shift), style.Top(func() float32 { return -bob() })).
				PassThrough(true).Role(ui.RoleText).Label(func() string { return key + " " + say.Get() })
			e.Draw(func(*ui.Painter, ui.Rect) {
				if now := target.Bounds(); now != where.Peek() {
					c.Post(func() { where.Set(now) })
				}
			})
			e.Children(func() {
				display.Bubble(display.BubbleOptions{Tail: pixel.Fixed(display.Bottom), At: tail}, func() {
					ui.Row().Style(style.Gap(k.D(3)), style.Align(style.Center)).Children(func() {
						badge := ui.Box()
						sized(k, badge, func() int { return 11 }, func() int { return 11 })
						pixel.Paint(k, badge, func(g pixel.Canvas) {
							g.Disc(5, 5, 5, pixel.Ink)
							g.Micro((11-pixel.MicroWidth(key))/2, 3, key, pixel.Back, 1)
						}, func() {})
						pixel.Text(say, pixel.TextOptions{})
					})
				})
			})
		})
	})
}
