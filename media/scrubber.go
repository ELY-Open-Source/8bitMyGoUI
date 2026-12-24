package media

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ScrubberOptions struct {
	// Width is the bar in dots; zero means 96.
	Width int
}

// Scrubber seeks at within total, the time at either end.
func Scrubber(text string, at *ui.Signal[time.Duration], total func() time.Duration, o ScrubberOptions) ui.Element {
	need("Scrubber", text, "at", at)
	need("Scrubber", text, "total", total)
	k, c := pixel.K(), ui.Current()
	length := ui.NewMemo(total)
	check(func() {
		if a, t := at.Get(), length.Get(); t <= 0 || a < 0 || a > t {
			panic(fmt.Sprintf("media: Scrubber at %v of %v", a, t))
		}
	})
	// Seconds, so readers hear the place, not a fraction.
	secs := part(at, time.Duration.Seconds)
	row := ui.Row().Style(style.Gap(k.D(4)), style.Align(style.Center))
	times := func(d func() time.Duration) {
		s := ui.NewMemo(func() string { return mmss(d()) })
		el := ui.Box().Role(ui.RoleText).Label(s)
		el.Style(style.Height(k.D(5)), style.Width(func() float32 { return k.D(pixel.MicroWidth(s.Get())) }))
		pixel.Paint(k, el, func(g pixel.Canvas) { g.Micro(0, 0, s.Peek(), pixel.Faint, 1) }, func() { s.Get() })
	}
	// A new total remakes the slider, keeping focus.
	held := false
	return row.Children(func() {
		times(at.Get)
		pixel.DynamicOn(length.Get, func(t time.Duration) {
			el := input.Slider(text, secs, input.SliderOptions{Max: t.Seconds(), Width: o.Width})
			el.OnChange(func() {
				// Never past the end, whatever the float says.
				v := min(t, time.Duration(secs.Peek()*float64(time.Second)))
				if v == at.Peek() {
					return
				}
				at.Set(v)
				slog.Debug("8bit: scrubber", "label", text, "at", v)
				row.SetChanged()
			})
			if held {
				held = false
				c.Post(func() { el.Focus() })
			}
			ui.OnCleanup(func() { held = el.Focused() })
		})
		times(length.Get)
	})
}
