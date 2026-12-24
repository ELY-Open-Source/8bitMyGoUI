package input

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// ColorSlot picks one of 16 palette slots from a grid.
func ColorSlot(text string, value *ui.Signal[pixel.Slot]) ui.Element {
	needs("ColorSlot", text, "value signal", value)
	k := pixel.K()
	now := ui.NewMemo(func() pixel.Slot {
		s := value.Get()
		if s >= pixel.Slots {
			panic(fmt.Sprintf("input: ColorSlot %q invalid slot %d (0 to 15)", text, s))
		}
		return s
	})
	cur := ui.NewSignal(int(now.Peek()))
	ui.Watch(now.Get, func(s, _ pixel.Slot) { cur.Set(int(s)) })
	grid := pixel.Cells{Cols: 8, N: int(pixel.Slots), W: 12, H: 12}
	el := pixel.Pad(text, pixel.Fixed(grid), cur, nil)
	el.Description(func() string { return now.Get().String() })
	el.OnChange(func() {
		value.Set(pixel.Slot(cur.Peek()))
		slog.Debug("8bit: color slot", "label", text, "slot", value.Peek())
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i := range pixel.Slots {
			x, y := int(i)%8*12, int(i)/8*12
			if pixel.Slot(i) == now.Peek() {
				g.Rect(x, y, 12, 12, pixel.Ink)
				g.Rect(x+1, y+1, 10, 10, pixel.Lit)
			}
			g.Rect(x+2, y+2, 8, 8, pixel.Edge)
			g.Rect(x+3, y+3, 6, 6, pixel.Slot(i))
		}
		g.Finish(g.State(el))
	}, func() { now.Get() })
	return el
}
