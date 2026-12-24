package navigation

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var cross = pixel.MustSprite(`
	#...#
	.#.#.
	..#..
	.#.#.
	#...#
`)

type DocumentTabsOptions struct {
	// OnClose hears the ID × or Delete closed.
	OnClose func(id string)
}

// DocumentTabs are closable tabs; × or Delete reports OnClose.
func DocumentTabs[V ui.ListValue[input.Option]](text string, titles V, selected *ui.Signal[string], o DocumentTabsOptions) ui.Element {
	needs("DocumentTabs", text, selected != nil, "non-nil selected signal")
	k, all := pixel.K(), listed("DocumentTabs", text, titles, optionID)
	// Titles stay apart too, as v0.8.3 required.
	checked := ui.NewMemoFunc(func() []option {
		seen := map[string]bool{}
		for _, t := range all.Get() {
			if seen[t.Label] {
				panic(fmt.Sprintf("navigation: DocumentTabs has %q twice", t.Label))
			}
			seen[t.Label] = true
		}
		return all.Get()
	}, nil)
	var root ui.Element
	root = ui.RadioGroup(func() {
		each(checked.Get, optionID, func(id string, it *ui.Memo[option]) {
			title := ui.NewMemo(func() string { return it.Get().Label })
			el := choice("tabs", text, id, selected, &root, title.Get).Role(ui.RoleTab)
			on := ui.NewMemo(func() bool { return selected.Get() == id })
			el.Style(style.Width(func() float32 { return k.D(pixel.Measure(title.Get()) + 24) }), style.Height(k.D(pixel.LineHeight+6)))
			shut := func() {
				slog.Debug("8bit: tab closed", "label", text, "tab", title.Peek())
				if o.OnClose != nil {
					o.OnClose(id)
				}
			}
			el.OnShortcut(0, ui.KeyDelete, shut)
			var x ui.Element
			hot := ui.NewSignal(false)
			// The × is no Tab stop; Delete closes by keyboard.
			el.Children(func() {
				x = ui.Box().Role(ui.RoleButton).Label(ui.NewMemo(func() string { return k.Msg("close") + " " + title.Get() })).
					Style(style.Position(style.Absolute), style.Right(k.D(4)), style.Top(k.D(6)), style.Width(k.D(7)), style.Height(k.D(7)))
				x.OnClick(shut)
				x.OnHover(hot.Set)
			})
			pixel.Paint(k, el, func(g pixel.Canvas) {
				folder(g, title.Peek(), on.Peek(), false, g.State(el))
				ink := pixel.Faint
				if hot.Get() {
					ink = pixel.Bad
				}
				g.Sprite(g.W-10, 7, cross, 0, ink, 1)
			}, func() {
				title.Get()
				on.Get()
				hot.Get()
			})
		})
	})
	root.Role(ui.RoleTabList).Label(text).Style(style.Direction(style.Horizontal), style.Gap(0), style.Align(style.Center))
	return root
}
