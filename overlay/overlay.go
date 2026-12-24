// Package overlay floats windows, bubbles and veils over the view.
package overlay

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// need panics for a missing required argument.
func need(component, what string, v any) {
	if v == nil || pixel.IsNil(v) {
		panic(fmt.Sprintf("overlay: %s requires non-nil %s", component, what))
	}
}

// named is a component and its label, for panics.
func named(component, label string) string { return fmt.Sprintf("%s %q", component, label) }

// checkIDs panics on twin IDs.
func checkIDs(component string, ids []string) {
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			panic(fmt.Sprintf("overlay: %s duplicate key %v (keys must be unique)", component, id))
		}
		seen[id] = true
	}
}

// listOf reads any list value.
func listOf[T any, V ui.ListValue[T]](items V) func() []T {
	switch x := any(items).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	case *ui.Signal[[]T]:
		return x.Get
	case *ui.Memo[[]T]:
		return x.Get
	case *ui.Async[[]T]:
		return x.Get
	}
	return func() []T { return nil }
}

// dim checkers the backdrop of a dialog.
func dim(back ui.Element, slot func() pixel.Slot, level int) {
	k := pixel.K()
	back.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		g.Veil(0, 0, g.W, g.H, slot(), level)
	})
	k.Follow(back, nil)
}

var backSlot = pixel.Fixed(pixel.Back)

// dark puts the deeper of Ink and Back first.
func dark(p *pixel.Palette) (dark, light pixel.Slot) {
	if p.Night {
		return pixel.Back, pixel.Ink
	}
	return pixel.Ink, pixel.Back
}

// veiled makes children inert while disabled.
func veiled(disabled func() bool, children func(), style ...s.Attr) {
	k := pixel.K()
	off := ui.NewMemo(func() bool { return disabled() || k.Inert().Get() })
	ui.Column().Style(style...).Disabled(off).Children(func() {
		pixel.Scope(pixel.Settings{Inert: disabled}, children)
	})
}

// frame draws el as a window.
func frame(el ui.Element) {
	k := pixel.K()
	pixel.Paint(k, el, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Face) }, nil)
}

// choose lists items under a hand; digits pick 1–9.
func choose(text string, items func() []Action, cur *ui.Signal[int], digits bool, pick func(id string)) {
	k := pixel.K()
	off := k.Inert()
	list := ui.NewMemoFunc(items, nil)
	at := func() int { return max(0, min(cur.Get(), len(list.Get())-1)) }
	box := pixel.Shell(ui.Column().Focusable().Role(ui.RoleList).Label(text)).AutoFocus()
	box.Description(func() string {
		if off.Get() {
			return k.Msg("disabled")
		}
		if l := list.Get(); len(l) > 0 {
			return l[at()].Label
		}
		return ""
	})
	take := func(i int) {
		if l := list.Peek(); !off.Peek() && i >= 0 && i < len(l) {
			cur.Set(i)
			pick(l[i].ID)
		}
	}
	box.OnKey(func(ev ui.KeyEvent) bool {
		n := len(list.Peek())
		if ev.Mods != 0 || n == 0 || off.Peek() {
			return false
		}
		i := max(0, min(cur.Peek(), n-1))
		switch {
		case ev.Key == ui.KeyDown:
			cur.Set((i + 1) % n)
		case ev.Key == ui.KeyUp:
			cur.Set((i + n - 1) % n)
		case ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace:
			take(i)
		case digits && ev.Key >= ui.Key1 && ev.Key < ui.Key1+ui.Key(min(9, n)):
			take(int(ev.Key - ui.Key1))
		default:
			return false
		}
		return true
	})
	box.Children(func() {
		pixel.For(list, func(a Action) string { return a.ID }, func(a Action) {
			index := ui.NewMemo(func() int {
				for i, it := range list.Get() {
					if it.ID == a.ID {
						return i
					}
				}
				return 0
			})
			label := ui.NewMemo(func() string {
				if l := list.Get(); index.Get() < len(l) {
					return l[index.Get()].Label
				}
				return ""
			})
			row := ui.Row().Role(ui.RoleListItem).Label(label).OnClick(func() { take(index.Peek()) })
			row.Style(s.Height(k.D(pixel.LineHeight)), s.MinWidth(func() s.Length { return s.Length(k.D(pixel.Measure(label.Get()) + 16)) }))
			pixel.Paint(k, row, func(g pixel.Canvas) {
				if index.Peek() == max(0, min(cur.Peek(), len(list.Peek())-1)) {
					g.Sprite(g.Step(4)%2, (g.H-pixel.Hand.H)/2, pixel.Hand, 0, pixel.Edge, 1)
				}
				g.Text(14, 0, label.Peek(), pixel.Ink, 1)
			}, func() {
				label.Get()
				at()
				index.Get()
			})
		})
	})
}

