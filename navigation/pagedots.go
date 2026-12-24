package navigation

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// PageDots shows a dot per page; clicks jump, arrows move.
func PageDots(text string, page *ui.Signal[int], total int) ui.Element {
	needs("PageDots", text, page != nil, "non-nil page signal")
	k := pixel.K()
	check(page.Peek(), total)
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleSlider).Label(text))
	el.Style(style.Width(k.D(total*8)), style.Height(k.D(8)))
	ui.Effect(func() {
		check(page.Get(), total)
		el.Description(fmt.Sprintf("%d/%d", page.Get(), total))
	})
	set := func(p int) {
		p = max(1, min(total, p))
		if p != page.Peek() {
			page.Set(p)
			slog.Debug("8bit: page dots", "label", text, "page", p)
			el.SetChanged()
		}
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyLeft:
			set(page.Peek() - 1)
		case ui.KeyRight:
			set(page.Peek() + 1)
		case ui.KeyHome:
			set(1)
		case ui.KeyEnd:
			set(total)
		case ui.KeyEnter, ui.KeySpace:
			// Taken, so keys never click.
		default:
			return false
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease && ev.Button == 0 && ev.X >= 0 && ev.Y >= 0 && ev.X < k.D(total*8) && ev.Y < k.D(8) {
			set(int(ev.X/k.Dot())/8 + 1)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i := range total {
			if i+1 == page.Peek() {
				g.Rect(i*8+1, 1, 6, 6, pixel.Accent)
			} else {
				g.Rect(i*8+2, 2, 4, 4, pixel.Shade)
			}
		}
		g.Finish(g.State(el))
	}, func() { page.Get() })
	return el
}
