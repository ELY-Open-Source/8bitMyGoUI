package tabletop

import (
	"fmt"
	"log/slog"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Deck is a face-down pile, counted; a click draws.
func Deck(text string, count func() int, onDraw func()) ui.Element {
	need("Deck", text, "count", count)
	need("Deck", text, "onDraw", onDraw)
	k := pixel.K()
	// The badge holds three digits.
	left := follow(func() int {
		n := count()
		if n < 0 || n > 999 {
			panic(fmt.Sprintf("tabletop: Deck of %d", n))
		}
		return n
	})
	el := pixel.Shell(ui.ButtonBase().Label(text)).Style(s.Width(k.D(cardW+7)), s.Height(k.D(cardH+7))).
		Description(func() string { return fmt.Sprintf(k.Msg("cards_left"), left.Get()) })
	el.OnClick(func() {
		// An empty pile has no card to give.
		if n := left.Peek(); n > 0 {
			slog.Debug("8bit: deck drew", "label", text, "left", n-1)
			onDraw()
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, count := g.State(el), left.Peek()
		// A deeper pile shows more edges, six at most.
		layers := min(count, 6)
		if count == 0 {
			st.Disabled, st.Hover, st.Press = true, false, false
			g.Checker(0, 6, cardW, 1, pixel.Edge)
			g.Checker(0, cardH+5, cardW, 1, pixel.Edge)
			g.Checker(0, 6, 1, cardH, pixel.Edge)
			g.Checker(cardW-1, 6, 1, cardH, pixel.Edge)
		}
		for i := range layers {
			off := layers - 1 - i
			drawCard(g, off, 6-off, Card{Rank: 1}, true)
		}
		if count > 0 {
			n := strconv.Itoa(count)
			w := pixel.MicroWidth(n) + 4
			g.Rect(cardW+6-w, cardH, w, 7, pixel.Accent)
			g.Micro(cardW+8-w, cardH+1, n, pixel.AccentInk, 1)
		}
		g.Finish(st)
	}, func() { left.Get() })
	return el
}
