package agent

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type MemoryCrystalsOptions struct {
	// Slots is how many crystals; zero means 8.
	Slots int
	// OnPick hears the slot chosen, empty ones too.
	OnPick func(slot int)
}

var (
	twinkle = pixel.MustSprite(`
		..#..
		..#..
		##.##
		..#..
		..#..`)
)

const crystalW, crystalH = 26, 30

// MemoryCrystals keeps memories in crystals; empty ones stay dark.
func MemoryCrystals[V ui.ListValue[string]](text string, memories V, o MemoryCrystalsOptions) ui.Element {
	need("MemoryCrystals", text, "memories", memories)
	k := pixel.K()
	n := pixel.Or("MemoryCrystals Slots", o.Slots, 8)
	read, _ := listed[string](memories)
	held := ui.NewMemoFunc(func() []string {
		m := read()
		if len(m) > n || slices.Contains(m, "") {
			panic(fmt.Sprintf("agent: MemoryCrystals has %d memories for %d slots, or a blank", len(m), n))
		}
		return m
	}, nil)
	cols, cur := min(n, 8), ui.NewSignal(0)
	type note struct {
		text string
		ink  pixel.Slot
	}
	line := ui.NewMemo(func() note {
		at, m := max(0, min(cur.Get(), n-1)), held.Get()
		if at < len(m) {
			return note{fmt.Sprintf("%d/%d: %s", at+1, n, m[at]), pixel.Ink}
		}
		return note{fmt.Sprintf("%d/%d: %s", at+1, n, k.Msg("empty_crystal")), pixel.Faint}
	})
	col := ui.Column().Style(style.Gap(k.D(4)))
	col.Children(func() {
		cells := pixel.Fixed(pixel.Cells{Cols: cols, N: n, W: crystalW, H: crystalH})
		pad := pixel.Pad(text, cells, cur, func(i int) {
			slog.Debug("8bit: memory crystal picked", "label", text, "slot", i)
			if o.OnPick != nil {
				o.OnPick(i)
			}
		}).Description(func() string { return line.Get().text })
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			st, at := g.State(pad), cur.Peek()
			if st.Focus {
				g.Cursor(at%cols*crystalW, at/cols*crystalH, crystalW, crystalH)
			}
			// Held crystals twinkle in turn; Reduce Motion stills them.
			step, full := g.Step(4), len(held.Peek())
			for i := range n {
				x, y := i%cols*crystalW, i/cols*crystalH
				if i >= full {
					g.Sprite(x+1, y+3, icon.Crystal, 0, pixel.Well, 2)
					continue
				}
				g.Sprite(x+1, y+3, icon.Crystal, 0, pixel.Magic, 2)
				if (step+i*3)%8 == 0 {
					g.Sprite(x+15, y+5, twinkle, 0, pixel.Lit, 1)
				}
			}
			g.Finish(st)
		}, func() { cur.Get(); held.Get() })
		shelf := ui.Box().Style(style.Width(k.D(cols*crystalW)), style.Height(k.D(pixel.LineHeight+6))).Role(ui.RoleNone)
		pixel.Paint(k, shelf, func(g pixel.Canvas) {
			v := line.Peek()
			g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
			g.Text(4, 3, pixel.Wrap(v.text, g.W-8, 1)[0], v.ink, 1)
		}, func() { line.Get() })
	})
	return col
}
