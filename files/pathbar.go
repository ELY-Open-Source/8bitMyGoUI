package files

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PathBarOptions struct {
	// OnClick hears the ID of the folder clicked.
	OnClick func(id string)
}

// PathBar sets a path's folders in a well, ▸ between.
func PathBar[V ui.ListValue[input.Option]](text string, parts V, o PathBarOptions) ui.Element {
	need("PathBar", text, "parts", parts)
	k := pixel.K()
	list := checked(reader[input.Option](parts), func(all []input.Option) {
		names := make([]string, len(all))
		for i, p := range all {
			names[i] = p.Label
		}
		if len(all) == 0 || slices.Contains(names, "") {
			panic(fmt.Sprintf("files: PathBar parts %q", names))
		}
	})
	return layout.Panel(layout.PanelOptions{Style: pixel.Sunken, Fill: pixel.Well, Padding: 1}, func() {
		// One Tab stop; arrows walk the folders.
		bar := ui.Row().Style(s.Gap(k.D(2)), s.Align(s.Center)).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(text)
		bar.Children(func() {
			folder := ui.Box().Style(s.Width(k.D(icon.FolderOpen.W)), s.Height(k.D(icon.FolderOpen.H)))
			pixel.Paint(k, folder, func(g pixel.Canvas) { g.Sprite(0, 0, icon.FolderOpen, 0, pixel.Warn, 1) }, nil)
			id := func(p input.Option) string { return p.ID }
			pixel.For(list, id, func(part input.Option) {
				at := ui.NewMemo(func() int {
					return slices.IndexFunc(list.Get(), func(p input.Option) bool { return p.ID == part.ID })
				})
				pixel.Show(func() bool { return at.Get() > 0 }, func() {
					sep := ui.Box().Style(s.Width(k.D(pixel.Measure("▸"))), s.Height(k.D(pixel.LineHeight)))
					pixel.Paint(k, sep, func(g pixel.Canvas) { g.Text(0, 0, "▸", pixel.Faint, 1) }, nil)
				})
				width, high := s.Width(k.D(pixel.Measure(part.Label)+4)), s.Height(k.D(pixel.LineHeight))
				// The last folder is where you are; it stays put.
				pixel.Show(func() bool { return at.Get() == len(list.Get())-1 }, func() {
					here := ui.Box().Style(width, high).Role(ui.RoleText).Label(part.Label)
					pixel.Paint(k, here, func(g pixel.Canvas) { g.Text(2, 0, part.Label, pixel.Accent, 1) }, nil)
				}, func() {
					b := pixel.Shell(ui.ButtonBase().Label(part.Label)).Style(width, high)
					b.OnClick(func() {
						slog.Debug("8bit: path bar", "label", text, "part", at.Peek())
						if o.OnClick != nil {
							o.OnClick(part.ID)
						}
					})
					pixel.Paint(k, b, func(g pixel.Canvas) {
						st := g.State(b)
						if st.Hover || st.Press {
							g.Rect(0, 0, g.W, g.H, pixel.Face)
						}
						g.Text(2, 0, part.Label, pixel.Ink, 1)
						g.Finish(st)
					}, nil)
				})
			})
		})
	})
}
