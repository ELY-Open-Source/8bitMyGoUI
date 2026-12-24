package data

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type InventoryOptions struct {
	// Columns is the grid's width; zero means 6.
	Columns int
	// OnSwap hears two slots traded by a drag.
	OnSwap func(from, to int)
}

// drag is a press carried over slots.
type drag struct {
	from, over int
	x, y       int
	held       bool
}

// Inventory is a slot grid; arrows choose, drags swap.
func Inventory(label string, items *ui.Signal[[]Item], selected *ui.Signal[int], o InventoryOptions) ui.Element {
	need("Inventory", label, "items signal", items)
	need("Inventory", label, "selected signal", selected)
	k := pixel.K()
	cols := pixel.Or("Inventory Columns", o.Columns, 6)
	check := func(i, n int) {
		if i < 0 || i >= n {
			panic(fmt.Sprintf("data: Inventory slot %d of %d", i, n))
		}
	}
	check(selected.Peek(), len(items.Peek()))
	// An emptied bag is no fault of the choice.
	ui.Effect(func() {
		if i, n := selected.Get(), len(items.Get()); n > 0 {
			check(i, n)
		}
	})
	d := ui.NewSignal(drag{})
	el := pixel.Pad(label, func() pixel.Cells {
		return pixel.Cells{Cols: cols, N: len(items.Get()), W: SlotSize, H: SlotSize}
	}, selected, nil)
	at := func(x, y float32) int {
		col, row := int(x/k.Dot())/SlotSize, int(y/k.Dot())/SlotSize
		if x < 0 || y < 0 || col >= cols || row*cols+col >= len(items.Peek()) {
			return -1
		}
		return row*cols + col
	}
	el.OnChange(func() { slog.Debug("8bit: inventory chose", "label", label, "slot", selected.Peek()) })
	el.OnPointer(func(ev ui.PointerEvent) {
		now := d.Peek()
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0:
			i := at(ev.X, ev.Y)
			d.Set(drag{from: i, over: i, held: true})
		case ev.Kind == ui.PointerMove && now.held:
			now.over, now.x, now.y = at(ev.X, ev.Y), int(ev.X/k.Dot()), int(ev.Y/k.Dot())
			d.Set(now)
		case ev.Kind == ui.PointerRelease && ev.Button == 0 && now.held:
			d.Set(drag{})
			from, to, list := now.from, at(ev.X, ev.Y), items.Peek()
			if min(from, to) < 0 || max(from, to) >= len(list) || from == to {
				return
			}
			next := slices.Clone(list)
			next[from], next[to] = next[to], next[from]
			items.Set(next)
			slog.Debug("8bit: inventory swap", "label", label, "from", from, "to", to)
			el.SetChanged()
			if o.OnSwap != nil {
				o.OnSwap(from, to)
			}
		case ev.Kind == ui.PointerCancel:
			d.Set(drag{})
		}
	})
	el.Description(func() string {
		if i, list := selected.Get(), items.Get(); i >= 0 && i < len(list) {
			return list[i].String()
		}
		return ""
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		shown, now := items.Peek(), d.Peek()
		from := -1
		if now.held && now.over != now.from && now.from < len(shown) {
			from = now.from
		}
		for i, it := range shown {
			if i == from {
				it = Item{}
			}
			DrawSlot(g, i%cols*SlotSize, i/cols*SlotSize, it, ItemSlotOptions{Selected: i == selected.Peek()})
		}
		// The dragged item rides with the pointer.
		if from >= 0 && shown[from].Sprite != nil {
			g.Sprite(now.x-6, now.y-6, shown[from].Sprite, 0, pixel.Ink, 1)
		}
		g.Finish(g.State(el))
	}, func() {
		items.Get()
		selected.Get()
		d.Get()
	})
	return el
}
