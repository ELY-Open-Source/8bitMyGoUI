package game

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type HotbarOptions struct {
	// OnUse hears Enter, Space or a click on a slot.
	OnUse func(slot int)
}

// Hotbar rows nine slots; 1–9, arrows or the wheel choose.
func Hotbar[V ui.ListValue[data.Item]](text string, items V, selected *ui.Signal[int], o HotbarOptions) ui.Element {
	k := pixel.K()
	need("Hotbar", text, "non-nil selected signal", selected)
	all := followed(reader[data.Item]("Hotbar", text, items), func([]data.Item) {})
	at := ui.NewMemo(func() int {
		n, s := len(all.Get()), selected.Get()
		if n > 9 || n > 0 && (s < 0 || s >= n) {
			panic(fmt.Sprintf("game: Hotbar slot %d of %d; it holds 1–9", s, n))
		}
		return s
	})
	if x, ok := any(items).([]data.Item); ok && len(x) == 0 {
		panic(fmt.Sprintf("game: Hotbar slot %d of %d; it holds 1–9", selected.Peek(), 0))
	}
	at.Peek()
	el := pixel.Pad(text, func() pixel.Cells {
		n := len(all.Get())
		return pixel.Cells{Cols: max(1, n), N: n, W: data.SlotSize, H: data.SlotSize}
	}, selected, func(i int) {
		if o.OnUse != nil {
			o.OnUse(i)
		}
	})
	el.OnChange(func() { slog.Debug("8bit: hotbar", "label", text, "slot", selected.Peek()) })
	choose := func(i int) {
		if i != selected.Peek() {
			selected.Set(i)
			el.SetChanged()
		}
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		i := int(ev.Key - ui.Key1)
		if ev.Mods != 0 || ev.Key < ui.Key1 || ev.Key > ui.Key9 || i >= len(all.Peek()) {
			return false
		}
		choose(i)
		return true
	})
	// left holds unspent scroll.
	var left float32
	notch := k.D(pixel.LineHeight)
	el.OnScroll(func(ev ui.ScrollEvent) bool {
		n := len(all.Peek())
		if n == 0 {
			return false
		}
		left += ev.DY
		// A notch moves one slot; the bar wraps around.
		to := selected.Peek()
		for left >= notch || left <= -notch {
			d := 1
			if left < 0 {
				d = -1
			}
			left -= float32(d) * notch
			to = ((to+d)%n + n) % n
		}
		choose(to)
		return true
	})
	el.Description(func() string {
		if i, list := at.Get(), all.Get(); i >= 0 && i < len(list) {
			return list[i].String()
		}
		return ""
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i, it := range all.Peek() {
			x := i * data.SlotSize
			data.DrawSlot(g, x, 0, it, data.ItemSlotOptions{Selected: i == selected.Peek()})
			g.Micro(x+3, 3, strconv.Itoa(i+1), pixel.Faint, 1)
		}
		g.Finish(g.State(el))
	}, func() {
		all.Get()
		at.Get()
	})
	return el
}
