package files

import (
	"image"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Preview is what a file shows: a picture, else text.
type Preview struct {
	Picture image.Image
	Text    string
}

type FilePreviewOptions struct {
	// W and H are dots; zeros mean 160 and 120.
	W, H int
}

// FilePreview shows a picture, else text, in a sunken pane.
func FilePreview(name string, pv func() Preview, o FilePreviewOptions) ui.Element {
	need("FilePreview", name, "preview", pv)
	k := pixel.K()
	w, h := pixel.Or("FilePreview W", o.W, 160), pixel.Or("FilePreview H", o.H, 120)
	scroll := ui.NewScrollState()
	col := ui.Column().Style(s.Gap(k.D(2)), s.Align(s.Start)).Role(ui.RoleGroup).Label(name)
	col.Children(func() {
		// The group says the name; the title only shows it.
		title := ui.Box().Style(s.Width(k.D(pixel.Measure(name))), s.Height(k.D(pixel.LineHeight)))
		pixel.Paint(k, title, func(g pixel.Canvas) { g.Text(0, 0, name, pixel.Faint, 1) }, nil)
		layout.Panel(layout.PanelOptions{Style: pixel.Sunken, Fill: pixel.Well, Padding: 2}, func() {
			pane := ui.Column().Style(s.Width(k.D(w)), s.Height(k.D(h)), s.Align(s.Center), s.Justify(s.Center))
			pane.Children(func() {
				pixel.Dynamic(func() {
					v := pv()
					switch {
					case v.Picture != nil:
						pw, ph := fit(v.Picture.Bounds(), w, h)
						display.Picture(func() image.Image { return v.Picture }, display.PictureOptions{W: pw, H: ph, Label: k.Msg("preview")})
					case v.Text != "":
						layout.ScrollArea(scroll, layout.ScrollAreaOptions{Label: k.Msg("preview")}, func() {
							pixel.Text(v.Text, pixel.TextOptions{Wrap: true})
						}).Style(s.Width(k.D(w)), s.Height(k.D(h)))
					default:
						pixel.Text(k.Msg("no_preview"), pixel.TextOptions{Slot: pixel.Faint})
					}
				})
			})
		})
	})
	return col
}

// fit scales b into w×h: whole steps up, any down.
func fit(b image.Rectangle, w, h int) (int, int) {
	bw, bh := max(1, b.Dx()), max(1, b.Dy())
	sc := min(float64(w)/float64(bw), float64(h)/float64(bh))
	if sc >= 1 {
		sc = float64(int(sc))
	}
	return max(1, int(float64(bw)*sc)), max(1, int(float64(bh)*sc))
}
