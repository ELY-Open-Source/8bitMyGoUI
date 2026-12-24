package game

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LetterboxOptions struct {
	// Bar is each bar's height in dots; zero means 16.
	Bar int
}

// Letterbox slides cutscene bars over content in four steps.
func Letterbox[V ui.BoolValue](on V, o LetterboxOptions, content func()) ui.Element {
	k := pixel.K()
	need("Letterbox", "", "non-nil on", on)
	need("Letterbox", "", "non-nil content", content)
	bar := pixel.Or("Letterbox Bar", o.Bar, 16)
	read := pixel.Bool(on)
	var cover ui.Element
	e := layout.Layers(layout.LayersOptions{}, content, func() { cover = ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).PassThrough(true) })
	slide := pixel.Toward(cover, read.Get, 8, 4)
	pixel.Paint(k, cover, func(g pixel.Canvas) {
		h := bar * g.Slide(slide) / 4
		g.Rect(0, 0, g.W, h, pixel.Ink)
		g.Rect(0, g.H-h, g.W, h, pixel.Ink)
	}, func() {})
	return e
}