// hint holds after resting wait, or on keyboard focus.
func hint(e ui.Element, wait time.Duration) *ui.Memo[bool] {
	c := ui.Current()
	since := ui.NewSignal(time.Time{})
	now := pixel.At(func(time.Time) time.Time {
		if t := since.Get(); !t.IsZero() {
			return t.Add(wait)
		}
		return time.Time{}
	})
	over, pressed := false, ui.NewSignal(false)
	leave := func() {
		if !over {
			since.Set(time.Time{})
		}
	}
	e.OnHover(func(in bool) {
		over = in
		switch {
		case in:
			since.Set(c.Now())
		case wait > 0:
			leave()
		default:
			// A leave waits: the pointer may enter another part.
			c.Post(leave)
		}
	})
	focused := ui.NewMemo(e.FocusWithin)
	// Focus arriving under the pointer came from a press.
	ui.Watch(focused.Get, func(on, _ bool) { pressed.Set(on && over) })
	return ui.NewMemo(func() bool {
		t := since.Get()
		rested := !t.IsZero() && (wait == 0 || !now.Get().Before(t.Add(wait)))
		return rested || focused.Get() && !pressed.Get()
	})
}

// fit is where a bubble's tail leaves.
type fit struct {
	tail display.Side
	at   int
}

// bubble floats content by target, grow DIPs off it.
func bubble(target ui.Element, grow float32, moved func(), content func()) ui.Element {
	k, c, in := pixel.K(), ui.Current(), pixel.Keep()
	pos := ui.NewSignal(fit{display.Bottom, 8})
	var root ui.Element
	ui.AttachTo(target, ui.Placement{Side: ui.SideTop, EdgeMargin: -1, Offset: grow}, func(panel ui.Element) {
		in(func() {
			shift := ui.NewSignal(float32(0))
			wrap := ui.Box().Style(s.Margin(func() s.Edges { return s.Pad(0, 0, 0, shift.Get()) }))
			wrap.Children(func() {
				root = display.Bubble(display.BubbleOptions{
					Tail: func() display.Side { return pos.Get().tail },
					At:   func() int { return pos.Get().at },
				}, content)
			})
			var was ui.Rect
			panel.DrawOver(func(*ui.Painter, ui.Rect) {
				t, b := target.LayoutBounds(), root.LayoutBounds()
				mid := t.X + t.W/2
				next := fit{display.Bottom, max(3, int((mid-b.X)/k.Dot()))}
				if b.Y > t.Y {
					next.tail = display.Top
				}
				left := max(0, t.W/2-k.D(8))
				if next != pos.Peek() || left != shift.Peek() || t != was {
					was = t
					c.Post(func() {
						pos.Set(next)
						shift.Set(left)
						if moved != nil {
							moved()
						}
					})
				}
			})
		})
	})
	return root
}

// arriving counts the steps, of four, a panel still slides.
func arriving(mounted *bool) *ui.Memo[int] {
	const step = time.Second / 15
	k := pixel.K()
	start := ui.Current().Now()
	if *mounted || k.Reduce().Peek() {
		*mounted, start = false, time.Time{}
	}
	if k.Reduce().Peek() {
		start = time.Time{}
	}
	now := pixel.At(func(t time.Time) time.Time {
		if n := t.Sub(start) / step; !start.IsZero() && n < 4 {
			return start.Add((n + 1) * step)
		}
		return time.Time{}
	})
	return ui.NewMemo(func() int {
		at := now.Get()
		if start.IsZero() || k.Reduce().Get() {
			return 0
		}
		return 4 - int(min(4, max(0, at.Sub(start))/step))
	})
}
