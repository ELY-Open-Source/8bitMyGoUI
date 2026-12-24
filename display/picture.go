package display

import (
	"cmp"
	"image"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PictureOptions struct {
	// W×H is the size in dots; zero takes the image's.
	W, H  int
	Label string
}

// Picture reduces img to the palette with Bayer dither.
func Picture(img func() image.Image, o PictureOptions) ui.Element {
	name := who("Picture", o.Label)
	if img == nil {
		panic(missing(name, "img"))
	}
	k, w, h := pixel.K(), pixel.Or("Picture W", o.W, 0), pixel.Or("Picture H", o.H, 0)
	sp := ui.NewMemo(func() *pixel.Sprite {
		img := img()
		if img == nil {
			panic(missing(name, "image"))
		}
		b := img.Bounds()
		return Reduce(img, cmp.Or(w, b.Dx()), cmp.Or(h, b.Dy()), k.Palette().Get())
	})
	width := func() float32 { return k.D(sp.Get().W) }
	height := func() float32 { return k.D(sp.Get().H) }
	return art(k, o.Label, width, height, func(g pixel.Canvas) { g.Sprite(0, 0, sp.Peek(), 0, pixel.Ink, 1) }, func() { sp.Get() })
}

// Reduce maps img onto pal as a dithered w×h sprite.
func Reduce(img image.Image, w, h int, pal *pixel.Palette) *pixel.Sprite {
	b := img.Bounds()
	return pixel.SpriteOf(w, h, func(x, y int) (pixel.Slot, bool) {
		y0, y1 := span(b.Min.Y, b.Dy(), y, h)
		x0, x1 := span(b.Min.X, b.Dx(), x, w)
		var sum [4]uint32
		n := uint32(0)
		for sy := y0; sy < y1; sy++ {
			for sx := x0; sx < x1; sx++ {
				r, g, bl, a := img.At(sx, sy).RGBA()
				sum[0], sum[1], sum[2], sum[3] = sum[0]+r>>8, sum[1]+g>>8, sum[2]+bl>>8, sum[3]+a>>8
				n++
			}
		}
		if sum[3]/n < 128 {
			return 0, false
		}
		nudge := (float64(pixel.Bayer(x, y))+0.5)/16 - 0.5
		return nearest(pal, [3]float64{
			float64(sum[0]/n) + nudge*48, float64(sum[1]/n) + nudge*48, float64(sum[2]/n) + nudge*48,
		}), true
	})
}

// span is the source range under cell i of n.
func span(min, size, i, n int) (int, int) {
	a, b := min+i*size/n, min+(i+1)*size/n
	return a, max(b, a+1)
}

// nearest is the slot closest to rgb.
func nearest(pal *pixel.Palette, rgb [3]float64) pixel.Slot {
	best, dist := pixel.Ink, -1.0
	for s, c := range pal.Colors {
		dr, dg, db := rgb[0]-float64(c.R), rgb[1]-float64(c.G), rgb[2]-float64(c.B)
		if d := dr*dr + dg*dg + db*db; dist < 0 || d < dist {
			best, dist = pixel.Slot(s), d
		}
	}
	return best
}
