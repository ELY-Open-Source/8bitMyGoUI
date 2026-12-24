package layout

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type LayersOptions struct{}

// Layers stacks layers in a box; the first sizes it.
func Layers(o LayersOptions, layers ...func()) ui.Element {
	if len(layers) == 0 {
		panic("layout: Layers needs a layer")
	}
	for i, l := range layers {
		given("Layers", "", fmt.Sprintf("layer %d", i), l)
	}
	return ui.Box().Children(func() {
		for i, l := range layers {
			b := ui.Box().Style(filled)
			if i > 0 {
				b.Style(s.Position(s.Absolute), s.Top(0), s.Left(0))
			}
			b.Children(l)
		}
	})
}
