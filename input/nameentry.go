package input

import (
	"log/slog"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type NameEntryOptions struct {
	// OnConfirm hears the name as END is picked.
	OnConfirm func(name string)
}

const (
	nameLen = 3
	// The grid ends with DEL and END after A–Z.
	nameDel, nameEnd = 26, 27
)

// NameEntry spells arcade initials from a letter grid; END confirms.
func NameEntry(text string, name *ui.Signal[string], o NameEntryOptions) ui.Element {
	needs("NameEntry", text, "name signal", name)
	k, cur := pixel.K(), ui.NewSignal(0)
	root := ui.Column().Style(style.Gap(k.D(6)), style.Align(style.Center))
	pick := func(i int) {
		v := name.Peek()
		switch {
		case i == nameDel && v != "":
			name.Set(v[:len(v)-1])
			root.SetChanged()
		case i == nameEnd && v != "":
			slog.Debug("8bit: name entered", "label", text, "runes", utf8.RuneCountInString(v))
			if o.OnConfirm != nil {
				o.OnConfirm(v)
			}
		case i < nameDel && len(v) < nameLen:
			v += string(rune('A' + i))
			name.Set(v)
			if len(v) == nameLen {
				cur.Set(nameEnd)
			}
			root.SetChanged()
		}
	}
	return root.Children(func() {
		slots := ui.Box().Style(style.Size(k.D(nameLen*16-4), style.Length(k.D(16))))
		pixel.Paint(k, slots, func(g pixel.Canvas) {
			v := name.Peek()
			for i := range nameLen {
				x := i * 16
				if i < len(v) {
					l := v[i : i+1]
					g.Text(x+(12-pixel.Measure(l))/2, 0, l, pixel.Accent, 1)
				}
				ink := pixel.Edge
				if i == len(v) {
					ink = pixel.Accent
				}
				g.Rect(x, 14, 12, 2, ink)
			}
		}, func() { name.Get() })
		pad := pixel.Pad(text, pixel.Fixed(pixel.Cells{Cols: 7, N: nameEnd + 1, W: 14, H: pixel.LineHeight}), cur, pick)
		pad.Description(name)
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			for i := range nameEnd + 1 {
				x, y := i%7*14, i/7*pixel.LineHeight
				if pad.Focused() && i == cur.Peek() {
					g.Cursor(x, y, 14, pixel.LineHeight)
				}
				switch i {
				case nameDel:
					caption(g, x, y, k.Msg("del"), pixel.Faint)
				case nameEnd:
					caption(g, x, y, k.Msg("end"), pixel.Accent)
				default:
					l := string(rune('A' + i))
					g.Text(x+(14-pixel.Measure(l))/2, y, l, pixel.Ink, 1)
				}
			}
			g.Finish(g.State(pad))
		}, func() { cur.Get() })
	})
}

// caption centers a cell's word, in micro when possible.
func caption(g pixel.Canvas, x, y int, s string, ink pixel.Slot) {
	if pixel.MicroOK(s) {
		g.Micro(x+(14-pixel.MicroWidth(s))/2, y+5, s, ink, 1)
		return
	}
	g.Text(x+(14-pixel.Measure(s))/2, y, s, ink, 1)
}
