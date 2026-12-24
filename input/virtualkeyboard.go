package input

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type VirtualKeyboardOptions struct {
	// OnSubmit hears the enter key.
	OnSubmit func(text string)
}

// caps are ten keys a row; \b erases, \n enters.
var caps = []rune("1234567890QWERTYUIOPASDFGHJKL\bZXCVBNM- \n")

var (
	backKey = pixel.MustSprite(`
		..#####
		.#....#
		#..#.##
		.#....#
		..#####
	`)
	enterKey = pixel.MustSprite(`
		.....#
		.#...#
		##...#
		######
		##....
		.#....
	`)
)

// VirtualKeyboard types into value from keys on screen.
func VirtualKeyboard(text string, value *ui.Signal[string], o VirtualKeyboardOptions) ui.Element {
	needs("VirtualKeyboard", text, "value signal", value)
	k, cur := pixel.K(), ui.NewSignal(0)
	root := ui.Column().Style(style.Gap(k.D(4)))
	pick := func(i int) {
		v := value.Peek()
		switch r := caps[i]; r {
		case '\b':
			rs := []rune(v)
			if len(rs) == 0 {
				return
			}
			value.Set(string(rs[:len(rs)-1]))
			root.SetChanged()
		case '\n':
			slog.Debug("8bit: keyboard entered", "label", text)
			if o.OnSubmit != nil {
				o.OnSubmit(v)
			}
		default:
			value.Set(v + string(r))
			root.SetChanged()
		}
	}
	return root.Children(func() {
		line := ui.Box().Style(style.Size(k.D(140), style.Length(k.D(pixel.LineHeight+4))))
		pixel.Paint(k, line, func(g pixel.Canvas) {
			well(g, pixel.Edge, false)
			rs := []rune(value.Peek())
			for len(rs) > 0 && pixel.Measure(string(rs))+10 > g.W {
				rs = rs[1:]
			}
			g.Text(3, 2, string(rs), pixel.Ink, 1)
			g.Rect(4+pixel.Measure(string(rs)), 4, 5, 12, pixel.Accent)
		}, func() { value.Get() })
		pad := pixel.Pad(text, pixel.Fixed(pixel.Cells{Cols: 10, N: len(caps), W: 14, H: pixel.LineHeight}), cur, pick)
		pad.Description(value)
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			for i, cp := range caps {
				x, y := i%10*14, i/10*pixel.LineHeight
				fill := pixel.Face
				if pad.Focused() && i == cur.Peek() {
					fill = pixel.Lit
				}
				g.Frame(x, y, 13, pixel.LineHeight-1, pixel.Raised, fill)
				switch cp {
				case '\b':
					g.Sprite(x+3, y+5, backKey, 0, pixel.Ink, 1)
				case '\n':
					g.Sprite(x+4, y+4, enterKey, 0, pixel.Accent, 1)
				case ' ':
					g.Rect(x+3, y+10, 7, 1, pixel.Ink)
					g.Rect(x+3, y+8, 1, 2, pixel.Ink)
					g.Rect(x+9, y+8, 1, 2, pixel.Ink)
				default:
					l := string(cp)
					g.Text(x+(13-pixel.Measure(l))/2, y, l, pixel.Ink, 1)
				}
			}
			g.Finish(g.State(pad))
		}, func() { cur.Get() })
	})
}
