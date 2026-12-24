package navigation

import (
	"reflect"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SidebarItem struct {
	ID    string
	Icon  *pixel.Sprite
	Label string
	// Badge is a short count or word at the right.
	Badge string
}

type SidebarSection struct {
	ID    string
	Title string
	Items []SidebarItem
}

func sectionID(s SidebarSection) string { return s.ID }
func sideID(it SidebarItem) string      { return it.ID }

type SidebarOptions struct {
	// Width is in dots; zero means 140.
	Width int
}

// Sidebar lists sections of items; Up and Down choose.
func Sidebar[V ui.ListValue[SidebarSection]](text string, sections V, selected *ui.Signal[string], o SidebarOptions) ui.Element {
	needs("Sidebar", text, selected != nil, "non-nil selected signal")
	k := pixel.K()
	w := pixel.Or("Sidebar Width", o.Width, 140)
	read := listed("Sidebar", text, sections, sectionID)
	// Item IDs are one set across the sections.
	all := ui.NewMemoFunc(func() []SidebarSection {
		var items []SidebarItem
		for _, sec := range read.Get() {
			items = append(items, sec.Items...)
		}
		unique("Sidebar", text, items, sideID)
		return read.Get()
	}, func(a, b []SidebarSection) bool { return reflect.DeepEqual(a, b) })
	var root ui.Element
	root = ui.RadioGroup(func() {
		pixel.For(func() []string {
			var ids []string
			for _, sec := range all.Get() {
				ids = append(ids, sec.ID)
			}
			return ids
		}, func(id string) string { return id }, func(id string) {
			section := func() SidebarSection {
				list := all.Get()
				if i := place(list, id, sectionID); i >= 0 {
					return list[i]
				}
				return SidebarSection{}
			}
			title := ui.NewMemo(func() string { return section().Title })
			ui.Column().Style(style.Gap(k.D(1))).Children(func() {
				pixel.Show(func() bool { return title.Get() != "" }, func() { pixel.Text(title, pixel.TextOptions{Slot: pixel.Faint}) })
				each(func() []SidebarItem { return section().Items }, sideID, func(id string, it *ui.Memo[SidebarItem]) {
					el := choice("sidebar", text, id, selected, &root, func() string { return it.Get().Label })
					on := ui.NewMemo(func() bool { return selected.Get() == id })
					el.Style(style.Width(k.D(w)), style.Height(k.D(pixel.LineHeight+2)))
					pixel.Paint(k, el, func(g pixel.Canvas) { entry(g, it.Peek(), on.Peek(), g.State(el)) }, func() {
						on.Get()
						it.Get()
					})
				})
			})
		})
	})
	root.Label(text).Style(style.Gap(k.D(1)))
	return root
}

// entry draws a sidebar row: icon, label, badge.
func entry(g pixel.Canvas, it SidebarItem, on bool, st pixel.State) {
	ink := pixel.Ink
	switch {
	case on:
		g.Rect(0, 0, g.W, g.H, pixel.Accent)
		ink = pixel.AccentInk
	case st.Hover:
		g.Rect(0, 0, g.W, g.H, pixel.Lit)
	}
	x := 4
	if it.Icon != nil {
		g.Sprite(x, (g.H-it.Icon.H)/2, it.Icon, 0, ink, 1)
		x += it.Icon.W + 4
	}
	g.Text(x, 1, it.Label, ink, 1)
	if it.Badge != "" {
		bw := pixel.Measure(it.Badge) + 6
		g.Frame(g.W-bw-3, 2, bw, g.H-4, pixel.Notched, pixel.Bad)
		g.Text(g.W-bw, 1, it.Badge, pixel.AccentInk, 1)
	}
	g.Finish(st)
}
