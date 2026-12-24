// Package media plays, shows and records sound and pictures.
package media

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Track is a song: ID, title, artist and length.
type Track struct {
	ID, Title, Artist string
	Length            time.Duration
}

// mmss prints d as m:ss, or h:mm:ss past an hour.
func mmss(d time.Duration) string {
	s := int(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// prev is Next turned around.
var prev = icon.Next.Mirror()

// scale is s, or def for zero; above 4 panics.
func scale(name string, s, def int) int {
	s = pixel.Or(name+" Scale", s, def)
	if s > 4 {
		panic(fmt.Sprintf("media: %s Scale %d outside 1–4", name, s))
	}
	return s
}

// need panics on a nil part of a component.
func need(name, label, part string, v any) {
	if pixel.IsNil(v) {
		panic(fmt.Sprintf("media: %s %q requires non-nil %s", name, label, part))
	}
}

// check runs fn now and as what it reads changes.
func check(fn func()) {
	ui.Effect(fn)
}

// reader reads a list value of any form.
func reader[T any, V ui.ListValue[T]](items V) func() []T {
	switch x := any(items).(type) {
	case []T:
		return ui.NewMemoFunc(func() []T { return x }, nil).Get
	case func() []T:
		return ui.NewMemoFunc(x, nil).Get
	}
	return any(items).(interface{ Get() []T }).Get
}

// part mirrors a field of whole for a control.
func part[S any, T comparable](whole *ui.Signal[S], get func(S) T) *ui.Signal[T] {
	s := ui.NewSignal(get(ui.Untrack(whole.Get)))
	ui.Watch(func() T { return get(whole.Get()) }, func(v, _ T) { s.Set(v) })
	return s
}

// art is a named picture, sized by its caller.
func art[V ui.StringValue](label V) ui.Element {
	name := pixel.Str(label)
	check(func() {
		if name.Get() == "" {
			panic("media: a picture needs a name")
		}
	})
	return ui.Box().Label(name).Role(ui.RoleImage)
}

// size is w by h dots.
func size(k pixel.Kit, w, h int) style.Attr {
	return style.Size(k.D(w), style.Length(k.D(h)))
}

// dark is the darkest slot and a line on it.
func dark(k pixel.Kit) (body, line pixel.Slot) {
	if k.Palette().Peek().Night {
		return pixel.Well, pixel.Face
	}
	return pixel.Ink, pixel.Faint
}

// sameSize panics unless every sprite matches the first.
func sameSize(name string, sps []*pixel.Sprite) {
	if len(sps) == 0 {
		panic("media: " + name + " needs pictures")
	}
	for _, sp := range sps {
		if sp.W != sps[0].W || sp.H != sps[0].H {
			panic(fmt.Sprintf("media: %s mixes %d×%d and %d×%d pictures", name, sps[0].W, sps[0].H, sp.W, sp.H))
		}
	}
}

// turn is steps taken, their first frame, and play.
type turn struct {
	held, from int
	playing    bool
}

// turned counts steps while playing; stopped, it holds still.
func (s *turn) turned(g pixel.Canvas, playing bool, fps int) int {
	on := playing && !g.Reduce()
	if on {
		n := g.Step(fps)
		// A clock stepping back rebases, so the count never falls.
		if !s.playing || n-s.from < s.held {
			s.from = n - s.held
		}
		s.held = n - s.from
	}
	s.playing = on
	return s.held
}
