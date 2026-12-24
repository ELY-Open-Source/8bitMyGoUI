package chat

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// CallControls toggles mute and camera, and hangs up.
func CallControls(text string, muted, camera *ui.Signal[bool], onHangUp func()) ui.Element {
	need("CallControls", text, "muted signal", muted)
	need("CallControls", text, "camera signal", camera)
	need("CallControls", text, "onHangUp", onHangUp)
	k := pixel.K()
	// A slash crosses a sprite that is off.
	button := func(base ui.Element, sp *pixel.Sprite, fill, ink pixel.Slot, off func() bool, reads func()) ui.Element {
		el := pixel.Shell(base).Style(style.Width(k.D(22)), style.Height(k.D(22)))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			g.Frame(0, 0, 22, 22, pixel.Raised, fill)
			g.Sprite(5, 5, sp, 0, ink, 1)
			if off() {
				g.Line(4, 17, 17, 4, pixel.Bad)
			}
			g.Finish(g.State(el))
		}, reads)
		return el
	}
	root := ui.Row().Style(style.Gap(k.D(4))).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(text)
	root.Children(func() {
		button(ui.ToggleBase(muted).Label(k.Msg("mute")), icon.Mic, pixel.Face, pixel.Ink, muted.Peek, func() { muted.Get() }).OnChange(func() {
			slog.Debug("8bit: call mute", "label", text, "muted", muted.Peek())
			root.SetChanged()
		})
		button(ui.ToggleBase(camera).Label(k.Msg("camera")), icon.Camera, pixel.Face, pixel.Ink, func() bool { return !camera.Peek() }, func() { camera.Get() }).OnChange(func() {
			slog.Debug("8bit: call camera", "label", text, "on", camera.Peek())
			root.SetChanged()
		})
		button(ui.ButtonBase().Label(k.Msg("hang_up")), icon.Phone, pixel.Bad, pixel.AccentInk, func() bool { return false }, nil).OnClick(func() {
			slog.Debug("8bit: call hung up", "label", text)
			onHangUp()
		})
	})
	return root
}
