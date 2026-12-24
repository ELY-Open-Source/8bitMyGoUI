package media

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type VideoFrameOptions struct {
	// Width is the screen in dots, 16:9; zero means 160.
	Width int
}

// VideoFrame puts screen in 16:9 over play and a scrubber.
func VideoFrame(text string, playing *ui.Signal[bool], at *ui.Signal[time.Duration], total func() time.Duration, o VideoFrameOptions, screen func()) ui.Element {
	need("VideoFrame", text, "playing", playing)
	need("VideoFrame", text, "at", at)
	need("VideoFrame", text, "total", total)
	need("VideoFrame", text, "screen", screen)
	k := pixel.K()
	w := pixel.Or("VideoFrame Width", o.Width, 160)
	// Play and the scrubber's two times need 128 dots.
	if w < 128 {
		panic(fmt.Sprintf("media: VideoFrame Width %d is under 128", w))
	}
	h := w * 9 / 16
	col := ui.Column().Style(style.Gap(k.D(3))).Role(ui.RoleGroup).Label(text)
	changed := func() {
		slog.Debug("8bit: video frame", "label", text, "playing", playing.Peek(), "at", at.Peek())
		col.SetChanged()
	}
	return col.Children(func() {
		frame := ui.Box().Style(size(k, w+4, h+4), style.Padding(k.D(2)))
		pixel.Paint(k, frame, func(g pixel.Canvas) {
			body, _ := dark(k)
			g.Frame(0, 0, g.W, g.H, pixel.Sunken, body)
		}, nil)
		frame.Children(func() {
			ui.Box().Style(size(k, w, h), style.Overflow(style.Clip)).Children(screen)
		})
		ui.Row().Style(style.Gap(k.D(3)), style.Align(style.Center)).Children(func() {
			sp := func() *pixel.Sprite {
				if playing.Get() {
					return icon.Pause
				}
				return icon.Play
			}
			input.Toggle("", playing, input.ToggleOptions{Icon: sp, Label: k.Msg("play")}).OnChange(changed)
			Scrubber(k.Msg("seek"), at, total, ScrubberOptions{Width: w - 64}).OnChange(changed)
		})
	})
}
