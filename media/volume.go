package media

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type VolumeOptions struct {
	// Bars is how many steps; zero means 8.
	Bars int
}

// Volume sets level in stepped bars; the speaker mutes.
func Volume(text string, level *ui.Signal[int], muted *ui.Signal[bool], o VolumeOptions) ui.Element {
	need("Volume", text, "level", level)
	need("Volume", text, "muted", muted)
	k := pixel.K()
	n := pixel.Or("Volume Bars", o.Bars, 8)
	check(func() {
		if v := level.Get(); n < 2 || v < 0 || v > n {
			panic(fmt.Sprintf("media: Volume level %d of %d bars", v, n))
		}
	})
	v := part(level, func(l int) float64 { return float64(l) })
	row := ui.Row().Style(style.Gap(k.D(3)), style.Align(style.Center))
	changed := func() {
		slog.Debug("8bit: volume", "label", text, "level", level.Peek(), "muted", muted.Peek())
		row.SetChanged()
	}
	return row.Children(func() {
		sp := func() *pixel.Sprite {
			if muted.Get() {
				return icon.Mute
			}
			return icon.Volume
		}
		input.Toggle("", muted, input.ToggleOptions{Icon: sp, Label: k.Msg("mute")}).OnChange(changed)
		el := input.SlideBase(text, v, input.RailOptions{Max: float64(n), Step: 1}).Style(size(k, 4*n, 14))
		el.OnChange(func() {
			level.Set(int(v.Peek()))
			changed()
		})
		pixel.Paint(k, el, func(g pixel.Canvas) {
			lit, quiet := level.Peek(), muted.Peek()
			for i := range n {
				h := 4 + i*10/(n-1)
				s := pixel.Well
				switch {
				case i >= lit:
				case quiet:
					s = pixel.Faint
				case i >= n*3/4:
					s = pixel.Warn
				default:
					s = pixel.Good
				}
				g.Frame(4*i, 14-h, 3, h, pixel.Flat, s)
			}
			g.Finish(g.State(el))
		}, func() {
			level.Get()
			muted.Get()
		})
	})
}
