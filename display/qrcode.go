package display

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"rsc.io/qr"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type QRCodeOptions struct {
	// Scale is dots per module; zero means 2.
	Scale int
}

// QRCode encodes text at level M, with a quiet zone.
func QRCode[T ui.StringValue](text T, o QRCodeOptions) ui.Element {
	k, s, sc := pixel.K(), words("QRCode", "text", text), pixel.Or("QRCode Scale", o.Scale, 2)
	code := ui.NewMemo(func() *qr.Code {
		code, err := qr.Encode(s.Get(), qr.M)
		if err != nil {
			panic(fmt.Sprintf("display: QRCode %q: %v", s.Get(), err))
		}
		return code
	})
	side := func() float32 { return k.D((code.Get().Size + 8) * sc) }
	return art(k, s, side, side, func(g pixel.Canvas) {
		code := code.Peek()
		n := (code.Size + 8) * sc
		dark, light := extremes(k.Palette().Peek())
		g.Rect(0, 0, n, n, light)
		for y := range code.Size {
			for x := 0; x < code.Size; {
				if !code.Black(x, y) {
					x++
					continue
				}
				end := x + 1
				for end < code.Size && code.Black(end, y) {
					end++
				}
				g.Rect((4+x)*sc, (4+y)*sc, (end-x)*sc, sc, dark)
				x = end
			}
		}
	}, nil)
}

// extremes are the darkest and lightest slots, for scanners.
func extremes(pal *pixel.Palette) (dark, light pixel.Slot) {
	lum := func(s pixel.Slot) int {
		c := pal.Colors[s]
		return 299*int(c.R) + 587*int(c.G) + 114*int(c.B)
	}
	for s := range pixel.Slot(pixel.Slots) {
		if lum(s) < lum(dark) {
			dark = s
		}
		if lum(s) > lum(light) {
			light = s
		}
	}
	return dark, light
}
