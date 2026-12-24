package input

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Radio sets selected to value when chosen.
func Radio[T comparable, L ui.StringValue](text L, value T, selected *ui.Signal[T]) ui.Element {
	read := words("Radio", text)
	needs("Radio", read.Peek(), "selected signal", selected)
	return radio(read, value, selected).OnChange(func() { slog.Debug("8bit: radio", "label", read.Peek()) })
}

// radio is a drawn radio button reporting its own edits.
func radio[T comparable](text *ui.Memo[string], value T, selected *ui.Signal[T]) ui.Element {
	k := pixel.K()
	on := ui.NewMemo(func() bool { return selected.Get() == value })
	el := pixel.Shell(ui.RadioBase(selected, value).Label(text)).Style(line(k, 12, text))
	pixel.Paint(k, el, func(g pixel.Canvas) { dot(g, text.Peek(), on.Peek(), g.State(el)) }, func() {
		text.Get()
		on.Get()
	})
	return el
}

// dot draws the radio, filled when on, and the label.
func dot(g pixel.Canvas, text string, on bool, st pixel.State) {
	y := (pixel.LineHeight - 8) / 2
	fill := pixel.Well
	if st.Hover {
		fill = pixel.Lit
	}
	g.Rect(2, y, 4, 8, pixel.Edge)
	g.Rect(0, y+2, 8, 4, pixel.Edge)
	g.Rect(1, y+1, 6, 6, pixel.Edge)
	g.Rect(2, y+1, 4, 6, fill)
	g.Rect(1, y+2, 6, 4, fill)
	if on {
		g.Rect(3, y+2, 2, 4, pixel.Accent)
		g.Rect(2, y+3, 4, 2, pixel.Accent)
	}
	ink := pixel.Ink
	if st.Disabled {
		ink = pixel.Faint
	}
	g.Text(12, 0, text, ink, 1)
	g.Finish(st)
}
