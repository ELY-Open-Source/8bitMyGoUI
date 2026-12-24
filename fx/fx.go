// Package fx draws weather, scenes and transitions in stepped frames.
package fx

import (
	"fmt"
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// box sizes an effect; a label makes it an image.
func box[V ui.StringValue](k pixel.Kit, label V, w, h int) ui.Element {
	return named(ui.Box().Style(s.Size(k.D(w), s.Length(k.D(h)))), label)
}

// frame is a box for the sprite and side dots.
func frame(k pixel.Kit, label string, art *ui.Memo[*pixel.Sprite], side, sc int) ui.Element {
	return named(ui.Box().Style(
		s.Width(func() float32 { return k.D((art.Get().W + side) * sc) }),
		s.Height(func() float32 { return k.D(art.Get().H * sc) })), label)
}

func named[V ui.StringValue](e ui.Element, label V) ui.Element {
	if reflect.ValueOf(label).IsZero() {
		return e.Role(ui.RoleNone)
	}
	return e.Label(label).Role(ui.RoleImage)
}

// size is w×h; zeros take dw×dh.
func size(name string, w, h, dw, dh int) (int, int) {
	return pixel.Or(name+" Width", w, dw), pixel.Or(name+" Height", h, dh)
}

// scale is s, or def for zero; above 4 panics.
func scale(name string, s, def int) int {
	s = pixel.Or(name+" Scale", s, def)
	if s > 4 {
		panic(fmt.Sprintf("fx: %s Scale %d outside 1–4", name, s))
	}
	return s
}

// rnd is a fixed pseudo-random number for i and salt.
func rnd(i, salt int) int {
	x := uint64(i)*0x9E3779B97F4A7C15 + uint64(salt)*0xD1B54A32D192ED03
	x = (x ^ x>>30) * 0xBF58476D1CE4E5B9
	x = (x ^ x>>27) * 0x94D049BB133111EB
	return int((x ^ x>>31) >> 1)
}

// wrap is v modulo n, never negative.
func wrap(v, n int) int { return (v%n + n) % n }

// sway swings 0 to a, back through -a, over p.
func sway(t, p, a int) int {
	t = wrap(t, p)
	q := p / 4
	switch {
	case t < q:
		return a * t / q
	case t < 3*q:
		return a - 2*a*(t-q)/(2*q)
	default:
		return -a + a*(t-3*q)/q
	}
}

// pick is day under day palettes, night under night ones.
func pick(pal *pixel.Palette, day, night pixel.Slot) pixel.Slot {
	if pal.Night {
		return night
	}
	return day
}

// light is the palette's brightest slot.
func light(pal *pixel.Palette) pixel.Slot { return pick(pal, pixel.Lit, pixel.Ink) }

// dark is the palette's darkest slot.
func dark(pal *pixel.Palette) pixel.Slot { return pick(pal, pixel.Ink, pixel.Well) }

// slotOr is s, or def for the zero slot.
func slotOr(s, def pixel.Slot) pixel.Slot {
	if s == pixel.Ink {
		return def
	}
	return s
}

// who names a component, with any label it has.
func who(name, label string) string {
	if label == "" {
		return name
	}
	return fmt.Sprintf("%s %q", name, label)
}

func checkSlot(name, label string, s pixel.Slot) {
	if s >= pixel.Slots {
		panic(fmt.Sprintf("fx: %s invalid slot %d (0 to 15)", who(name, label), s))
	}
}

func checkContent(name string, content func()) {
	if content == nil {
		panic(fmt.Sprintf("fx: %s requires non-nil content", name))
	}
}

// checkHour panics outside 0–23.
func checkHour(name string, hour int) {
	if hour < 0 || hour > 23 {
		panic(fmt.Sprintf("fx: %s hour %d outside 0–23", name, hour))
	}
}

// drawing follows a sprite, which must be there.
func drawing(name, label string, sp func() *pixel.Sprite) *ui.Memo[*pixel.Sprite] {
	if sp == nil {
		panic(fmt.Sprintf("fx: %s requires non-nil sp", who(name, label)))
	}
	return ui.NewMemo(func() *pixel.Sprite {
		art := sp()
		if art == nil {
			panic(fmt.Sprintf("fx: %s sp returned nil", who(name, label)))
		}
		return art
	})
}

// flag follows a component's bool, which must be there.
func flag[V ui.BoolValue](name, param string, v V) *ui.Memo[bool] {
	if pixel.IsNil(v) {
		panic(fmt.Sprintf("fx: %s requires non-nil %s", name, param))
	}
	return pixel.Bool(v)
}

// plain draws e once reads' values are there, following them.
func plain(k pixel.Kit, e ui.Element, reads func(), draw func(g pixel.Canvas)) ui.Element {
	pixel.Paint(k, e, draw, reads)
	return e
}

// paint is plain, clipped to e.
func paint(k pixel.Kit, e ui.Element, reads func(), draw func(g pixel.Canvas)) ui.Element {
	return plain(k, e, reads, clipped(draw))
}

// cover clips draw over content, once the palette is there.
func cover(k pixel.Kit, e ui.Element, draw func(g pixel.Canvas), content func()) ui.Element {
	ready, over := false, clipped(draw)
	k.Follow(e, func() { ready = true })
	return e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if ready {
			over(k.Canvas(p, r))
		}
	}).Children(content)
}

func clipped(draw func(g pixel.Canvas)) func(g pixel.Canvas) {
	return func(g pixel.Canvas) {
		g.Clip(0, 0, g.W, g.H, func() { draw(g) })
	}
}
