package input

import (
	"reflect"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type IconButtonOptions struct {
	// Variant follows; nil is Normal.
	Variant func() Variant
	// Size is read once.
	Size Size
}

// IconButton is a square button named for assistive technology.
func IconButton[N ui.StringValue](icon func() *pixel.Sprite, name N, onClick func(), o IconButtonOptions) ui.Element {
	needs("IconButton", "", "name", name)
	// Only a fixed name is a zero value here.
	if reflect.ValueOf(name).IsZero() {
		panic("input: IconButton needs a name")
	}
	read := pixel.Str(name)
	needs("IconButton", read.Peek(), "icon", icon)
	needs("IconButton", read.Peek(), "onClick", onClick)
	art := func() *pixel.Sprite {
		sp := icon()
		needs("IconButton", read.Peek(), "icon result", sp)
		return sp
	}
	return button(pixel.Str(""), read, onClick, ButtonOptions{Variant: o.Variant, Size: o.Size, Icon: art})
}
