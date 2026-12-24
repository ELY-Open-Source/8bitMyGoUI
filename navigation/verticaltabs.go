package navigation

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
)

// VerticalTabs are tabs down the panel's left edge.
func VerticalTabs[V ui.ListValue[input.Option]](text string, labels V, selected *ui.Signal[string], panel func()) ui.Element {
	return tabs("VerticalTabs", text, labels, selected, true, panel)
}
