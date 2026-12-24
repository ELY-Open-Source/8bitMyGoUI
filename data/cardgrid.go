package data

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CardGridOptions struct {
	// MinWidth is a card's least dots; zero means 96.
	MinWidth int
}

// CardGrid fits as many card columns as width allows.
func CardGrid[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, o CardGridOptions, card func(T)) ui.Element {
	need("CardGrid", "", "items", items)
	needKey("CardGrid", "", key)
	need("CardGrid", "", "card", card)
	k := pixel.K()
	mw := pixel.Or("CardGrid MinWidth", o.MinWidth, 96)
	box := ui.Box().Style(s.Width(s.Fill))
	width := box.Size()
	box.Children(func() {
		cols := func() int { return max(1, int(width.Get().Width/k.Dot())/mw) }
		layout.Grid(items, key, layout.GridOptions{Columns: cols, Pad: 2}, card)
	})
	return box
}
