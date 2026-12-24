package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TilesOptions struct {
	// W is zero for 48; H is zero for W.
	W, H int
	// Gap is zero for 4.
	Gap int
}

// Tiles wraps items in equal tiles into rows.
func Tiles[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, o TilesOptions, tile func(T)) ui.Element {
	given("Tiles", "", "items", items)
	given("Tiles", "", "key", key)
	given("Tiles", "", "tile", tile)
	k := pixel.K()
	w := pixel.Or("Tiles W", o.W, 48)
	h := pixel.Or("Tiles H", o.H, w)
	return ui.Row().Style(s.Wrap(true), s.Gap(k.D(pixel.Or("Tiles Gap", o.Gap, 4)))).Children(func() {
		pixel.For(items, key, func(it T) {
			ui.Box().Style(sized(k.D(w), k.D(h)), s.Overflow(s.Clip)).Children(func() { tile(it) })
		})
	})
}
