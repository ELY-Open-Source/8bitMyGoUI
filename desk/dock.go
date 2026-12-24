package desk

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// DockApp is an app on the dock.
type DockApp struct {
	ID, Name string
	Icon     *pixel.Sprite
}

const dockCell = 30

// Dock: a shelf of apps; the pointed or focused rises.
func Dock[V ui.ListValue[DockApp]](text string, apps V, onLaunch func(id string)) ui.Element {
	k := pixel.K()
	need(onLaunch != nil, "Dock", text, "non-nil onLaunch")
	id := func(a DockApp) string { return a.ID }
	all := listed("Dock", text, apps, id, func(list []DockApp) {
		if len(list) == 0 {
			panic("desk: Dock has no apps")
		}
		seen := map[string]bool{}
		for i, a := range list {
			sprite("Dock", a.Icon)
			if a.Name == "" || seen[a.Name] {
				panic(fmt.Sprintf("desk: Dock app %d %q is nameless or twice", i, a.Name))
			}
			seen[a.Name] = true
		}
	})
	// lit is the risen app's ID, for the names.
	lit := ui.NewSignal("")
	col := ui.Column().Style(style.Width(func() float32 { return k.D(len(all.Get())*dockCell + 8) }), style.Align(style.Center))
	return col.Children(func() {
		names := ui.Box().Role(ui.RoleNone).Style(style.Width(func() float32 { return k.D(len(all.Get())*dockCell + 8) }), style.Height(k.D(pixel.LineHeight)))
		pixel.Paint(k, names, func(g pixel.Canvas) {
			for i, a := range all.Peek() {
				if a.ID != lit.Peek() {
					continue
				}
				name := pixel.Wrap(a.Name, len(all.Peek())*dockCell+8, 1)[0]
				x := max(0, min(g.W-pixel.Measure(name), 4+i*dockCell+dockCell/2-pixel.Measure(name)/2))
				g.Text(x, 0, name, pixel.Ink, 1)
			}
		}, func() {
			lit.Get()
			all.Get()
		})
		row := ui.Row().Style(style.Padding(0, k.D(4))).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(text)
		pixel.Paint(k, row, func(g pixel.Canvas) {
			g.Rect(0, g.H-6, g.W, 6, pixel.Face)
			g.HLine(0, g.H-6, g.W, pixel.Lit)
			g.HLine(0, g.H-1, g.W, pixel.Edge)
		}, nil)
		row.Children(func() {
			// Keyed by ID: apps come and go.
			pixel.For(all, id, func(a DockApp) {
				el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleButton).Label(a.Name))
				hover := ui.NewSignal(false)
				el.OnHover(hover.Set)
				up := func() bool { return hover.Get() || el.FocusVisible() }
				ui.Watch(up, func(on, was bool) {
					switch {
					case on:
						lit.Set(a.ID)
					case was && lit.Peek() == a.ID:
						lit.Set("")
					}
				})
				// It rises eight dots in four steps, and sinks back.
				rise := pixel.Toward(el, up, 15, 4)
				el.OnClick(func() {
					slog.Debug("8bit: dock launched", "label", text, "app", a.Name)
					onLaunch(a.ID)
				})
				el.Style(style.Width(k.D(dockCell)), style.Height(k.D(40)))
				el.Draw(func(p *ui.Painter, r ui.Rect) {
					g := k.Canvas(p, r)
					g.Sprite((dockCell-2*a.Icon.W)/2, 10-2*g.Slide(rise)+2*(12-a.Icon.H), a.Icon, 0, pixel.Ink, 2)
					g.Finish(g.State(el))
				})
				k.Follow(el, nil)
			})
		})
	})
}
