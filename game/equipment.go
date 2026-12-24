package game

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// The paper doll's slots, in the order Equipment takes gear.
const (
	Head = iota
	Body
	Weapon
	Shield
	Ring
)

// doll places the slots on a 3×3 grid.
var doll = []struct {
	at   Spot
	name string
	hint *pixel.Sprite
}{
	{Spot{1, 0}, "head", icon.Crown}, {Spot{1, 1}, "body", icon.User}, {Spot{0, 1}, "weapon", icon.Sword},
	{Spot{2, 1}, "shield", icon.Shield}, {Spot{0, 2}, "ring", icon.Gem},
}

// pitch is a doll cell: a slot and its gap.
const pitch = data.SlotSize + 4

type EquipmentOptions struct {
	// OnPick hears Enter, Space or a click on a slot.
	OnPick func(slot int)
}

// Equipment is a paper doll with five slots.
func Equipment[V ui.ListValue[data.Item]](text string, gear V, selected *ui.Signal[int], o EquipmentOptions) ui.Element {
	k := pixel.K()
	need("Equipment", text, "non-nil selected signal", selected)
	check := func(n, slot int) {
		if n != len(doll) || slot < 0 || slot >= len(doll) {
			panic(fmt.Sprintf("game: Equipment has %d slots, slot %d; it takes head, body, weapon, shield, ring", n, slot))
		}
	}
	all := followed(reader[data.Item]("Equipment", text, gear), func(list []data.Item) { check(len(list), 0) })
	at := ui.NewMemo(func() int {
		check(len(all.Get()), selected.Get())
		return selected.Get()
	})
	at.Peek()
	spots := make([]Spot, len(doll))
	for i, d := range doll {
		spots[i] = d.at
	}
	caption := func(i int) string {
		s := k.Msg(doll[i].name)
		if it := all.Get()[i]; it.Sprite != nil {
			s += ": " + it.String()
		}
		return s
	}
	width := func() int {
		w := 3*pitch - 4
		for i := range doll {
			w = max(w, pixel.Measure(caption(i)))
		}
		return w
	}
	left := func() int { return (width() - (3*pitch - 4)) / 2 }
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text))
	choose := func(i int) {
		if i != selected.Peek() {
			selected.Set(i)
			slog.Debug("8bit: equipment", "label", text, "slot", doll[i].name)
			el.SetChanged()
		}
	}
	pick := func(i int) {
		if o.OnPick != nil {
			o.OnPick(i)
		}
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
			pick(selected.Peek())
			return true
		}
		to, ok := arrowTo(spots, selected.Peek(), ev.Key)
		if ok {
			choose(to)
		}
		return ok
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 {
			return
		}
		dx, dy := int(ev.X/k.Dot())-ui.Untrack(left), int(ev.Y/k.Dot())
		for i, s := range spots {
			if dx >= s.X*pitch && dx < s.X*pitch+data.SlotSize && dy >= s.Y*pitch && dy < s.Y*pitch+data.SlotSize {
				choose(i)
				pick(i)
			}
		}
	})
	el.Description(func() string { return caption(at.Get()) })
	sized(k, el, width, func() int { return 3*pitch + pixel.LineHeight })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		sel, list, x0 := selected.Peek(), all.Peek(), ui.Untrack(left)
		figure(g, x0)
		for i, d := range doll {
			x, y := x0+d.at.X*pitch, d.at.Y*pitch
			data.DrawSlot(g, x, y, list[i], data.ItemSlotOptions{Selected: i == sel})
			if list[i].Sprite == nil {
				g.Silhouette(x+(data.SlotSize-d.hint.W)/2, y+(data.SlotSize-d.hint.H)/2, d.hint, 0, pixel.Shade, 1)
			}
		}
		s := ui.Untrack(func() string { return caption(sel) })
		g.Text((g.W-pixel.Measure(s))/2, 3*pitch, s, pixel.Ink, 1)
		g.Finish(g.State(el))
	}, func() {
		all.Get()
		at.Get()
	})
	return el
}

// figure sketches the body the slots dress: neck, arms, legs.
func figure(g pixel.Canvas, x int) {
	mid := x + pitch + data.SlotSize/2
	g.Rect(mid-2, data.SlotSize, 4, 4, pixel.Shade)
	g.Rect(x+data.SlotSize/2, pitch+9, 2*pitch, 4, pixel.Shade)
	g.Rect(mid-6, 2*pitch-4, 5, pitch, pixel.Shade)
	g.Rect(mid+1, 2*pitch-4, 5, pitch, pixel.Shade)
}
