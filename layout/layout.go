// Package layout arranges screens, windows and panes on dots.
package layout

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var filled = s.Of(s.Width(s.Fill), s.Height(s.Fill))

// box frames the canvas unless it is too small.
func box(g pixel.Canvas, style pixel.FrameStyle, fill pixel.Slot) {
	if g.W >= 3 && g.H >= 3 {
		g.Frame(0, 0, g.W, g.H, style, fill)
	}
}

// rule draws n dots on an axis in on/off runs.
func rule(g pixel.Canvas, x, y, n int, vertical bool, on, off int, ink pixel.Slot) {
	for i := 0; i < n; i += on + off {
		run := min(on, n-i)
		if vertical {
			g.VLine(x, y+i, run, ink)
		} else {
			g.HLine(x+i, y, run, ink)
		}
	}
}

// wide is el's width in dots, zero before its layout.
func wide(k pixel.Kit, el ui.Element) *ui.Memo[int] {
	size := el.Size()
	return ui.NewMemo(func() int { return int(size.Get().Width / k.Dot()) })
}

// listed reads any list, for bindings.
func listed[T any, V ui.ListValue[T]](items V) func() []T {
	switch x := any(items).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	}
	return any(items).(interface{ Get() []T }).Get
}

// given panics when the caller left out a part.
func given(component, label, part string, v any) {
	if !pixel.IsNil(v) {
		return
	}
	if label != "" {
		component = fmt.Sprintf("%s %q", component, label)
	}
	panic(fmt.Sprintf("layout: %s requires non-nil %s", component, part))
}

func checkSlot(option string, v pixel.Slot) {
	if v >= pixel.Slots {
		panic(fmt.Sprintf("layout: %s invalid slot %d (0 to 15)", option, v))
	}
}

// drag calls move with el's pointer travel, in whole dots.
func drag(k pixel.Kit, el ui.Element, move func(dx, dy int)) {
	var last, rest ui.Point
	held := false
	el.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0:
			last, rest, held = ev.Window, ui.Point{}, true
		case ev.Kind == ui.PointerMove && held:
			x, y := rest.X+(ev.Window.X-last.X)/k.Dot(), rest.Y+(ev.Window.Y-last.Y)/k.Dot()
			dx, dy := int(x), int(y)
			last, rest = ev.Window, ui.Point{X: x - float32(dx), Y: y - float32(dy)}
			move(dx, dy)
		case ev.Kind == ui.PointerRelease, ev.Kind == ui.PointerCancel:
			held = false
		}
	})
}

// label is text, or the built-in copy for key.
func label(k pixel.Kit, text, key string) string {
	if text != "" {
		return text
	}
	return k.Msg(key)
}

func sized(w, h float32) s.Attr { return s.Of(s.Width(w), s.Height(h)) }
