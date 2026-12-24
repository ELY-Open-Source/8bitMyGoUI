package desk

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

const swatchW, swatchH = 44, 36

// WallpaperPicker chooses a dither pattern by its swatch.
func WallpaperPicker(text string, chosen *ui.Signal[Wallpaper]) ui.Element {
	k := pixel.K()
	need(chosen != nil, "WallpaperPicker", text, "non-nil chosen signal")
	chosen.Peek().name(k)
	ui.Effect(func() { chosen.Get().name(k) })
	col := ui.Column().Style(style.Gap(k.D(4)))
	cur := ui.NewSignal(int(chosen.Peek()))
	return col.Children(func() {
		el := pixel.Pad(text, pixel.Fixed(pixel.Cells{Cols: 3, N: len(papers), W: swatchW, H: swatchH}), cur, func(i int) {
			if Wallpaper(i) == chosen.Peek() {
				return
			}
			chosen.Set(Wallpaper(i))
			slog.Debug("8bit: wallpaper chosen", "label", text, "wallpaper", i)
			col.SetChanged()
		})
		el.Description(ui.NewMemo(func() string {
			at := Wallpaper(cur.Get())
			said := at.name(k)
			if at == chosen.Get() {
				said += ", " + k.Msg("chosen")
			}
			return said
		}))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			st := g.State(el)
			for i := range papers {
				x, y := i%3*swatchW, i/3*swatchH
				if i == cur.Peek() && st.Focus {
					g.Cursor(x, y, swatchW, swatchH)
				}
				ring := pixel.Edge
				if Wallpaper(i) == chosen.Peek() {
					ring = pixel.Accent
				}
				g.Rect(x+2, y+2, swatchW-4, swatchH-4, ring)
				paper(g, x+4, y+4, swatchW-8, swatchH-8, Wallpaper(i))
			}
			g.Finish(st)
		}, func() {
			cur.Get()
			chosen.Get()
		})
		pixel.Text(ui.NewMemo(func() string { return Wallpaper(cur.Get()).name(k) }), pixel.TextOptions{Slot: pixel.Faint})
	})
}
