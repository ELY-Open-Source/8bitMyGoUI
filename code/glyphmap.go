package code

import (
	"fmt"
	"log/slog"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// GlyphMap pages code points by 128; the chosen shows large.
func GlyphMap(text string, at *ui.Signal[rune]) ui.Element {
	need("GlyphMap", text, "at signal", at)
	k := pixel.K()
	chosen := ui.NewMemo(func() rune {
		r := at.Get()
		if r < 0 || r > unicode.MaxRune {
			panic(fmt.Sprintf("code: GlyphMap at %U", r))
		}
		return r
	})
	cur := ui.NewSignal(int(chosen.Peek() &^ -128))
	ui.Watch(chosen.Get, func(r, _ rune) { cur.Set(int(r & 127)) })
	root := ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Start))
	edit := func(r rune) {
		if r == at.Peek() {
			return
		}
		at.Set(r)
		slog.Debug("8bit: glyph map", "label", text, "at", fmt.Sprintf("%U", r))
		root.SetChanged()
	}
	return root.Children(func() {
		el := pixel.Pad(text, pixel.Fixed(pixel.Cells{Cols: 16, N: 128, W: 14, H: 14}), cur, nil)
		el.OnChange(func() { edit(at.Peek()&^127 + rune(cur.Peek())) })
		// PageUp and PageDown turn a page, keeping the column.
		el.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || ev.Key != ui.KeyPageUp && ev.Key != ui.KeyPageDown {
				return false
			}
			switch r := at.Peek(); {
			case ev.Key == ui.KeyPageUp && r >= 128:
				edit(r - 128)
			case ev.Key == ui.KeyPageDown && r+128 <= unicode.MaxRune:
				edit(r + 128)
			}
			return true
		})
		el.Description(func() string { return name(chosen.Get()) })
		pixel.Paint(k, el, func(g pixel.Canvas) {
			shown := chosen.Peek()
			first := shown &^ 127
			for i := range 128 {
				x, y, r := i%16*14, i/16*14, first+rune(i)
				ink := pixel.Ink
				if r == shown {
					g.Rect(x, y, 14, 14, pixel.Accent)
					ink = pixel.AccentInk
				}
				if drawn(r) {
					s := string(r)
					g.Text(x+(14-pixel.Measure(s))/2, y+1, s, ink, 1)
				} else {
					g.Dot(x+7, y+7, pixel.Faint)
				}
			}
			g.Finish(g.State(el))
		}, func() { chosen.Get() })
		large(k, chosen)
	})
}

// large is the chosen glyph, tripled, over its number.
func large(k pixel.Kit, chosen *ui.Memo[rune]) {
	ui.Column().Style(style.Gap(k.D(3)), style.Align(style.Center)).Children(func() {
		big := ui.Box().Style(style.Size(k.D(48), style.Length(k.D(48)))).Role(ui.RoleImage).Label(func() string { return name(chosen.Get()) })
		pixel.Paint(k, big, func(g pixel.Canvas) {
			g.Frame(0, 0, 48, 48, pixel.Sunken, pixel.Well)
			if r := chosen.Peek(); drawn(r) {
				s := string(r)
				g.Text(24-pixel.Measure(s)*3/2, 6, s, pixel.Ink, 3)
			}
		}, func() { chosen.Get() })
		number := func() string { return fmt.Sprintf("U+%04X", chosen.Get()) }
		el := ui.Box().Style(style.Width(func() float32 { return k.D(pixel.MicroWidth(number())) }), style.Height(k.D(5)))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			r := chosen.Peek()
			slot := pixel.Ink
			if !pixel.Has(r) {
				slot = pixel.Bad
			}
			g.Micro(0, 0, fmt.Sprintf("U+%04X", r), slot, 1)
		}, func() { chosen.Get() })
	})
}

// drawn is a graphic rune the font holds.
func drawn(r rune) bool {
	return utf8.ValidRune(r) && (unicode.IsGraphic(r) || r == ' ') && pixel.Has(r)
}

// name reads a code point aloud, with its glyph.
func name(r rune) string {
	if drawn(r) {
		return fmt.Sprintf("%U %c", r, r)
	}
	return fmt.Sprintf("%U", r)
}
