package account

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

const tileW, tileH = 56, 42

// PalettePicker shows each palette as a live scene; choosing applies.
func PalettePicker(text string, chosen *ui.Signal[int]) ui.Element {
	need("PalettePicker", text, "chosen signal", chosen)
	k := pixel.K()
	watchChoice("PalettePicker", func() (int, int) { return chosen.Get(), len(pixel.Palettes) })
	// Each tile draws with a kit in its own palette.
	kits := make([]pixel.Kit, len(pixel.Palettes))
	for i, pal := range pixel.Palettes {
		pixel.Scope(pixel.Settings{Palette: pixel.Fixed(pal)}, func() { kits[i] = pixel.K() })
	}
	// Arrows choose at once; the cursor is the choice.
	el := pixel.Pad(text, func() pixel.Cells { return pixel.Cells{Cols: 4, N: len(pixel.Palettes), W: tileW, H: tileH} }, chosen, nil)
	el.Description(func() string {
		pal := pixel.Palettes[chosen.Get()]
		name := pal.Name
		if k.Locale() == pixel.Zh {
			name = pal.Zh
		}
		return name + ", " + k.Msg("in_use")
	})
	el.OnChange(func() {
		slog.Debug("8bit: palette picker", "label", text, "palette", pixel.Palettes[chosen.Peek()].Name)
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		for i, tk := range kits {
			tile(tk.Canvas(p, r), i%4*tileW+2, i/4*tileH+2, pixel.Palettes[i].Night)
		}
		g, on := k.Canvas(p, r), chosen.Peek()
		x, y := on%4*tileW, on/4*tileH
		for _, d := range []int{0, 1} {
			g.Rect(x+d, y+d, tileW-2*d, 1, pixel.Accent)
			g.Rect(x+d, y+tileH-1-d, tileW-2*d, 1, pixel.Accent)
			g.Rect(x+d, y+d, 1, tileH-2*d, pixel.Accent)
			g.Rect(x+tileW-1-d, y+d, 1, tileH-2*d, pixel.Accent)
		}
		g.Finish(g.State(el))
	})
	k.Follow(el, func() { chosen.Get() })
	return el
}

// tile is a tiny scene in the canvas's palette.
func tile(g pixel.Canvas, x, y int, night bool) {
	g.Frame(x, y, 52, 38, pixel.Window, pixel.Back)
	g.Rect(x+3, y+3, 46, 7, pixel.Accent)
	g.Micro(x+5, y+4, "8BIT", pixel.AccentInk, 1)
	if night {
		g.Disc(x+40, y+17, 3, pixel.Lit)
	} else {
		g.Disc(x+40, y+17, 3, pixel.Warn)
	}
	g.Dither(x+3, y+26, 46, 9, pixel.Good, pixel.Shade, 4)
	g.Rect(x+8, y+18, 10, 8, pixel.Face)
	g.Rect(x+10, y+21, 3, 5, pixel.Edge)
}
