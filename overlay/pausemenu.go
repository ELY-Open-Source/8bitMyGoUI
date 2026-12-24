package overlay

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PauseMenuOptions struct {
	// Disabled follows; Escape and a press outside still resume.
	Disabled func() bool
	// OnAction hears "resume", "options" or "quit"; resume closes.
	OnAction func(id string)
}

// PauseMenu veils the game under PAUSED; Escape resumes.
func PauseMenu(paused *ui.Signal[bool], o PauseMenuOptions) {
	need("PauseMenu", "paused", paused)
	k, disabled := pixel.K(), pixel.Flag(o.Disabled)
	report := func(id string) {
		slog.Debug("8bit: pause menu", "chosen", id)
		if o.OnAction != nil {
			o.OnAction(id)
		}
	}
	shown := pixel.Dismissed(paused, func() { report("resume") })
	items := []Action{{ID: "resume", Label: k.Msg("resume")}, {ID: "options", Label: k.Msg("options")}, {ID: "quit", Label: k.Msg("quit")}}
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		dim(back, func() pixel.Slot {
			deep, _ := dark(k.Palette().Peek())
			return deep
		}, 10)
		title := k.Msg("paused")
		panel.Label(title).Style(s.Align(s.Center), s.Gap(k.D(10)))
		cur := ui.NewSignal(0)
		head := ui.Box().Style(s.Size(k.D(pixel.Measure(title)*3), s.Length(k.D(pixel.LineHeight*3)))).Role(ui.RoleText).Label(title)
		pixel.Paint(k, head, func(g pixel.Canvas) {
			if g.Step(4)%4 < 2 || g.Reduce() {
				_, light := dark(k.Palette().Peek())
				g.Text(0, 0, title, light, 3)
			}
		}, nil)
		box := ui.Box().Style(s.Padding(k.D(6), k.D(10)))
		frame(box)
		box.Children(func() {
			veiled(disabled.Get, func() {
				choose(title, func() []Action { return items }, cur, false, func(id string) {
					if id == "resume" {
						paused.Set(false)
					}
					report(id)
				})
			})
		})
	})
}
