// Package display shows things: pictures, faces, badges and prizes.
package display

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// art is an image fn draws; empty labels hide it.
func art[L ui.StringValue, W, H s.LengthValue](k pixel.Kit, label L, w W, h H, fn func(g pixel.Canvas), reads func()) ui.Element {
	name := pixel.Str(label)
	el := ui.Box().Label(name).Style(s.Width(w), s.Height(h))
	pixel.Paint(k, el, fn, func() {
		role := ui.RoleImage
		if name.Get() == "" {
			role = ui.RoleNone
		}
		el.Role(role)
		if reads != nil {
			reads()
		}
	})
	return el
}

// who names a component, with its label if any.
func who(component, label string) string {
	if label == "" {
		return component
	}
	return fmt.Sprintf("%s %q", component, label)
}

// missing is the panic text for a nil part.
func missing(name, part string) string {
	return fmt.Sprintf("display: %s requires non-nil %s", name, part)
}

// words reads a component's text, which must be there.
func words[V ui.StringValue](name, part string, v V) *ui.Memo[string] {
	if pixel.IsNil(v) {
		panic(missing(name, part))
	}
	return pixel.Str(v)
}

// scale is s, or 1 for zero; outside 1–4 panics.
func scale(s int) int {
	s = pixel.Or("Scale", s, 1)
	if s > 4 {
		panic(fmt.Sprintf("display: Scale %d outside 1–4", s))
	}
	return s
}

// slotOr is s, or def for the zero slot.
func slotOr(name string, s, def pixel.Slot) pixel.Slot {
	if s >= pixel.Slots {
		panic(fmt.Sprintf("display: %s invalid slot %d (0 to 15)", name, s))
	}
	if s == pixel.Ink {
		return def
	}
	return s
}

func itoa(n int) string { return fmt.Sprint(n) }
