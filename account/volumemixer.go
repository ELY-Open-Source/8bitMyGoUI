package account

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Mix is music, effects and voice volume, 0 to 1.
type Mix struct {
	BGM, SE, Voice float64
}

// VolumeMixer sets BGM, SE and VOICE on faders.
func VolumeMixer(text string, mix *ui.Signal[Mix]) ui.Element {
	need("VolumeMixer", text, "mix signal", mix)
	k := pixel.K()
	root := ui.Row().Style(style.Gap(k.D(10))).Role(ui.RoleGroup).Label(text)
	root.Children(func() {
		for _, ch := range []struct {
			key string
			at  func(m *Mix) *float64
		}{
			{"bgm", func(m *Mix) *float64 { return &m.BGM }},
			{"se", func(m *Mix) *float64 { return &m.SE }},
			{"voice", func(m *Mix) *float64 { return &m.Voice }},
		} {
			v := ui.NewSignal(0.0)
			ui.Watch(func() float64 {
				m := mix.Get()
				return *ch.at(&m)
			}, func(x, _ float64) {
				if !(x >= 0 && x <= 1) {
					panic(fmt.Sprintf("account: VolumeMixer %s at %v", ch.key, x))
				}
				v.Set(x)
			})
			ui.Column().Style(style.Gap(k.D(2)), style.Align(style.Center)).Children(func() {
				name := k.Msg(ch.key)
				input.Fader(name, v, input.FaderOptions{Height: 56}).OnChange(func() {
					m := mix.Peek()
					*ch.at(&m) = v.Peek()
					if m == mix.Peek() {
						return
					}
					mix.Set(m)
					slog.Debug("8bit: volume mixer", "label", text, "channel", ch.key, "level", v.Peek())
					root.SetChanged()
				})
				mark(k, name, pixel.Faint, 0)
				caption(k, ui.NewMemo(func() string { return fmt.Sprintf("%d%%", int(v.Get()*100+0.5)) }), pixel.Ink)
			})
		}
	})
	return root
}
