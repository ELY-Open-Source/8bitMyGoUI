package media

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TransportOptions struct {
	// OnStop, OnPrevious and OnNext hear ■, ⏮ and ⏭.
	OnStop, OnPrevious, OnNext func()
}

// Transport is ⏮ ▶/❚❚ ■ ⏭; play toggles playing.
func Transport(text string, playing *ui.Signal[bool], o TransportOptions) ui.Element {
	need("Transport", text, "playing", playing)
	k := pixel.K()
	row := ui.Row().Style(style.Gap(k.D(2))).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(text)
	log := func(stopped, previous, next bool) {
		slog.Debug("8bit: transport", "label", text, "playing", playing.Peek(), "stopped", stopped, "previous", previous, "next", next)
	}
	call := func(fn func()) {
		if fn != nil {
			fn()
		}
	}
	return row.Children(func() {
		press := func(sp *pixel.Sprite, key string, fn func()) {
			input.IconButton(pixel.Fixed(sp), k.Msg(key), fn, input.IconButtonOptions{})
		}
		press(prev, "prev_track", func() {
			log(false, true, false)
			call(o.OnPrevious)
		})
		sp := func() *pixel.Sprite {
			if playing.Get() {
				return icon.Pause
			}
			return icon.Play
		}
		input.Toggle("", playing, input.ToggleOptions{Icon: sp, Label: k.Msg("play")}).OnChange(func() {
			log(false, false, false)
			row.SetChanged()
		})
		// Stop ends play too.
		press(icon.Stop, "stop", func() {
			was := playing.Peek()
			playing.Set(false)
			log(true, false, false)
			call(o.OnStop)
			if was {
				row.SetChanged()
			}
		})
		press(icon.Next, "next_track", func() {
			log(false, false, true)
			call(o.OnNext)
		})
	})
}
