package navigation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// BottomNav is a bar of labeled icons for narrow screens.
func BottomNav[V ui.ListValue[NavItem]](text string, items V, selected *ui.Signal[string]) ui.Element {
	needs("BottomNav", text, selected != nil, "non-nil selected signal")
	k, all := pixel.K(), listed("BottomNav", text, items, navID)
	var root ui.Element
	root = ui.RadioGroup(func() {
		each(all.Get, navID, func(id string, it *ui.Memo[NavItem]) {
			el := choice("bottom nav", text, id, selected, &root, func() string { return it.Get().Label })
			on := ui.NewMemo(func() bool { return selected.Get() == id })
			el.Style(style.Width(func() float32 { return k.D(max(pixel.Measure(it.Get().Label), 12) + 12) }), style.Height(k.D(16+pixel.LineHeight)))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				st, ink, v := g.State(el), pixel.Faint, it.Peek()
				if on.Peek() {
					ink = pixel.Accent
					g.HLine(2, 0, g.W-4, pixel.Accent)
				} else if st.Hover {
					ink = pixel.Ink
				}
				if v.Icon != nil {
					g.Sprite((g.W-v.Icon.W)/2, 2, v.Icon, 0, ink, 1)
				}
				g.Text((g.W-pixel.Measure(v.Label))/2, 14, v.Label, ink, 1)
				g.Finish(st)
			}, func() {
				on.Get()
				it.Get()
			})
		})
	})
	root.Label(text).Style(style.Direction(style.Horizontal), style.Gap(k.D(4)), style.Padding(k.D(2), k.D(6)))
	pixel.Paint(k, root, func(g pixel.Canvas) {
		g.Rect(0, 0, g.W, g.H, pixel.Face)
		g.HLine(0, 0, g.W, pixel.Edge)
	}, nil)
	return root
}
