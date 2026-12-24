package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SpotlightOptions struct{}

// Spotlight dithers all but target and captions it.
func Spotlight[T ui.StringValue](target ui.Element, caption T, o SpotlightOptions) ui.Element {
	need("Spotlight", "caption", caption)
	words := pixel.Str(caption)
	if !target.Valid() {
		need(named("Spotlight", words.Peek()), "target", nil)
	}
	k := pixel.K()
	var veil ui.Element
	pixel.Overlay(func() {
		veil = ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).PassThrough(true).Role(ui.RoleStatus).Label(words)
		veil.Draw(func(p *ui.Painter, r ui.Rect) {
			g, b := k.Canvas(p, r), target.LayoutBounds()
			deep, _ := dark(k.Palette().Peek())
			// The hole is the target, two dots wider all round.
			x, y := int(b.X/k.Dot())-2, int(b.Y/k.Dot())-2
			w, h := int(b.W/k.Dot())+4, int(b.H/k.Dot())+4
			g.Veil(0, 0, g.W, y, deep, 12)
			g.Veil(0, y+h, g.W, g.H-y-h, deep, 12)
			g.Veil(0, y, x, h, deep, 12)
			g.Veil(x+w, y, g.W-x-w, h, deep, 12)
			g.FocusMark(x+2, y+2, w-4, h-4)
		})
		size := target.Size()
		k.Follow(veil, func() { size.Get() })
	})
	bubble(target, k.D(2), func() { veil.Repaint() }, func() {
		pixel.Text(words, pixel.TextOptions{})
	})
	return veil
}
