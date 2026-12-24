package text

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type Align uint8

const (
	Left Align = iota
	Center
	Right
)

type ParagraphOptions struct {
	// Gap is extra dots between lines.
	Gap      int
	Align    Align
	MaxLines int
	Slot     pixel.Slot
}

// Paragraph fills the width and wraps s in it.
func Paragraph[S ui.StringValue](s S, o ParagraphOptions) ui.Element {
	k, read := pixel.K(), words("Paragraph", s, o.Slot)
	gap := pixel.Or("Paragraph Gap", o.Gap, 0)
	if o.Align > Right {
		panic(fmt.Sprintf("text: unknown Align %d", o.Align))
	}
	lines := func(width int) []string { return pixel.Wrap(read.Peek(), width, o.MaxLines) }
	// A bad MaxLines panics here, before the layout asks.
	lines(0)
	step := pixel.LineHeight + gap
	el := ui.Box().Label(read).Role(ui.RoleText)
	flow(k, el, read, func(width int) int { return len(lines(width))*step - gap })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i, l := range lines(g.W) {
			x := 0
			switch o.Align {
			case Center:
				x = (g.W - pixel.Measure(l)) / 2
			case Right:
				x = g.W - pixel.Measure(l)
			}
			g.Text(x, i*step, l, o.Slot, 1)
		}
	}, func() { read.Get() })
	return el
}
