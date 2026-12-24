package desk

import (
	"log/slog"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// calc is the entry, total, waiting sign and cursor.
type calc struct {
	entry, op string
	acc       float64
	over      bool
}

var calcKeys = []string{"7", "8", "9", "÷", "4", "5", "6", "×", "1", "2", "3", "-", "C", "0", "=", "+"}

// signs are keyboard keys for the operator keys.
var signs = []struct {
	mods ui.Modifiers
	key  ui.Key
	sign string
}{{0, ui.KeyMinus, "-"}, {0, ui.KeySlash, "÷"}, {0, ui.KeyEqual, "="}, {ui.Shift, ui.KeyEqual, "+"}, {ui.Shift, ui.Key8, "×"}, {0, ui.KeyC, "C"}}

const keyW, keyH = 24, 20

// Calculator works: digits, signs, = and C; ÷0 ends it.
func Calculator(text string) ui.Element {
	k := pixel.K()
	col := ui.Column().Style(style.Gap(k.D(4)))
	var cl calc
	cur, ver := ui.NewSignal(0), ui.NewSignal(0)
	press := func(i int) {
		cl.press(calcKeys[i])
		ver.Set(ver.Peek() + 1)
		slog.Debug("8bit: calculator", "label", text, "key", calcKeys[i])
		col.SetChanged()
	}
	shown := ui.NewMemo(func() string {
		ver.Get()
		if cl.over {
			return k.Msg("game_over")
		}
		return cl.display()
	})
	// Digits and signs typed on the keyboard press their keys.
	col.OnKey(func(ev ui.KeyEvent) bool {
		for i := range 10 {
			if ev.Mods == 0 && ev.Key == ui.Key0+ui.Key(i) {
				press(indexOf(strconv.Itoa(i)))
				return true
			}
		}
		for _, s := range signs {
			if ev.Mods == s.mods && ev.Key == s.key {
				press(indexOf(s.sign))
				return true
			}
		}
		return false
	})
	return col.Children(func() {
		screen := ui.Box().Style(style.Width(k.D(4*keyW)), style.Height(k.D(pixel.LineHeight+6))).Role(ui.RoleStatus).Label(shown)
		pixel.Paint(k, screen, func(g pixel.Canvas) {
			g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
			ink := pixel.Ink
			if cl.over {
				ink = pixel.Bad
			}
			s := pixel.Wrap(shown.Peek(), g.W-8, 1)[0]
			g.Text(g.W-4-pixel.Measure(s), 3, s, ink, 1)
		}, func() {
			shown.Get()
			ver.Get()
		})
		el := pixel.Pad(text, pixel.Fixed(pixel.Cells{Cols: 4, N: len(calcKeys), W: keyW, H: keyH}), cur, press)
		el.Description(ui.NewMemo(func() string { return calcKeys[cur.Get()] }))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			st := g.State(el)
			for i, key := range calcKeys {
				x, y := i%4*keyW, i/4*keyH
				fill, ink := pixel.Face, pixel.Ink
				// After GAME OVER, C glows: it is the CONTINUE.
				if key == "C" && cl.over {
					fill, ink = pixel.Accent, pixel.AccentInk
				}
				g.Frame(x+1, y+1, keyW-2, keyH-2, pixel.Raised, fill)
				if i == cur.Peek() && st.Focus {
					g.Cursor(x, y, keyW, keyH)
					ink = pixel.Ink
				}
				g.Text(x+(keyW-pixel.Measure(key))/2, y+2, key, ink, 1)
			}
			g.Finish(st)
		}, func() {
			cur.Get()
			ver.Get()
		})
	})
}

// indexOf is a key's place on the pad.
func indexOf(key string) int {
	for i, k := range calcKeys {
		if k == key {
			return i
		}
	}
	panic("desk: no calculator key " + key)
}

// press takes a key: digits build, signs fold in.
func (cl *calc) press(key string) {
	switch key {
	case "C":
		*cl = calc{}
	case "=":
		cl.fold()
		cl.op = ""
	case "+", "-", "×", "÷":
		cl.fold()
		cl.op = key
	default:
		switch {
		case cl.entry == "0":
			cl.entry = key
		case len(cl.entry) < 12:
			cl.entry += key
		}
	}
}

// fold applies the waiting sign to the entry.
func (cl *calc) fold() {
	if cl.entry == "" {
		return
	}
	v := 0.0
	for _, r := range cl.entry {
		v = v*10 + float64(r-'0')
	}
	cl.entry = ""
	switch cl.op {
	case "":
		cl.acc = v
	case "+":
		cl.acc += v
	case "-":
		cl.acc -= v
	case "×":
		cl.acc *= v
	case "÷":
		cl.acc /= v
	}
	// ÷0 and past twelve digits are GAME OVER.
	if math.IsNaN(cl.acc) || math.Abs(cl.acc) >= 1e12 {
		cl.over = true
	}
}

// display is the entry while typing, else the total.
func (cl *calc) display() string {
	if cl.entry != "" {
		return cl.entry
	}
	v := cl.acc
	whole := len(strconv.Itoa(int(math.Abs(v))))
	s := strconv.FormatFloat(v, 'f', max(0, 11-whole), 64)
	if strings.Contains(s, ".") {
		s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
	}
	if s == "-0" {
		return "0"
	}
	return s
}
