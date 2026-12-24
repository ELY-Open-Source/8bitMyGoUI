package navigation

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BreadcrumbsOptions struct {
	// OnClick hears the ID of a linked part.
	OnClick func(id string)
}

// Breadcrumbs is a path whose parts, but the last, link.
func Breadcrumbs[V ui.ListValue[input.Option]](text string, parts V, o BreadcrumbsOptions) ui.Element {
	k, all := pixel.K(), listed("Breadcrumbs", text, parts, optionID)
	root := ui.Row().Style(style.Gap(k.D(3)), style.Align(style.Center)).Role(ui.RoleGroup).Label(text)
	root.Children(func() {
		each(all.Get, optionID, func(id string, it *ui.Memo[option]) {
			label := ui.NewMemo(func() string { return it.Get().Label })
			last := ui.NewMemo(func() bool { return place(all.Get(), id, optionID) == len(all.Get())-1 })
			ui.Row().Style(style.Gap(k.D(3)), style.Align(style.Center)).Children(func() {
				pixel.Show(last, func() { pixel.Text(label, pixel.TextOptions{}) }, func() { crumb(k, id, label, o.OnClick) })
			})
		})
	})
	return root
}

// crumb is a linked part and the arrow after it.
func crumb(k pixel.Kit, id string, label *ui.Memo[string], onClick func(string)) {
	el := pixel.Shell(ui.ButtonBase().Role(ui.RoleLink).Label(label))
	el.Style(style.Width(func() float32 { return k.D(pixel.Measure(label.Get()) + 2) }), style.Height(k.D(pixel.LineHeight)))
	el.OnClick(func() {
		slog.Debug("8bit: breadcrumb", "part", label.Peek())
		if onClick != nil {
			onClick(id)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, ink := g.State(el), pixel.Accent
		if st.Hover {
			ink = pixel.AccentLit
		}
		g.Text(1, 0, label.Peek(), ink, 1)
		g.HLine(1, g.H-2, g.W-2, ink)
		g.Finish(st)
	}, func() { label.Get() })
	arrow := ui.Box().Style(style.Width(k.D(pointer.W)), style.Height(k.D(pointer.H)))
	pixel.Paint(k, arrow, func(g pixel.Canvas) { g.Sprite(0, 0, pointer, 0, pixel.Faint, 1) }, nil)
}
