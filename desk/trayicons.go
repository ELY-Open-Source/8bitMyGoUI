package desk

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// TrayIcon is a small icon by the clock, tipped.
type TrayIcon struct {
	ID   string
	Icon *pixel.Sprite
	Tip  string
}

// TrayIcons are small icons; hover or focus shows tips.
func TrayIcons[V ui.ListValue[TrayIcon]](text string, icons V, onClick func(id string)) ui.Element {
	k := pixel.K()
	need(onClick != nil, "TrayIcons", text, "non-nil onClick")
	id := func(t TrayIcon) string { return t.ID }
	all := listed("TrayIcons", text, icons, id, func(list []TrayIcon) {
		seen := map[string]bool{}
		for i, t := range list {
			sprite("TrayIcons", t.Icon)
			if t.Tip == "" || seen[t.Tip] {
				panic(fmt.Sprintf("desk: TrayIcons icon %d tip %q is blank or twice", i, t.Tip))
			}
			seen[t.Tip] = true
		}
	})
	return ui.Row().Style(style.Gap(k.D(1))).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(text).Children(func() {
		// Keyed by ID: icons come and go.
		pixel.For(all, id, func(t TrayIcon) {
			overlay.Tooltip(t.Tip, overlay.TooltipOptions{}, func() {
				el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleButton).Label(t.Tip))
				el.OnClick(func() {
					slog.Debug("8bit: tray icon clicked", "label", text, "tip", t.Tip)
					onClick(t.ID)
				})
				el.Style(style.Width(k.D(14)), style.Height(k.D(14)))
				pixel.Paint(k, el, func(g pixel.Canvas) {
					st := g.State(el)
					dy := 0
					if st.Press {
						dy = 1
					}
					g.Sprite(1, 1+dy, t.Icon, 0, pixel.Ink, 1)
					g.Finish(st)
				}, nil)
			})
		})
	})
}
