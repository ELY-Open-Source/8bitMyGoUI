package code

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type HexViewerOptions struct {
	// Columns are bytes a row, 4–16; zero means 8.
	Columns int
}

// HexViewer shows offsets, hex and ASCII; arrows move a cursor.
func HexViewer[V ui.ListValue[byte]](text string, data V, cursor *ui.Signal[int], o HexViewerOptions) ui.Element {
	need("HexViewer", text, "data", data)
	need("HexViewer", text, "cursor signal", cursor)
	k, read := pixel.K(), list[byte](data)
	cols := pixel.Or("HexViewer Columns", o.Columns, 8)
	bytes := ui.NewMemoFunc(func() []byte {
		b, at := read(), cursor.Get()
		if cols < 4 || cols > 16 || len(b) == 0 || at < 0 || at >= len(b) {
			panic(fmt.Sprintf("code: HexViewer of %d bytes, %d a row, cursor %d", len(b), cols, at))
		}
		return b
	}, nil)
	bytes.Peek()
	rows := func() int { return (len(bytes.Get()) + cols - 1) / cols }
	high := style.Height(func() float32 { return k.D(rows() * 12) })
	reads := func() {
		bytes.Get()
		cursor.Get()
	}
	root := ui.Row().Style(style.Gap(k.D(6)))
	return root.Children(func() {
		offsets := ui.Box().Style(style.Width(k.D(15)), high)
		pixel.Paint(k, offsets, func(g pixel.Canvas) {
			for i := range (len(bytes.Peek()) + cols - 1) / cols {
				g.Micro(0, i*12+4, fmt.Sprintf("%04X", i*cols), pixel.Faint, 1)
			}
		}, reads)
		el := pixel.Pad(text, func() pixel.Cells { return pixel.Cells{Cols: cols, N: len(bytes.Get()), W: 12, H: 12} }, cursor, nil)
		el.OnChange(func() {
			slog.Debug("8bit: hex viewer", "label", text, "offset", cursor.Peek())
			root.SetChanged()
		})
		el.Description(func() string {
			b, at := bytes.Get(), cursor.Get()
			return fmt.Sprintf("%04X: %02X %q", at, b[at], glyph(b[at]))
		})
		pixel.Paint(k, el, func(g pixel.Canvas) {
			at := cursor.Peek()
			for i, v := range bytes.Peek() {
				x, y, ink := i%cols*12, i/cols*12, pixel.Ink
				switch {
				case i == at:
					g.Rect(x, y, 11, 12, pixel.Accent)
					ink = pixel.AccentInk
				case v == 0:
					ink = pixel.Faint
				}
				g.Micro(x+2, y+4, fmt.Sprintf("%02X", v), ink, 1)
			}
			g.Finish(g.State(el))
		}, reads)
		ascii := ui.Box().Style(style.Width(k.D(cols*7)), high)
		pixel.Paint(k, ascii, func(g pixel.Canvas) {
			at := cursor.Peek()
			for i, v := range bytes.Peek() {
				x, y, ch := i%cols*7, i/cols*12, string(glyph(v))
				ink := pixel.Info
				if i == at {
					g.Rect(x, y, 7, 12, pixel.Accent)
					ink = pixel.AccentInk
				}
				g.Text(x+(7-pixel.Measure(ch))/2, y, ch, ink, 1)
			}
		}, reads)
	})
}

// glyph is b as a character; unprintable is a dot.
func glyph(b byte) rune {
	if b < 0x20 || b > 0x7E {
		return '.'
	}
	return rune(b)
}
