package input

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var (
	check = pixel.MustSprite(`
		.....#
		....##
		#..##.
		####..
		.##...
	`)
	dash = pixel.MustSprite(`
		####
	`)
)

// Checkbox is a labeled 8×8 box with a hand-placed check.
func Checkbox[L ui.StringValue](text L, checked *ui.Signal[bool]) ui.Element {
	read := words("Checkbox", text)
	needs("Checkbox", read.Peek(), "checked signal", checked)
	el := pixel.Shell(ui.CheckboxBase(checked).Label(read))
	el.OnChange(func() { slog.Debug("8bit: checkbox", "label", read.Peek(), "checked", checked.Peek()) })
	return boxed(el, 12, read, ticked(checked.Get))
}

// ticked is the check while on holds.
func ticked(on func() bool) *ui.Memo[*pixel.Sprite] {
	return ui.NewMemo(func() *pixel.Sprite {
		if on() {
			return check
		}
		return nil
	})
}

// boxed draws el as a box with its text.
func boxed(el ui.Element, lead int, text *ui.Memo[string], mark *ui.Memo[*pixel.Sprite]) ui.Element {
	k := pixel.K()
	el.Style(line(k, lead, text))
	pixel.Paint(k, el, func(g pixel.Canvas) { box(g, text.Peek(), mark.Peek(), g.State(el)) }, func() {
		text.Get()
		mark.Get()
	})
	return el
}

// box draws the 8×8 box, its mark and the label.
func box(g pixel.Canvas, text string, mark *pixel.Sprite, st pixel.State) {
	y := (pixel.LineHeight - 8) / 2
	fill := pixel.Well
	if st.Hover {
		fill = pixel.Lit
	}
	g.Frame(0, y, 8, 8, pixel.Sunken, fill)
	if mark != nil {
		g.Sprite((8-mark.W)/2, y+(8-mark.H)/2, mark, 0, pixel.Accent, 1)
	}
	ink := pixel.Ink
	if st.Disabled {
		ink = pixel.Faint
	}
	g.Text(12, 0, text, ink, 1)
	g.Finish(st)
}
