package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PopoverOptions struct {
	// Width is the panel's in dots; zero fits the content.
	Width int
}

// notch is the pointer's height in dots.
const notch = 4

// Popover opens a panel below anchor, notched toward it.
func Popover(text string, anchor ui.Element, open *ui.Signal[bool], o PopoverOptions, content func()) {
	who := named("Popover", text)
	need(who, "open", open)
	need(who, "content", content)
	if !anchor.Valid() {
		need(who, "anchor", nil)
	}
	popover(text, anchor, open, pixel.Or("Popover Width", o.Width, 0), content)
}

// popover is the notched panel; zero w fits it.
func popover[T ui.StringValue](label T, anchor ui.Element, open *ui.Signal[bool], w int, content func()) {
	k := pixel.K()
	pixel.PopoverBase(anchor, open, func(panel ui.Element) {
		if w > 0 {
			panel.Style(s.Width(k.D(w)))
		}
		panel.Label(pixel.Str(label)).Style(s.Padding(k.D(notch+5), k.D(7)))
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			g, ab := k.Canvas(p, r), anchor.LayoutBounds()
			// Flipped above its anchor, the notch points down.
			up := r.Y >= ab.Y
			top := notch
			if !up {
				top = 0
			}
			g.Frame(0, top, g.W, g.H-notch, pixel.Window, pixel.Face)
			x := max(notch+1, min(g.W-notch-2, int((ab.X+ab.W/2-r.X)/k.Dot())))
			for j := range notch {
				y := j
				if !up {
					y = g.H - 1 - j
				}
				g.HLine(x-j, y, 2*j+1, pixel.Face)
				g.Dot(x-j, y, pixel.Edge)
				g.Dot(x+j, y, pixel.Edge)
			}
			edge := notch
			if !up {
				edge = g.H - notch - 1
			}
			g.HLine(x-notch+1, edge, 2*notch-1, pixel.Face)
		})
		k.Follow(panel, nil)
		content()
	})
}
