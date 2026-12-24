package account

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Credit is a role and who filled it.
type Credit struct {
	Role, Name string
}

type AboutOptions struct {
	Credits []Credit
}

// About shows the title as a logo, version, then credits.
func About(title, version string, o AboutOptions) ui.Element {
	k := pixel.K()
	if version == "" {
		panic("account: About needs a version")
	}
	return ui.Column().Style(s.Gap(k.D(4)), s.Align(s.Center)).Role(ui.RoleGroup).Label(title).Children(func() {
		text.OutlineText(title, text.OutlineTextOptions{Slot: pixel.Accent, Scale: 3})
		pixel.Text(k.Msg("version")+" "+version, pixel.TextOptions{Slot: pixel.Faint})
		if len(o.Credits) == 0 {
			return
		}
		rule := ui.Box().Style(s.Width(k.D(80)), s.Height(k.D(5)))
		pixel.Paint(k, rule, func(g pixel.Canvas) {
			for x := 0; x < g.W; x += 4 {
				g.Rect(x, 2, 2, 1, pixel.Shade)
			}
		}, nil)
		pixel.Text(k.Msg("credits"), pixel.TextOptions{Slot: pixel.Accent})
		for _, cr := range o.Credits {
			pixel.Text(cr.Role, pixel.TextOptions{Slot: pixel.Faint})
			pixel.Text(cr.Name, pixel.TextOptions{})
		}
	})
}
