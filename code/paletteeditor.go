package code

import (
	"fmt"
	"log/slog"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// PaletteEditor sets pal in channel levels; a preview follows.
func PaletteEditor(text string, pal *ui.Signal[pixel.Palette]) ui.Element {
	if pal == nil {
		panic("code: PaletteEditor needs a palette")
	}
	k := pixel.K()
	// Inside the scope everything draws in the edited colors.
	edited := ui.NewMemo(func() *pixel.Palette { p := pal.Get(); return &p })
	in := pixel.Settings{Palette: edited.Get}
	sel := ui.NewSignal(int(pixel.Accent))
	said := func() string {
		s := sel.Get()
		return fmt.Sprintf("%v %s", pixel.Slot(s), hex(pal.Get().Colors[s]))
	}
	root := ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Start))
	return root.Children(func() {
		ui.Column().Style(style.Gap(k.D(4))).Children(func() {
			pixel.Scope(in, func() { swatches(text, pal, sel) })
			pixel.Text(said, pixel.TextOptions{Slot: pixel.Faint})
			for _, ch := range []struct {
				name string
				of   func(*style.Color) *uint8
			}{
				{"R", func(c *style.Color) *uint8 { return &c.R }},
				{"G", func(c *style.Color) *uint8 { return &c.G }},
				{"B", func(c *style.Color) *uint8 { return &c.B }},
			} {
				// Levels 0–15, each worth 17.
				now := ui.NewMemo(func() float64 {
					col := pal.Get().Colors[sel.Get()]
					return math.Round(float64(*ch.of(&col)) / 17)
				})
				level := ui.NewSignal(now.Peek())
				ui.Watch(now.Get, func(v, _ float64) { level.Set(v) })
				ui.Row().Style(style.Gap(k.D(4)), style.Align(style.Center)).Children(func() {
					// Drawn, not named: the slider carries the name.
					tag := ui.Box().Style(style.Size(k.D(pixel.Measure(ch.name)), style.Length(k.D(pixel.LineHeight))))
					pixel.Paint(k, tag, func(g pixel.Canvas) { g.Text(0, 0, ch.name, pixel.Faint, 1) }, nil)
					slider := input.StepSlider(ch.name, level, input.StepSliderOptions{Max: 15, Step: 1, Width: 96})
					slider.OnChange(func() {
						p, s := pal.Peek(), sel.Peek()
						*ch.of(&p.Colors[s]) = uint8(level.Peek()) * 17
						pal.Set(p)
						slog.Debug("8bit: palette editor", "label", text, "slot", pixel.Slot(s), "color", hex(p.Colors[s]))
						root.SetChanged()
					})
				})
			}
		})
		pixel.Scope(in, func() { preview(k.Msg("preview")) })
	})
}

// swatches is the pad of slots, in the edited colors.
func swatches(text string, pal *ui.Signal[pixel.Palette], sel *ui.Signal[int]) {
	k := pixel.K()
	el := pixel.Pad(text, pixel.Fixed(pixel.Cells{Cols: 8, N: int(pixel.Slots), W: 14, H: 14}), sel, nil)
	el.Description(func() string {
		s := sel.Get()
		return fmt.Sprintf("%v, %s", pixel.Slot(s), hex(pal.Get().Colors[s]))
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		at := sel.Peek()
		for s := range int(pixel.Slots) {
			x, y := s%8*14, s/8*14
			if s == at {
				g.Rect(x, y, 14, 14, pixel.Accent)
			}
			g.Frame(x+1, y+1, 12, 12, pixel.Flat, pixel.Slot(s))
		}
		g.Finish(g.State(el))
	}, func() { sel.Get() })
}

// preview is a small window drawn in the edited colors.
func preview(text string) {
	k := pixel.K()
	el := ui.Box().Style(style.Size(k.D(112), style.Length(k.D(84)))).Role(ui.RoleImage).Label(text)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Rect(0, 0, g.W, g.H, pixel.Back)
		g.Frame(0, 0, 112, 84, pixel.Window, pixel.Face)
		g.Rect(3, 3, 106, 12, pixel.Accent)
		g.Text(6, 3, "HELLO!", pixel.AccentInk, 1)
		g.Text(6, 18, "PRESS START", pixel.Ink, 1)
		g.Text(6, 30, "HI 9999", pixel.Faint, 1)
		g.Frame(6, 44, 46, 14, pixel.Raised, pixel.Face)
		g.Text(12, 45, "OK", pixel.Ink, 1)
		g.Frame(58, 44, 46, 14, pixel.Sunken, pixel.Well)
		for i, s := range []pixel.Slot{pixel.Good, pixel.Warn, pixel.Bad, pixel.Info, pixel.Magic, pixel.AccentLit} {
			g.Rect(6+i*17, 66, 15, 10, s)
		}
	}, nil)
}

// hex prints a color as #RRGGBB.
func hex(col style.Color) string { return fmt.Sprintf("#%02X%02X%02X", col.R, col.G, col.B) }
