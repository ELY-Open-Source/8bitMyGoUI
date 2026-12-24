package data

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type OutlineOptions[K comparable] struct {
	// Height is in dots; zero means 140.
	Height int
	// OnSubmit hears Enter, or a double click on a row.
	OnSubmit func(key K)
	// OnToggle hears a branch the user opens or closes.
	OnToggle func(key K, open bool)
}

// pixelRow enters the settings again for a tree's late rows.
func pixelRow[T any](row func(T, ui.TreeRow)) func(T, ui.TreeRow) {
	in := pixel.Keep()
	return func(it T, r ui.TreeRow) { in(func() { row(it, r) }) }
}

// Outline is a virtual tree for huge hierarchies.
func Outline[K comparable, V ui.ListValue[K]](label string, roots V, children func(K) []K, name func(K) string, selected *ui.Signal[K], o OutlineOptions[K]) ui.Element {
	need("Outline", label, "roots", roots)
	need("Outline", label, "children", children)
	need("Outline", label, "name", name)
	need("Outline", label, "selected signal", selected)
	k := pixel.K()
	high := pixel.Or("Outline Height", o.Height, 140)
	opened := ui.NewSet[K]()
	toggled := func(key K) {
		open := opened.PeekHas(key)
		slog.Debug("8bit: outline toggled", "label", label, "open", open)
		if o.OnToggle != nil {
			o.OnToggle(key, open)
		}
	}
	t := ui.TreeBase(roots, func(key K) K { return key }, children, pixelRow(func(key K, r ui.TreeRow) {
		on, open := ui.NewMemo(r.Selected), ui.NewMemo(r.Expanded)
		depth, branch := r.Depth(), r.HasChildren()
		ink := func(*pixel.Palette) pixel.Slot {
			if on.Get() {
				return pixel.AccentInk
			}
			return pixel.Ink
		}
		r.Element().Label(func() string { return name(key) })
		row := ui.Row().Style(s.Width(s.Fill), s.Height(k.D(pixel.LineHeight)), s.Align(s.Center))
		pixel.Paint(k, row, func(g pixel.Canvas) {
			if on.Peek() {
				g.Rect(0, 0, g.W, g.H, pixel.Accent)
			}
		}, func() { on.Get() })
		row.Children(func() {
			ui.Box().Style(s.Width(k.D(depth*10)), s.NoShrink(true))
			arrow := ui.Box().Style(s.Width(k.D(12)), s.Height(k.D(pixel.LineHeight)), s.NoShrink(true)).Role(ui.RoleNone)
			if branch {
				arrow.OnClick(func() {
					r.Toggle()
					toggled(key)
				})
			}
			pixel.Paint(k, arrow, func(g pixel.Canvas) {
				slot := pixel.Ink
				if on.Peek() {
					slot = pixel.AccentInk
				}
				switch {
				case !branch:
				case open.Peek():
					g.Sprite(3, 4, down, 0, slot, 1)
				default:
					g.Sprite(4, 3, pointer, 0, slot, 1)
				}
			}, func() {
				on.Get()
				open.Get()
			})
			pixel.Text(name(key), pixel.TextOptions{Pick: ink})
		})
	}))
	t.Expanded(opened).Select(selected).SelectionColor(s.Transparent)
	t.Label(label)
	t.OnActivate(func(e K) {
		if o.OnSubmit != nil {
			o.OnSubmit(e)
		}
	})
	t.OnChange(func() { slog.Debug("8bit: outline", "label", label) })
	// Seen before MyGo's own keys, to report what they open.
	t.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && (ev.Key == ui.KeyLeft || ev.Key == ui.KeyRight) {
			key := selected.Peek()
			was := opened.PeekHas(key)
			ui.Current().Post(func() {
				if opened.PeekHas(key) != was {
					toggled(key)
				}
			})
		}
		return false
	})
	return well(t.Element, high)
}
