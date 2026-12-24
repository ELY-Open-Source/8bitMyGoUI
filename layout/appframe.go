package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type AppFrameOptions struct {
	// SidebarWidth is zero for 96 dots.
	SidebarWidth int
	// FoldBelow stacks the sidebar over main; zero means 320.
	FoldBelow int
}

// AppFrame arranges header, sidebar, main and footer; nil ones vanish.
func AppFrame(o AppFrameOptions, header, sidebar, main, footer func()) ui.Element {
	k := pixel.K()
	sw := pixel.Or("AppFrame SidebarWidth", o.SidebarWidth, 96)
	fold := pixel.Or("AppFrame FoldBelow", o.FoldBelow, 320)
	if main == nil {
		panic("layout: AppFrame needs main")
	}
	root := ui.Column().Style(filled)
	w := wide(k, root)
	folded := ui.NewMemo(func() bool { return w.Get() > 0 && w.Get() < fold })
	strip := func(fn func(), below bool) {
		el := ui.Box().Style(s.Width(s.Fill), s.Padding(k.D(4), k.D(6)))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			g := k.Canvas(p, r)
			g.Rect(0, 0, g.W, g.H, pixel.Face)
			if below {
				g.HLine(0, g.H-1, g.W, pixel.Edge)
			} else {
				g.HLine(0, 0, g.W, pixel.Edge)
			}
		})
		k.Follow(el, nil)
		el.Children(fn)
	}
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		g.Rect(0, 0, g.W, g.H, pixel.Back)
	})
	k.Follow(root, nil)
	return root.Children(func() {
		if header != nil {
			strip(header, true)
		}
		body := ui.Box().Style(s.Grow(1), s.Align(s.Stretch), s.Direction(func() s.Axis {
			if folded.Get() {
				return s.Vertical
			}
			return s.Horizontal
		}))
		body.Children(func() {
			if sidebar != nil {
				side := ui.Column().Style(s.Padding(k.D(4)), s.Gap(k.D(2)), s.Width(func() s.Length {
					if folded.Get() {
						return s.Auto
					}
					return s.Length(k.D(sw))
				}))
				side.Draw(func(p *ui.Painter, r ui.Rect) {
					g := k.Canvas(p, r)
					g.Rect(0, 0, g.W, g.H, pixel.Well)
					if folded.Peek() {
						g.HLine(0, g.H-1, g.W, pixel.Edge)
					} else {
						g.VLine(g.W-1, 0, g.H, pixel.Edge)
					}
				})
				k.Follow(side, func() { folded.Get() })
				side.Children(sidebar)
			}
			ui.Column().Style(s.Grow(1), s.Padding(k.D(6)), s.Gap(k.D(4)), s.Overflow(s.Clip)).Children(main)
		})
		if footer != nil {
			strip(footer, false)
		}
	})
}
