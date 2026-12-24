package game

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TreasureChestOptions struct{}

// TreasureChest opens in frames when pressed; the item rises out.
func TreasureChest(text string, it func() data.Item, open *ui.Signal[bool], o TreasureChestOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	need("TreasureChest", text, "non-nil it", it)
	need("TreasureChest", text, "non-nil open signal", open)
	item := ui.NewMemo(func() data.Item {
		now := it()
		if now.Sprite == nil {
			panic(fmt.Sprintf("game: TreasureChest item %q has no sprite", now.Name))
		}
		return now
	})
	item.Peek()
	el := pixel.Shell(ui.ButtonBase().Label(text))
	el.OnClick(func() {
		if !open.Peek() {
			open.Set(true)
			slog.Debug("8bit: chest opened", "label", text, "item", item.Peek().Name)
			el.SetChanged()
		}
	})
	// First shown, the chest sits as open says.
	var at time.Time
	first := true
	ui.Watch(open.Get, func(bool, bool) {
		if !first {
			at = c.Now()
		}
		first = false
		el.Repaint()
	})
	el.Description(func() string {
		if open.Get() {
			return item.Get().String()
		}
		return ""
	})
	// Room above the chest holds the fully risen item.
	top := func() int { return item.Get().Sprite.H + 13 }
	sized(k, el, func() int { return 24 }, func() int { return top() + 14 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		sp, frame, rise := item.Peek().Sprite, 0, 0
		if open.Peek() {
			frame, rise = 2, 10
			if !g.Reduce() && !at.IsZero() {
				frame, rise = since(g, at, 8, 2), since(g, at, 15, 10)
			}
		}
		top := sp.H + 13
		if frame == 2 {
			g.Sprite((24-sp.W)/2, top-3-sp.H-rise, sp, 0, pixel.Ink, 1)
		}
		chest(g, 2, top, frame)
		g.Finish(g.State(el))
	}, func() {
		item.Get()
		open.Get()
	})
	return el
}

// chest draws a 20×14 chest: closed, ajar or open.
func chest(g pixel.Canvas, x, y, frame int) {
	g.Frame(x, y+5, 20, 9, pixel.Flat, pixel.Shade)
	switch frame {
	case 0:
		g.Frame(x, y, 20, 6, pixel.Flat, pixel.Shade)
	case 1:
		g.Frame(x, y-3, 20, 6, pixel.Flat, pixel.Shade)
		g.Rect(x+1, y+3, 18, 2, pixel.Ink)
		g.Veil(x+1, y+3, 18, 2, pixel.Warn, 6)
	default:
		g.Frame(x, y-4, 20, 4, pixel.Flat, pixel.Edge)
		g.Rect(x+1, y+5, 18, 3, pixel.Ink)
		g.Veil(x+1, y+5, 18, 3, pixel.Warn, 8)
	}
	g.Rect(x+9, y+5, 2, 9, pixel.Warn)
	if frame == 0 {
		g.Rect(x+9, y, 2, 6, pixel.Warn)
		g.Rect(x+8, y+4, 4, 4, pixel.Warn)
		g.Dot(x+10, y+6, pixel.Edge)
	}
}
