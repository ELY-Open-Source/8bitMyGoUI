package account

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Setting is a label beside the control it builds.
type Setting struct {
	Label   string
	Control func()
}

// SettingsSection is a titled run of settings.
type SettingsSection struct {
	Title    string
	Settings []Setting
}

type SettingsListOptions struct {
	// Width is in dots; zero means 240.
	Width int
}

// SettingsList sets controls beside labels under section titles.
func SettingsList(text string, sections []SettingsSection, o SettingsListOptions) ui.Element {
	k := pixel.K()
	for _, s := range sections {
		for _, st := range s.Settings {
			if st.Control == nil {
				need("SettingsList", text, "Control of "+st.Label, st.Control)
			}
		}
	}
	return ui.Column().Style(style.Width(k.D(pixel.Or("SettingsList Width", o.Width, 240))), style.Gap(k.D(2))).Role(ui.RoleGroup).Label(text).Children(func() {
		for i, s := range sections {
			top := 4
			if i == 0 {
				top = 0
			}
			title := ui.Box().Style(style.Width(style.Fill), style.Height(k.D(pixel.LineHeight+3)), style.Margin(k.D(top), 0, 0, 0)).Role(ui.RoleText).Label(s.Title)
			pixel.Paint(k, title, func(g pixel.Canvas) {
				g.Text(0, 0, s.Title, pixel.Accent, 1)
				g.HLine(0, pixel.LineHeight+1, g.W, pixel.Accent)
			}, nil)
			for j, st := range s.Settings {
				last := j == len(s.Settings)-1
				row := ui.Row()
				row.Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(k.D(6)), style.Padding(k.D(2), 0))
				k.Follow(row, nil)
				row.Children(func() {
					// The control says its own name; the label only shows.
					mark(k, st.Label, pixel.Ink, 0).Style(style.Grow(1))
					st.Control()
				}).DrawOver(func(p *ui.Painter, r ui.Rect) {
					// A dotted rule between rows, none under the last.
					if !last {
						g := k.Canvas(p, r)
						for x := 0; x < g.W; x += 2 {
							g.Dot(x, g.H-1, pixel.Shade)
						}
					}
				})
			}
		}
	})
}
