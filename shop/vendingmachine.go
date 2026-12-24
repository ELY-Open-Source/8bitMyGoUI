package shop

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Snack is a slot in the machine; nameless means empty.
type Snack struct {
	Name string
	// Sprite is at most 16 dots square.
	Sprite *pixel.Sprite
	Price  int
	Stock  int
}

type VendingMachineOptions struct {
	// OnVend hears the slot that dropped.
	OnVend func(slot int)
}

// vend is the code typed, the line shown, the drops.
type vend struct {
	code, msg   string
	drops, last int
}

var keys = []string{"A", "B", "C", "D", "1", "2", "3", "4", "CLR", "OK"}

const vcell = 30

// VendingMachine sells slots A1 to D4 by code; credit pays.
func VendingMachine(text string, slots func() [16]Snack, credit *ui.Signal[int], o VendingMachineOptions) ui.Element {
	need("VendingMachine", text, slots != nil, "slots")
	need("VendingMachine", text, credit != nil, "credit")
	k := pixel.K()
	stock := ui.NewMemo(func() [16]Snack {
		all := slots()
		for i, s := range all {
			if s.Name == "" {
				continue
			}
			amount("VendingMachine price", s.Price)
			if s.Sprite == nil || s.Sprite.W > 16 || s.Sprite.H > 16 || s.Stock < 0 {
				panic(fmt.Sprintf("shop: VendingMachine slot %d %q needs a small sprite and stock", i, s.Name))
			}
		}
		return all
	})
	ui.Effect(func() { amount("VendingMachine credit", credit.Get()) })
	root := ui.Row().Role(ui.RoleGroup).Label(text)
	root.Style(style.Gap(k.D(8)), style.Align(style.Start))
	state, cur := ui.NewSignal(vend{last: -1}), ui.NewSignal(0)
	pick := func(i int) {
		v, slot := press(k, state.Peek(), keys[i], stock.Peek(), credit.Peek())
		state.Set(v)
		if slot < 0 {
			return
		}
		slog.Debug("8bit: vended", "label", text, "slot", code(slot))
		if price := stock.Peek()[slot].Price; price != 0 {
			credit.Set(credit.Peek() - price)
			root.SetChanged()
		}
		if o.OnVend != nil {
			o.OnVend(slot)
		}
	}
	return root.Children(func() {
		glass := ui.Box().Role(ui.RoleImage).Label(k.Msg("snacks")).Description(func() string {
			var said []string
			for i, s := range stock.Get() {
				if s.Name != "" {
					said = append(said, code(i)+" "+s.Name+" "+strconv.Itoa(s.Price))
				}
			}
			return strings.Join(said, ", ")
		})
		glass.Style(style.Width(k.D(4*vcell+4)), style.Height(k.D(4*vcell+28)))
		// The bought snack bounces into the tray in steps.
		bounce := pixel.Cued(glass, func() int { return state.Get().drops }, 8, 4)
		pixel.Paint(k, glass, func(g pixel.Canvas) {
			g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
			slots, last, step := stock.Peek(), state.Peek().last, g.Shot(bounce)
			for i, s := range slots {
				x, y := 2+i%4*vcell, 2+i/4*vcell
				g.Micro(x+2, y+2, code(i), pixel.Faint, 1)
				if s.Name == "" {
					continue
				}
				g.Sprite(x+(vcell-s.Sprite.W)/2, y+8, s.Sprite, 0, pixel.Ink, 1)
				p := strconv.Itoa(s.Price)
				g.Micro(x+vcell-2-pixel.MicroWidth(p), y+vcell-7, p, pixel.Warn, 1)
				if s.Stock == 0 {
					g.Veil(x+1, y+1, vcell-2, vcell-2, pixel.Shade, 8)
				}
			}
			ty := 4*vcell + 6
			g.Rect(4, ty, g.W-8, 18, pixel.Shade)
			if last >= 0 && slots[last].Sprite != nil {
				sp := slots[last].Sprite
				dy := []int{-6, 0, -2, 0}[min(step, 3)]
				g.Sprite((g.W-sp.W)/2, ty+18-sp.H-1+dy, sp, 0, pixel.Ink, 1)
			}
		}, func() {
			stock.Get()
			state.Get()
		})
		col := ui.Column()
		col.Style(style.Gap(k.D(4)))
		col.Children(func() {
			line := ui.NewMemo(func() string {
				if v := state.Get(); v.msg != "" {
					return v.msg
				}
				return state.Get().code
			})
			lcd := ui.Box().Role(ui.RoleStatus).Label(line)
			lcd.Style(style.Width(k.D(4*22)), style.Height(k.D(pixel.LineHeight+4)))
			pixel.Paint(k, lcd, func(g pixel.Canvas) {
				g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
				g.Text(4, 2, pixel.Wrap(line.Peek(), g.W-8, 1)[0], pixel.Good, 1)
			}, func() { line.Get() })
			cells := pixel.Fixed(pixel.Cells{Cols: 4, N: len(keys), W: 22, H: 18})
			pad := pixel.Pad(k.Msg("keypad"), cells, cur, pick)
			pad.Description(func() string {
				switch say := keys[cur.Get()]; say {
				case "CLR":
					return k.Msg("clear")
				case "OK":
					return k.Msg("ok")
				default:
					return say
				}
			})
			pixel.Paint(k, pad, func(g pixel.Canvas) {
				st, at := g.State(pad), cur.Peek()
				for i, key := range keys {
					x, y := i%4*22, i/4*18
					g.Frame(x+1, y+1, 20, 16, pixel.Raised, pixel.Face)
					if i == at && st.Focus {
						g.Cursor(x, y, 22, 18)
					}
					// CLR and OK are a cross and a check.
					switch key {
					case "CLR":
						g.Sprite(x+5, y+3, icon.Close, 0, pixel.Bad, 1)
					case "OK":
						g.Sprite(x+5, y+3, icon.Check, 0, pixel.Good, 1)
					default:
						g.Micro(x+(22-pixel.MicroWidth(key))/2, y+7, key, pixel.Ink, 1)
					}
				}
				g.Finish(st)
			}, func() { cur.Get() })
			money(k, Gold, credit.Get, pixel.Ink)
		})
	})
}

// code names slot i: A1 to D4.
func code(i int) string {
	return string(rune('A'+i/4)) + strconv.Itoa(i%4+1)
}

// press takes a key; a full code vends.
func press(k pixel.Kit, v vend, key string, slots [16]Snack, credit int) (vend, int) {
	switch {
	case len(key) == 1 && key[0] >= 'A' && key[0] <= 'D':
		v.code, v.msg = key, ""
	case len(key) == 1 && len(v.code) == 1:
		v.code += key
	case key == "CLR":
		v.code, v.msg = "", ""
	case key == "OK" && len(v.code) == 2:
		i := int(v.code[0]-'A')*4 + int(v.code[1]-'1')
		s := slots[i]
		v.code = ""
		switch {
		case s.Name == "" || s.Stock == 0:
			v.msg = k.Msg("sold_out")
		case credit < s.Price:
			v.msg = k.Msg("insert_coin")
		default:
			v.msg, v.drops, v.last = k.Msg("enjoy"), v.drops+1, i
			return v, i
		}
	case key == "OK":
		v.msg = k.Msg("code_prompt")
	}
	return v, -1
}
