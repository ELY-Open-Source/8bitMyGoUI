package chat

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// EmojiPicker picks an emoji from one category's grid.
func EmojiPicker(text string, onPick func(name string)) ui.Element {
	need("EmojiPicker", text, "onPick", onPick)
	k := pixel.K()
	set, cur := ui.NewSignal(sets[0].key), ui.NewSignal(0)
	names := func() []string {
		for _, s := range sets {
			if s.key == set.Get() {
				return s.names
			}
		}
		return nil
	}
	return ui.Column().Style(style.Gap(k.D(3))).Children(func() {
		tabs := make([]input.Option, len(sets))
		for i, s := range sets {
			tabs[i] = input.Option{ID: s.key, Label: k.Msg(s.key)}
		}
		input.Segmented(k.Msg("category"), tabs, set).OnChange(func() { cur.Set(0) })
		grid(k, text, names, 8, 1, cur, func(name string) {
			slog.Debug("8bit: emoji picked", "label", text, "emoji", name)
			onPick(name)
		})
	})
}

// grid lays out names as a Pad of emoji.
func grid(k pixel.Kit, text string, names func() []string, cols, sc int, cur *ui.Signal[int], pick func(name string)) ui.Element {
	cell := 12*sc + 4
	cells := func() pixel.Cells { return pixel.Cells{Cols: cols, N: len(names()), W: cell, H: cell} }
	el := pixel.Pad(text, cells, cur, func(i int) { pick(ui.Untrack(names)[i]) })
	el.Description(ui.NewMemo(func() string {
		n := names()
		return n[max(0, min(cur.Get(), len(n)-1))]
	}))
	var shown []string
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, at := g.State(el), cur.Peek()
		for i, n := range shown {
			x, y := i%cols*cell, i/cols*cell
			if i == at && st.Focus {
				g.Cursor(x, y, cell, cell)
			}
			art := emoji(n)
			g.Sprite(x+2, y+2, art.sp, 0, art.ink, sc)
		}
		g.Finish(st)
	}, func() {
		shown = names()
		cur.Get()
	})
	return el
}
