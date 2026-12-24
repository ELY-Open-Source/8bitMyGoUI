package navigation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var pointer = pixel.MustSprite(`
	#..
	##.
	###
	##.
	#..
`)

type TocItem struct {
	ID    string
	Title string
	// Level indents sub-sections; zero is the top.
	Level int
}

func tocID(it TocItem) string { return it.ID }

type TableOfContentsOptions struct {
	// Width is in dots; zero means 160.
	Width int
}

// TableOfContents lists sections; ▶ marks the current one.
func TableOfContents[V ui.ListValue[TocItem]](text string, items V, current *ui.Signal[string], o TableOfContentsOptions) ui.Element {
	needs("TableOfContents", text, current != nil, "non-nil current signal")
	k, all := pixel.K(), listed("TableOfContents", text, items, tocID)
	w := pixel.Or("TableOfContents Width", o.Width, 160)
	var root ui.Element
	root = ui.RadioGroup(func() {
		each(all.Get, tocID, func(id string, it *ui.Memo[TocItem]) {
			el := choice("toc", text, id, current, &root, func() string { return it.Get().Title })
			on := ui.NewMemo(func() bool { return current.Get() == id })
			el.Style(style.Width(k.D(w)), style.Height(k.D(pixel.LineHeight)))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				st, v := g.State(el), it.Peek()
				x, ink := 8+v.Level*10, pixel.Faint
				if on.Peek() {
					g.Sprite(x-6, 5, pointer, 0, pixel.Accent, 1)
					ink = pixel.Accent
				} else if st.Hover {
					ink = pixel.Ink
				}
				g.Text(x, 0, v.Title, ink, 1)
				g.Finish(st)
			}, func() {
				on.Get()
				it.Get()
			})
		})
	})
	root.Label(text).Style(style.Gap(0))
	return root
}
