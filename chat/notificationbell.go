package chat

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// swings tilt the ringing bell a dot a step.
var swings = [...]int{-1, 1, -1, 1, 0}

// NotificationBell counts news and rings when the count rises.
func NotificationBell(text string, n func() int, onClick func()) ui.Element {
	need("NotificationBell", text, "n", n)
	need("NotificationBell", text, "onClick", onClick)
	k := pixel.K()
	count := ui.NewMemo(func() int {
		v := n()
		if v < 0 {
			panic(fmt.Sprintf("chat: NotificationBell count %d", v))
		}
		return v
	})
	short := func(v int) string {
		if v > 99 {
			return "99+"
		}
		return strconv.Itoa(v)
	}
	el := pixel.Shell(ui.ButtonBase().Label(text).Description(ui.NewMemo(func() string { return fmt.Sprintf(k.Msg("new_count"), count.Get()) })))
	el.Style(style.Width(func() float32 { return k.D(18 + pixel.MicroWidth(short(count.Get()))) }), style.Height(k.D(18)))
	el.OnClick(onClick)
	rises := ui.NewSignal(0)
	// The count it opens with is no news.
	first := true
	ui.Watch(count.Get, func(v, last int) {
		if !first && v > last {
			rises.Set(rises.Peek() + 1)
			slog.Debug("8bit: bell rings", "label", text, "count", v)
		}
		first = false
	})
	ring := pixel.Cued(el, rises.Get, 10, len(swings)-1)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		v := count.Peek()
		g.Sprite(2+swings[g.Shot(ring)], 5, icon.Bell, 0, pixel.Ink, 1)
		if v > 0 {
			s := short(v)
			bw := pixel.MicroWidth(s) + 5
			g.Frame(g.W-bw, 0, bw, 9, pixel.Notched, pixel.Bad)
			g.Micro(g.W-bw+3, 2, s, pixel.AccentInk, 1)
		}
		g.Finish(g.State(el))
	}, func() { count.Get() })
	return el
}
